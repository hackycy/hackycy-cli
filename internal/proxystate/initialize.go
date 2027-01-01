package proxystate

import (
	"crypto/rand"
	"database/sql"
	"path/filepath"

	"golang.org/x/crypto/bcrypt"
)

// Only unfinished registrations need their original audit trail to resume.
// A stale phase alone must never authorize a second account or presentation.
func (s *State) checkProgress() error {
	var registrations, accounts, claims, resets, finishes int
	err := s.db.QueryRow(`SELECT
		count(*) FILTER (WHERE action='initialize' AND subject=? AND outcome='registered'),
		count(*) FILTER (WHERE action='create_admin' AND subject=?),
		count(*) FILTER (WHERE action='deliver_initial' AND subject=?),
		count(*) FILTER (WHERE action='reset_admin' AND subject=? AND outcome='committed'),
		count(*) FILTER (WHERE action='complete')
		FROM global_audit WHERE generation=?`, s.id.Server, s.id.Admin, s.id.Admin, s.id.Admin, s.id.Generation).
		Scan(&registrations, &accounts, &claims, &resets, &finishes)
	if err != nil || registrations != 1 || finishes != 0 {
		return errIdentity
	}
	switch s.phase {
	case registered:
		if !s.complete && accounts == 0 && claims == 0 && resets == 0 {
			return nil
		}
	case accountCreated:
		if !s.complete && accounts == 1 && claims == 0 && resets == 0 {
			return nil
		}
	case deliveryClaimed:
		if accounts == 1 && claims <= 1 && claims+resets > 0 {
			return nil
		}
	}
	return errIdentity
}

// File publication precedes account creation. Both paths are private, and
// the pending verifier binds either location to this registration.
func (s *State) createAdministrator(file string) error {
	var hash []byte
	if s.db.QueryRow("SELECT pending_hash FROM server").Scan(&hash) != nil {
		return errDatabase
	}
	staged := s.path(PasswordFile)
	if absent(file) {
		if _, err := passwordFromFile(staged, hash); err != nil {
			return errFiles
		}
		if move(staged, file) != nil || syncDir(s.dir) != nil || syncDir(filepath.Dir(file)) != nil {
			return errFiles
		}
	} else if !absent(staged) {
		return errFiles
	}
	checkpoint("file-published")
	if _, err := passwordFromFile(file, hash); err != nil {
		return errFiles
	}
	event := audit{id: rand.Text(), action: "create_admin", subject: s.id.Admin, reason: "initialization", outcome: "committed"}
	err := s.commit(event, func(tx *sql.Tx) error {
		if _, err := tx.Exec("INSERT INTO users VALUES(?,'admin',?,1,1,1,?)", s.id.Admin, hash, event.id); err != nil {
			return err
		}
		_, err := tx.Exec("UPDATE server SET phase='account',pending_hash=NULL")
		return err
	})
	if err != nil {
		return err
	}
	s.phase = accountCreated
	checkpoint("account-created")
	return nil
}

