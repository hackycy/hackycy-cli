package proxystate

import (
	"crypto/rand"
	"database/sql"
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
 run TEXT NOT NULL, previous_run TEXT
) STRICT;
CREATE TABLE users (
	id TEXT PRIMARY KEY, username TEXT UNIQUE NOT NULL, password_hash BLOB NOT NULL,
	administrator INTEGER NOT NULL, enabled INTEGER NOT NULL,
	password_change_required INTEGER NOT NULL, credential_version INTEGER NOT NULL
) STRICT;
CREATE TABLE global_audit (
	id TEXT PRIMARY KEY, recorded_at TEXT NOT NULL, generation TEXT NOT NULL,
	source TEXT NOT NULL, action TEXT NOT NULL, subject TEXT NOT NULL,
	reason TEXT NOT NULL, outcome TEXT NOT NULL
) STRICT;`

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

// Only fixed event codes and stable local IDs belong here. Never persist raw
// errors, input arguments, password material or paths as audit fields.
func (s *State) commit(action, subject, reason, outcome string, change func(*sql.Tx) error) error {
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
	_, err = tx.Exec("INSERT INTO global_audit VALUES(?,?,?,?,?,?,?,?)",
		rand.Text(), s.now().UTC().Format(time.RFC3339Nano), s.id.Generation,
		"local_server", action, subject, reason, outcome)
	if err != nil || tx.Commit() != nil {
		return errAudit
	}
	return nil
}
