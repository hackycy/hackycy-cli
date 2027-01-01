package proxystate

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// ResetAdministrator is offline and never provisions an empty directory.
// The caller owns the same writer lock as normal startup.
func ResetAdministrator(root string, now func() time.Time, username string, interactive bool, deliver func(string) error) (err error) {
	if absent(filepath.Join(root, "control")) {
		return errors.New("proxy reset requires an existing administrator")
	}
	s, err := open(root, now)
	if err != nil {
		return recovery(root, now, err)
	}
	defer func() { err = errors.Join(err, s.Close()) }()
	if !interactive {
		return errors.Join(errors.New("proxy reset requires an interactive terminal"),
			s.commit(audit{action: "reset_admin", subject: s.id.Server, reason: "terminal_required", outcome: "refused"}, nil))
	}
	var id string
	err = s.db.QueryRow("SELECT id FROM users WHERE username=? AND administrator=1 AND enabled=1", username).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) || (s.phase != completed && id != s.id.Admin) {
		return errors.Join(errors.New("proxy reset requires an existing active administrator"),
			s.commit(audit{action: "reset_admin", subject: s.id.Server, reason: "no_active_administrator", outcome: "refused"}, nil))
	}
	if err != nil {
		return errDatabase
	}
	file := filepath.Join(root, PasswordFile)
	if id == s.id.Admin && !absent(file) && !privatePath(file, false) {
		return errors.Join(errors.New("proxy reset refused: secure or remove the unsafe initial password file before resetting"),
			s.commit(audit{action: "reset_admin", subject: id, reason: "unsafe_password_file", outcome: "refused"}, nil))
	}
	password, hash, err := newPassword()
	if err != nil {
		return err
	}
	if _, err = s.db.Exec(sessionSchema); err != nil {
		return errDatabase
	}
	claim := audit{id: rand.Text(), action: "reset_admin", subject: id, reason: "local_operator", outcome: "committed"}
	err = s.commit(claim, func(tx *sql.Tx) error {
		if err := s.revoke(tx, Request{Source: "local_server"}, id, "reset_admin", "", true); err != nil {
			return err
		}
		var target string
		err := tx.QueryRow(`UPDATE users SET password_hash=?,password_change_required=1,
			credential_version=?
			WHERE id=? AND username=? AND administrator=1 AND enabled=1 RETURNING id`, hash, claim.id, id, username).Scan(&target)
		if err != nil {
			return err
		}
		_, err = tx.Exec(`UPDATE server SET cleanup_pending=1,
			phase=CASE WHEN phase='account' THEN 'delivered' ELSE phase END WHERE initial_admin=?`, id)
		return err
	})
	if err != nil {
		return recovery(root, now, err)
	}
	checkpoint("reset-claimed")
	if id == s.id.Admin {
		if err := s.cleanupInitial(file); err != nil {
			return recovery(root, now, err)
		}
		if s.phase != completed {
			if err := s.finish(); err != nil {
				return recovery(root, now, err)
			}
		}
	}
	return s.present(claim, deliver, password)
}

func newPassword() (string, []byte, error) {
	password := rand.Text()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", nil, errAccount
	}
	return password, hash, nil
}

// A committed reset invalidates the old credential even if removal is
// interrupted. Only that transaction may authorize cleanup at next startup.
func (s *State) cleanupInitial(file string) error {
	if !absent(file) && (!privatePath(file, false) || os.Remove(file) != nil || syncDir(filepath.Dir(file)) != nil) {
		return errors.New("proxy restricted recovery: reset committed, secure or remove stale initial password file and retry local reset")
	}
	if _, err := s.db.Exec("UPDATE server SET cleanup_pending=0"); err != nil {
		return errDatabase
	}
	return nil
}
