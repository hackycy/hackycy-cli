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
			s.commit("reset_admin", s.id.Server, "terminal_required", "refused", nil))
	}
	var id string
	err = s.db.QueryRow("SELECT id FROM users WHERE username=? AND administrator=1 AND enabled=1", username).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) || (s.phase != "complete" && id != s.id.Admin) {
		return errors.Join(errors.New("proxy reset requires an existing active administrator"),
			s.commit("reset_admin", s.id.Server, "no_active_administrator", "refused", nil))
	}
	if err != nil {
		return errDatabase
	}
	password := rand.Text()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return errAccount
	}
	err = s.commit("reset_admin", id, "local_operator", "committed", func(tx *sql.Tx) error {
		// Sessions must match the current credential version.
		var target string
		err := tx.QueryRow(`UPDATE users SET password_hash=?,password_change_required=1,
			credential_version=credential_version+1
			WHERE id=? AND username=? AND administrator=1 AND enabled=1 RETURNING id`, hash, id, username).Scan(&target)
		if err != nil {
			return err
		}
		_, err = tx.Exec("UPDATE server SET phase='delivered' WHERE phase='account'")
		return err
	})
	if err != nil {
		return recovery(root, now, err)
	}
	if id == s.id.Admin {
		file := filepath.Join(root, PasswordFile)
		if !absent(file) && (!privatePath(file, false) || os.Remove(file) != nil || syncDir(root) != nil) {
			return errors.New("proxy reset committed, initial file cleanup failed; retry local reset")
		}
		if s.phase != "complete" {
			if err := s.finish(); err != nil {
				return recovery(root, now, err)
			}
		}
	}
	return deliver(password)
}