// Claim before writing to the terminal. A failed or interrupted write must
// never be retried. The verified private file remains available independently.
func (s *State) initialize(interactive bool, deliver func(string) error) error {
	file := filepath.Join(filepath.Dir(s.dir), PasswordFile)
	if s.phase == registered {
		if err := s.createAdministrator(file); err != nil {
			return err
		}
	}
	if s.phase == completed {
		if err := s.verifyAdministrators(); err != nil {
			return err
		}
		if s.initialDeleted {
			var cleanup bool
			if s.db.QueryRow("SELECT cleanup_pending FROM server").Scan(&cleanup) != nil {
				return errDatabase
			}
			if cleanup {
				return s.cleanupInitial(file)
			}
			return nil
		}
	}
	var hash []byte
	// The active credential's version is the ID of the audit event that
	// issued it. Keep that event while active, independent of older history.
	var issuedBy string
	var cleanup, required bool
	err := s.db.QueryRow(`SELECT u.password_hash, a.action, s.cleanup_pending, u.password_change_required
		FROM server s JOIN users u ON u.id=s.initial_admin
		JOIN global_audit a ON a.id=u.credential_version AND a.subject=u.id AND a.generation=s.generation
		WHERE a.outcome='committed'
 AND (u.administrator=1 OR EXISTS(SELECT 1 FROM global_audit WHERE action='revoke_administrator' AND subject=u.id AND generation=s.generation AND outcome='committed'))
 AND (u.enabled=1 OR EXISTS(SELECT 1 FROM global_audit WHERE action='disable_user' AND subject=u.id AND generation=s.generation AND outcome='committed'))`).
		Scan(&hash, &issuedBy, &cleanup, &required)
	if err != nil {
		return errAccount
	}
	var password string
	switch issuedBy {
	case "create_admin":
		if cleanup || !required {
			return errAccount
		}
		password, err = passwordFromFile(file, hash)
		if err != nil {
			return err
		}
	case "reset_admin", "reset_password", "change_password":
		if required != (issuedBy != "change_password") || (issuedBy != "reset_admin" && s.phase != completed) {
			return errAccount
		}
		if _, err := bcrypt.Cost(hash); err != nil || s.phase == accountCreated {
			return errAccount
		}
		if cleanup {
			if err := s.cleanupInitial(file); err != nil {
				return err
			}
		}
	default:
		return errAccount
	}
	if s.phase == completed {
		return nil
	}
	if s.phase == accountCreated {
		claim := audit{id: rand.Text(), action: "deliver_initial", subject: s.id.Admin, reason: "terminal", outcome: "claimed"}
		if !interactive {
			claim.reason = "file_location"
			password = ""
		}
		err = s.commit(claim, func(tx *sql.Tx) error {
			_, err := tx.Exec("UPDATE server SET phase='delivered'")
			return err
		})
		if err != nil {
			return err
		}
		checkpoint("delivery-claimed")
		if err := s.present(claim, deliver, password); err != nil {
			return err
		}
	}
	return s.finish()
}

// Only a committed delivery can bridge the marker/SQLite commit gap.
func (s *State) finish() error {
	if !s.complete {
		if writeMarker(s.path("initialization.json"), initialization{s.id, true}) != nil {
			return errFiles
		}
		checkpoint("marked")
	}
	err := s.commit(audit{action: "complete", subject: s.id.Server, reason: "initialization", outcome: "committed"}, func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE server SET phase='complete'")
		return err
	})
	if err == nil {
		checkpoint("complete")
	}
	return err
}

// A legitimate handoff may retire the original administrator. Verify the
// remaining accounts against the issuing events, including local resets
// that still require a password change.
func (s *State) verifyAdministrators() error {
	rows, err := s.db.Query(`SELECT u.id,u.password_hash,u.password_change_required,a.action,
   COALESCE((SELECT action FROM global_audit WHERE generation=? AND subject=u.id
     AND outcome='committed' AND action IN ('create_admin','grant_administrator','revoke_administrator')
     ORDER BY rowid DESC LIMIT 1),'')
 FROM users u LEFT JOIN global_audit a ON a.id=u.credential_version AND a.subject=u.id
   AND a.generation=? AND a.outcome='committed'
 WHERE u.administrator=1 AND u.enabled=1`, s.id.Generation, s.id.Generation)
	if err != nil {
		return errDatabase
	}
	defer rows.Close()
	found := false
	for rows.Next() {
		var id, issued, grant string
		var required bool
		var hash []byte
		if rows.Scan(&id, &hash, &required, &issued, &grant) != nil {
			return errAccount
		}
		if grant != "grant_administrator" && !(grant == "create_admin" && id == s.id.Admin) {
			return errAccount
		}
		switch issued {
		case "create_admin":
			if id != s.id.Admin {
				return errAccount
			}
		case "create_user", "change_password", "reset_password", "reset_admin":
		default:
			return errAccount
		}
		if _, err := bcrypt.Cost(hash); err != nil || required != (issued != "change_password") {
			return errAccount
		}
		found = true
	}
	if rows.Err() != nil || !found {
		return errAccount
	}
	return nil
}

func passwordFromFile(path string, hash []byte) (string, error) {
	raw, err := readPrivate(path)
	if err != nil || len(raw) < 2 || raw[len(raw)-1] != '\n' || bcrypt.CompareHashAndPassword(hash, raw[:len(raw)-1]) != nil {
		return "", errDelivery
	}
	return string(raw[:len(raw)-1]), nil
}
