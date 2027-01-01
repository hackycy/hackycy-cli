package proxystate

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"
)

var ErrRestrictionPending = errors.New("account blocked, restriction audit pending")

type restriction struct {
	Generation string    `json:"generation"`
	RequestID  string    `json:"requestId"`
	Source     string    `json:"source"`
	ActorID    string    `json:"actorId"`
	ActorName  string    `json:"actorName"`
	LoginID    string    `json:"loginId"`
	UserID     string    `json:"userId"`
	Action     string    `json:"action"`
	KeyHash    []byte    `json:"keyHash"`
	BlockedAt  time.Time `json:"blockedAt"`
}

func restrictsAccess(action string) bool {
	return action == "force_logout" || action == "disable_user" || action == "revoke_administrator"
}

// Authorize and check the last administrator before publishing this intent.
// The block takes effect before the database connection can be released.
func (s *State) restrict(tx *sql.Tx, req Request, actor Session, change UserChange, u Account) (UserResult, error) {
	p := restriction{s.id.Generation, req.ID, req.Source, actor.UserID, actor.Username, actor.loginID, u.UserID, change.Action, change.keyHash, s.now().UTC()}
	path := s.path("restriction-" + req.ID + ".json")
	s.restrictions.Store(u.UserID, p)
	saved := writeMarker(path, p) == nil
	r, err := s.applyUser(tx, req, actor, change, u, "", nil)
	if err != nil {
		if !saved {
			_ = writeMarker(path, p)
		}
		return UserResult{}, ErrRestrictionPending
	}
	s.restrictions.Delete(u.UserID)
	if saved {
		_ = os.Remove(path)
	}
	return r, nil
}

func (s *State) resumeRestrictions() error {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return errFiles
	}
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "restriction-") {
			continue
		}
		path := s.path(entry.Name())
		data, err := readPrivate(path)
		var p restriction
		if err != nil || json.Unmarshal(data, &p) != nil || entry.Name() != "restriction-"+p.RequestID+".json" ||
			p.Generation != s.id.Generation || !restrictsAccess(p.Action) || p.BlockedAt.IsZero() || len(p.KeyHash) != 32 ||
			(p.Source != "script" && p.Source != "browser") {
			return errEmergency
		}
		if err = s.resumeRestriction(p); err != nil {
			return err
		}
		if os.Remove(path) != nil || syncDir(s.dir) != nil {
			return errFiles
		}
	}
	return nil
}

func (s *State) resumeRestriction(p restriction) error {
	tx, err := s.db.Begin()
	if err != nil {
		return errDatabase
	}
	defer tx.Rollback()
	// A committed intent must never revoke sessions issued after the commit.
	var done, verified bool
	if tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM global_audit WHERE id=? AND generation=? AND subject=? AND action=? AND outcome='committed'),
 EXISTS(SELECT 1 FROM global_audit WHERE id=? AND generation=? AND subject=? AND action='login' AND outcome='committed')`,
		p.RequestID, p.Generation, p.UserID, p.Action, p.LoginID, p.Generation, p.ActorID).Scan(&done, &verified) != nil {
		return errDatabase
	}
	if done {
		return nil
	}
	if !verified {
		return errEmergency
	}
	_, err = tx.Exec(`INSERT INTO global_audit VALUES(lower(hex(randomblob(16))),?,?,'local_server','recover_restriction',?,'interrupted_restriction','blocked',?)`,
		p.BlockedAt.Format(time.RFC3339Nano), p.Generation, p.UserID, p.RequestID)
	if err != nil {
		return errAudit
	}
	actor := Session{UserID: p.ActorID, Username: p.ActorName, loginID: p.LoginID, Administrator: true}
	change := UserChange{Action: p.Action, Target: p.UserID, keyHash: p.KeyHash}
	_, err = s.updateUser(tx, Request{ID: p.RequestID, Source: p.Source}, actor, change, "", nil)
	return err
}
