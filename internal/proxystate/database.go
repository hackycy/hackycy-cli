package proxystate

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"path/filepath"
	"time"

	"github.com/ncruces/go-sqlite3"
	"github.com/ncruces/go-sqlite3/driver"
)

const schema = `
CREATE TABLE server (
	singleton INTEGER PRIMARY KEY CHECK(singleton=1),
	server_id TEXT NOT NULL, generation TEXT NOT NULL, key_id TEXT NOT NULL,
	initial_admin TEXT NOT NULL, phase TEXT NOT NULL, pending_hash BLOB,
	run TEXT NOT NULL, previous_run TEXT, cleanup_pending INTEGER NOT NULL DEFAULT 0
) STRICT;
CREATE TABLE users (
	id TEXT PRIMARY KEY, username TEXT UNIQUE NOT NULL, password_hash BLOB NOT NULL,
	administrator INTEGER NOT NULL, enabled INTEGER NOT NULL,
	password_change_required INTEGER NOT NULL, credential_version TEXT NOT NULL REFERENCES global_audit(id) DEFERRABLE INITIALLY DEFERRED
) STRICT;
CREATE TABLE global_audit (
	id TEXT PRIMARY KEY, recorded_at TEXT NOT NULL, generation TEXT NOT NULL,
	source TEXT NOT NULL, action TEXT NOT NULL, subject TEXT NOT NULL,
	reason TEXT NOT NULL, outcome TEXT NOT NULL, related TEXT NOT NULL
) STRICT;
CREATE VIEW startup_audit AS
	SELECT id, recorded_at, generation, source, action, subject, reason, outcome, related
	FROM global_audit WHERE source='local_server';`

func database(dir string) (*sql.DB, error) {
	path, err := filepath.Abs(filepath.Join(dir, "server.db"))
	if err != nil || !privatePath(path, false) {
		return nil, errDatabase
	}
	db, err := driver.Open(path, func(conn *sqlite3.Conn) error {
		return conn.Exec("PRAGMA synchronous=FULL; PRAGMA foreign_keys=ON; PRAGMA trusted_schema=OFF")
	})
	if err != nil {
		return nil, errDatabase
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

type audit struct {
	id, action, subject, reason, outcome, related string
}

// Only fixed event codes and stable local IDs belong here. Never persist raw
// errors, input arguments, password material or paths as audit fields.
func (s *State) commit(event audit, change func(*sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return errDatabase
	}
	defer tx.Rollback()
	if change != nil {
		if err := change(tx); err != nil {
			return errDatabase
		}
	}
	if event.id == "" {
		event.id = rand.Text()
	}
	return s.record(tx, Request{ID: event.id, Source: "local_server"}, event)
}

// Commit the state change and its audit row in the same transaction.
func (s *State) record(tx *sql.Tx, req Request, event audit) error {
	if event.outcome == "" {
		event.outcome = "committed"
	}
	_, err := tx.Exec("INSERT INTO global_audit VALUES(?,?,?,?,?,?,?,?,?)",
		req.ID, s.now().UTC().Format(time.RFC3339Nano), s.id.Generation,
		req.Source, event.action, event.subject, event.reason, event.outcome, event.related)
	if err != nil || tx.Commit() != nil {
		return errAudit
	}
	return nil
}

// Missing receipts mean unknown, including a crash after the write but before
// the receipt transaction. Neither case permits replaying the credential.
func (s *State) present(claim audit, write func(string) error, password string) error {
	err := write(password)
	outcome := "written"
	if err != nil {
		outcome = "unconfirmed"
	}
	if claim.action == "reset_admin" {
		checkpoint("reset-presented")
	} else {
		checkpoint("presented")
	}
	auditErr := s.commit(audit{action: "presentation", subject: claim.subject, reason: claim.reason, outcome: outcome, related: claim.id}, nil)
	if err != nil {
		return &presentationFailure{errors.Join(err, auditErr)}
	}
	return auditErr
}
