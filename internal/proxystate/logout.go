package proxystate

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"
)

var ErrLogoutPending = errors.New("access blocked, logout audit pending")

type LogoutScope string

func (scope LogoutScope) valid() bool {
	return scope == "current" || scope == "all"
}

// Keep only stable IDs and an approved scope in the independent local record.
// Never persist the cookie or bearer value for use during recovery.
type pendingLogout struct {
	Generation string      `json:"generation"`
	ID         string      `json:"requestId"`
	Source     string      `json:"source"`
	User       string      `json:"userId"`
	Login      string      `json:"loginId"`
	Scope      LogoutScope `json:"scope"`
	At         time.Time   `json:"blockedAt"`
}

func (s *State) Logout(req Request, scope LogoutScope) error {
	tx, err := s.db.Begin()
	if err != nil {
		return errDatabase
	}
	defer tx.Rollback()
	user, err := s.authorize(tx, req, "logout")
	if err != nil {
		return err
	}
	if !scope.valid() {
		return s.deny(tx, req, "logout", user, "invalid_scope", ErrInvalidRequest)
	}
	pending := pendingLogout{s.id.Generation, req.ID, req.Source, user.UserID, user.loginID, scope, s.now().UTC()}
	// While the transaction owns the sole database connection, prevent a
	// concurrent lookup from passing even if SQLite rolls the revocation back.
	s.blocks.Store(req.ID, pending)
	path := s.path("logout-" + req.ID + ".json")
	saved := writeMarker(path, pending) == nil
	if err = s.finishLogout(tx, pending); err != nil {
		if !saved {
			_ = writeMarker(path, pending)
		}
		// Release the sole database connection before revalidating streams.
		_ = tx.Rollback()
		s.revalidateSubscriptions()
		return ErrLogoutPending
	}
	s.blocks.Delete(req.ID)
	s.revalidateSubscriptions()
	if saved {
		_ = os.Remove(path)
	}
	return nil
}

func (s *State) finishLogout(tx *sql.Tx, p pendingLogout) error {
	req := Request{ID: p.ID, Source: p.Source}
	if err := s.revoke(tx, req, p.User, "logout", p.Login, p.Scope == "all"); err != nil {
		return err
	}
	return s.record(tx, req, audit{action: "logout", subject: p.User, reason: string(p.Scope), related: p.Login})
}

// The transaction may have committed just before process termination. In
// that case the surviving marker must never log out newer sessions.
func (s *State) resumeLogouts() error {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return errFiles
	}
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "logout-") {
			continue
		}
		path := s.path(entry.Name())
		var p pendingLogout
		data, err := readPrivate(path)
		if err != nil || json.Unmarshal(data, &p) != nil || entry.Name() != "logout-"+p.ID+".json" ||
			p.Generation != s.id.Generation || p.Login == "" || p.User == "" || p.At.IsZero() ||
			!p.Scope.valid() || (p.Source != "browser" && p.Source != "script") {
			return errEmergency
		}
		if err = s.resumeLogout(p); err != nil {
			return err
		}
		if os.Remove(path) != nil || syncDir(s.dir) != nil {
			return errFiles
		}
	}
	return nil
}

func (s *State) resumeLogout(p pendingLogout) error {
	tx, err := s.db.Begin()
	if err != nil {
		return errDatabase
	}
	defer tx.Rollback()
	var done bool
	if tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM global_audit WHERE id=? AND action='logout'
 AND generation=? AND subject=? AND related=? AND outcome='committed')`, p.ID, p.Generation, p.User, p.Login).Scan(&done) != nil {
		return errDatabase
	}
	if done {
		return nil
	}
	if _, err = tx.Exec(`INSERT INTO global_audit VALUES(lower(hex(randomblob(16))),?,?,'local_server','recover_logout',?,'interrupted_logout','blocked',?)`,
		p.At.Format(time.RFC3339Nano), p.Generation, p.User, p.ID); err != nil {
		return errAudit
	}
	return s.finishLogout(tx, p)
}

func (s *State) blocked(user Session) bool {
	if _, pending := s.restrictions.Load(user.UserID); pending {
		return true
	}
	blocked := false
	s.blocks.Range(func(_, value any) bool {
		p := value.(pendingLogout)
		blocked = p.User == user.UserID && (p.Scope == "all" || p.Login == user.loginID)
		return !blocked
	})
	return blocked
}
