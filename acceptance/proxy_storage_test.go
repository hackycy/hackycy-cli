//go:build acceptance

package acceptance

import (
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ncruces/go-sqlite3"
)

func TestProxyStorageConcurrentCommits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.db")
	seedServer(t, path)
	writers := []*sqlite3.Conn{openServer(t, path), openServer(t, path)}
	requests := []string{"alice", "bob"}
	start := make(chan struct{})
	var attempts sync.WaitGroup
	var results [2]error
	for i, db := range writers {
		attempts.Go(func() {
			<-start
			results[i] = stageChange(db, requests[i])
		})
	}
	close(start)
	attempts.Wait()
	first, second := 0, 1
	if results[0] != nil {
		first, second = 1, 0
	}
	mustStore(t, results[first])
	if err := results[second]; !errors.Is(err, sqlite3.BUSY) {
		t.Fatalf("second writer got %v, want SQLITE_BUSY", err)
	}
	t.Logf("%s holds V11, %s got SQLITE_BUSY", requests[first], requests[second])
	checkSnapshot(t, writers[second], "10:seed")
	mustStore(t, writers[first].Exec("COMMIT"))
	mustStore(t, stageChange(writers[second], requests[second]))
	mustStore(t, writers[second].Exec("COMMIT"))
	for _, db := range writers {
		mustStore(t, db.Close())
	}
	checkSnapshot(t, openServer(t, path), "10:seed,11:"+requests[first]+",12:"+requests[second])
}

func mustStore(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func openServer(t *testing.T, path string) *sqlite3.Conn {
	t.Helper()
	db, err := sqlite3.Open(path)
	mustStore(t, err)
	t.Cleanup(func() { mustStore(t, db.Close()) })
	mustStore(t, db.Exec("PRAGMA synchronous=FULL"))
	return db
}

func seedServer(t *testing.T, path string) {
	t.Helper()
	db := openServer(t, path)
	mustStore(t, db.Exec(`
		PRAGMA journal_mode=WAL;
		CREATE TABLE hosts(name TEXT PRIMARY KEY, version INTEGER NOT NULL, backend TEXT NOT NULL);
		CREATE TABLE revisions(version INTEGER PRIMARY KEY, request TEXT NOT NULL UNIQUE);
		CREATE TABLE results(version INTEGER PRIMARY KEY, request TEXT NOT NULL UNIQUE);
		CREATE TABLE pending(version INTEGER PRIMARY KEY, request TEXT NOT NULL UNIQUE);
		CREATE TABLE audit(version INTEGER PRIMARY KEY, request TEXT NOT NULL UNIQUE);
	`))
	journal := scalar(t, db, "PRAGMA journal_mode")
	sync := scalar(t, db, "PRAGMA synchronous")
	if journal != "wal" || sync != "2" {
		t.Fatalf("want WAL and synchronous=FULL, got %s and %s", journal, sync)
	}
	t.Logf("SQLite=%s journal=%s synchronous=%s", scalar(t, db, "SELECT sqlite_version()"), journal, sync)
	mustStore(t, stageChange(db, "seed"))
	mustStore(t, db.Exec("COMMIT"))
	mustStore(t, db.Close())
}

// Leave the transaction open so the caller controls the interruption point.
func stageChange(db *sqlite3.Conn, request string) error {
	tx, err := db.BeginImmediate()
	if err != nil {
		return err
	}
	err = db.Exec(`
		INSERT INTO revisions SELECT coalesce(max(version), 9) + 1, ` + sqlite3.Quote(request) + ` FROM revisions;
		INSERT OR REPLACE INTO hosts
			SELECT 'shop.test', version, request || '.backend.test' FROM revisions ORDER BY version DESC LIMIT 1;
		INSERT INTO results SELECT * FROM revisions ORDER BY version DESC LIMIT 1;
		INSERT INTO pending SELECT * FROM revisions ORDER BY version DESC LIMIT 1;
		INSERT INTO audit SELECT * FROM revisions ORDER BY version DESC LIMIT 1;
	`)
	if err != nil {
		// ABORT can leave earlier statements pending on this connection.
		return errors.Join(err, tx.Rollback())
	}
	return nil
}

func scalar(t *testing.T, db *sqlite3.Conn, query string) string {
	t.Helper()
	stmt, _, err := db.Prepare(query)
	mustStore(t, err)
	defer stmt.Close()
	if !stmt.Step() {
		t.Fatalf("%s returned no rows: %v", query, stmt.Err())
	}
	value := stmt.ColumnText(0)
	if stmt.Step() || stmt.Err() != nil {
		t.Fatalf("%s expected one row: %v", query, stmt.Err())
	}
	return value
}

func checkSnapshot(t *testing.T, db *sqlite3.Conn, want string) {
	t.Helper()
	if got := scalar(t, db, "PRAGMA integrity_check"); got != "ok" {
		t.Fatalf("integrity_check: %s", got)
	}
	for _, table := range []string{"revisions", "results", "pending", "audit"} {
		got := scalar(t, db, "SELECT group_concat(version || ':' || request ORDER BY version) FROM "+table)
		if got != want {
			t.Fatalf("%s = %q, want %q", table, got, want)
		}
	}
	target := scalar(t, db, "SELECT name || '=' || version || ':' || backend FROM hosts")
	current := want[strings.LastIndex(want, ",")+1:]
	if target != "shop.test="+current+".backend.test" {
		t.Fatalf("unexpected Host target %q for latest change %q", target, current)
	}
	t.Logf("integrity_check=ok %s revisions=results=pending=audit=[%s]", target, want)
}

func TestProxyStorageOnlineBackup(t *testing.T) {
	t.Run("pinned", func(t *testing.T) {
		checkOnlineBackup(t, true, "10:seed,11:alice", "master-1/data-1")
	})
	t.Run("unpinned-control", func(t *testing.T) {
		checkOnlineBackup(t, false, "10:seed,11:alice,12:bob", "master-2/data-2")
	})
}

func checkOnlineBackup(t *testing.T, pin bool, want, keys string) {
	path := filepath.Join(t.TempDir(), "server.db")
	seedServer(t, path)
	writer := openServer(t, path)
	mustStore(t, stageChange(writer, "alice"))
	mustStore(t, writer.Exec(`
		CREATE TABLE identity(server TEXT, generation INTEGER, keys TEXT);
		INSERT INTO identity VALUES ('server-A',1,'master-1/data-1');
		COMMIT;
	`))

	source := openServer(t, path)
	// Pin the WAL read snapshot across steps. Otherwise a concurrent commit
	// can advance the backup beyond the recorded starting revision.
	if pin {
		mustStore(t, source.Exec("BEGIN"))
	}
	start := time.Now().UTC()
	checkSnapshot(t, source, "10:seed,11:alice")
	backupPath := filepath.Join(t.TempDir(), "backup.db")
	backup, err := source.BackupInit("main", backupPath)
	mustStore(t, err)
	defer backup.Close()
	done, err := backup.Step(1)
	mustStore(t, err)
	if done || backup.Remaining() == 0 {
		t.Fatal("backup finished before concurrent write")
	}
	t.Logf("backup started=%s remaining=%d/%d pages", start.Format(time.RFC3339Nano), backup.Remaining(), backup.PageCount())

	mustStore(t, stageChange(writer, "bob"))
	mustStore(t, writer.Exec("UPDATE identity SET keys='master-2/data-2'; COMMIT"))
	checkSnapshot(t, writer, "10:seed,11:alice,12:bob")
	if got := scalar(t, writer, "SELECT keys FROM identity"); got != "master-2/data-2" {
		t.Fatalf("V12 key versions = %s", got)
	}
	done, err = backup.Step(-1)
	mustStore(t, err)
	if !done || backup.Remaining() != 0 {
		t.Fatal("incomplete backup")
	}
	mustStore(t, backup.Close())
	if pin {
		mustStore(t, source.Exec("COMMIT"))
	}

	// Open only the finished database in a fresh directory, without any sidecars.
	copyPath := filepath.Join(t.TempDir(), "copy.db")
	mustStore(t, os.Rename(backupPath, copyPath))
	data, err := os.ReadFile(copyPath)
	mustStore(t, err)
	copyDB, err := sqlite3.OpenFlags(copyPath, sqlite3.OPEN_READONLY)
	mustStore(t, err)
	defer copyDB.Close()
	checkSnapshot(t, copyDB, want)
	meta := scalar(t, copyDB, "SELECT server || '/' || generation || '/' || keys FROM identity")
	if meta != "server-A/1/"+keys {
		t.Fatalf("wrong backup identity or key versions: %s", meta)
	}
	t.Logf("source=server.db pinned=%t server/generation/keys=%s backup_sha256=%x", pin, meta, sha256.Sum256(data))
}

func TestProxyStorageAuditFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.db")
	seedServer(t, path)
	db := openServer(t, path)
	// Reject the last insert after the Host, version, result and pending
	// operation have already been written in the same transaction.
	mustStore(t, db.Exec(`
		CREATE TEMP TRIGGER reject_audit BEFORE INSERT ON audit
		BEGIN SELECT RAISE(ABORT, 'audit unavailable'); END;
	`))
	if err := stageChange(db, "alice"); !errors.Is(err, sqlite3.CONSTRAINT_TRIGGER) {
		t.Fatalf("expected audit rejection, got %v", err)
	}
	checkSnapshot(t, db, "10:seed")
	mustStore(t, db.Exec("DROP TRIGGER reject_audit"))
	mustStore(t, stageChange(db, "alice"))
	mustStore(t, db.Exec("COMMIT"))
	mustStore(t, db.Close())
	checkSnapshot(t, openServer(t, path), "10:seed,11:alice")
}
