// Package proxystate owns the control plane's persistent identity and accounts.
// Callers hold the state directory's exclusive writer lock through Close.
package proxystate

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/hackycy/hackycy-cli/internal/windowsacl"
	"golang.org/x/crypto/bcrypt"
)

const PasswordFile = "initial-admin-password"

var (
	errFiles     = errors.New("proxy restricted recovery: cannot verify private state files")
	errDatabase  = errors.New("proxy restricted recovery: database unavailable or inconsistent")
	errAudit     = errors.New("proxy restricted recovery: cannot commit global audit and state")
	errIdentity  = errors.New("proxy restricted recovery: inconsistent identity or initialization marker")
	errEmergency = errors.New("proxy restricted recovery: local emergency record requires verification")
	errAccount   = errors.New("proxy restricted recovery: cannot verify administrator")
	errDelivery  = errors.New("proxy restricted recovery: initial password unavailable or uncertain, use --reset-admin admin locally")
)

type identity struct {
	Server     string `json:"server"`
	Generation string `json:"generation"`
	KeyID      string `json:"key_id"`
	Admin      string `json:"initial_admin"`
}

type initialization struct {
	identity
	Complete bool `json:"complete"`
}

type emergencyRecord struct {
	Server     string `json:"server"`
	Generation string `json:"generation"`
	Blocked    bool   `json:"blocked"`
}

type State struct {
	dir      string
	db       *sql.DB
	now      func() time.Time
	id       identity
	run      runMarker
	started  bool
	phase    string
	complete bool
}

func keyID(key []byte) string {
	sum := sha256.Sum256(key)
	return "1:" + hex.EncodeToString(sum[:])
}

func (s *State) path(name string) string { return filepath.Join(s.dir, name) }

// Register an empty database, a key and one pending credential together. The
// directory rename publishes the identity before any account can be created.
func (s *State) register(root string) error {
	stage := s.dir + ".new"
	resume := !absent(stage)
	entries, err := os.ReadDir(root)
	if err != nil {
		return errFiles
	}
	for _, entry := range entries {
		switch entry.Name() {
		case ".writer.lock":
		case "agent", "https":
			if !entry.IsDir() {
				return errFiles
			}
		case "control.new", "identity.json", "identity.json.next", "emergency.json", "emergency.json.next":
			if !resume {
				return errFiles
			}
		default:
			return errFiles
		}
	}
	if !resume {
		if err := s.stage(stage); err != nil {
			return err
		}
		checkpoint("staged")
	} else {
		if !privatePath(stage, true) {
			return errFiles
		}
		pending := &State{dir: stage, now: s.now}
		db, err := database(stage)
		if err != nil {
			return err
		}
		pending.db = db
		err = pending.load(true)
		if db.Close() != nil || err != nil || pending.phase != "registered" {
			return errIdentity
		}
		s.id = pending.id
	}
	identityPath := filepath.Join(root, "identity.json")
	emergencyPath := filepath.Join(root, "emergency.json")
	if absent(identityPath) && !absent(emergencyPath) {
		return errIdentity
	}
	if err := ensureMarker(identityPath, s.id); err != nil {
		return err
	}
	checkpoint("identity-published")
	if err := ensureMarker(emergencyPath, emergencyRecord{s.id.Server, s.id.Generation, false}); err != nil {
		return err
	}
	if move(stage, s.dir) != nil || syncDir(root) != nil {
		return errFiles
	}
	checkpoint("registered")
	return nil
}

func ensureMarker(path string, marker any) error {
	if absent(path) && writeMarker(path, marker) != nil {
		return errFiles
	}
	if !matches(path, marker) {
		return errIdentity
	}
	return nil
}

func (s *State) stage(stage string) error {
	if os.Mkdir(stage, 0700) != nil || windowsacl.EnsurePrivateDirectory(stage) != nil {
		return errFiles
	}
	key := make([]byte, 32)
	rand.Read(key)
	s.id = identity{rand.Text(), rand.Text(), keyID(key), rand.Text()}
	password := rand.Text()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return errAccount
	}
	if create(filepath.Join(stage, "master.key"), key) != nil ||
		create(filepath.Join(stage, PasswordFile), []byte(password+"\n")) != nil ||
		create(filepath.Join(stage, "server.db"), nil) != nil ||
		writeMarker(filepath.Join(stage, "initialization.json"), initialization{s.id, false}) != nil ||
		writeMarker(filepath.Join(stage, "run.json"), s.marker("", "ready")) != nil {
		return errFiles
	}
	db, err := database(stage)
	if err != nil {
		return err
	}
	s.db = db
	defer db.Close()
	err = s.commit("initialize", s.id.Server, "fresh_directory", "registered", func(tx *sql.Tx) error {
		if _, err := tx.Exec(schema); err != nil {
			return err
		}
		_, err := tx.Exec("INSERT INTO server VALUES(1,?,?,?,?,'registered',?,?,NULL)",
			s.id.Server, s.id.Generation, s.id.KeyID, s.id.Admin, hash, s.marker("", "ready").record())
		return err
	})
	if err != nil {
		return err
	}
	if db.Close() != nil || syncDir(stage) != nil || syncDir(filepath.Dir(stage)) != nil {
		return errFiles
	}
	return nil
}

func Open(root string, now func() time.Time) (*State, error) {
	s, err := open(root, now)
	if err != nil {
		return nil, recovery(root, now, err)
	}
	return s, nil
}

func open(root string, now func() time.Time) (*State, error) {
	s := &State{dir: filepath.Join(root, "control"), now: now}
	if absent(s.dir) {
		if err := s.register(root); err != nil {
			return nil, err
		}
	}
	if !privatePath(s.dir, true) || !absent(s.dir+".new") {
		return nil, errFiles
	}
	db, err := database(s.dir)
	if err != nil {
		return nil, err
	}
	s.db = db
	if err := s.load(false); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func matches(path string, want any) bool {
	raw, err := readPrivate(path)
	expected, _ := json.Marshal(want)
	return err == nil && bytes.Equal(raw, expected)
}

func (s *State) load(staged bool) error {
	root := filepath.Dir(s.dir)
	var mark initialization
	data, err := readPrivate(s.path("initialization.json"))
	if err != nil || json.Unmarshal(data, &mark) != nil {
		return errFiles
	}
	if !matches(s.path("initialization.json"), mark) || !staged && !matches(filepath.Join(root, "identity.json"), mark.identity) {
		return errIdentity
	}
	if !staged && !matches(filepath.Join(root, "emergency.json"), emergencyRecord{mark.Server, mark.Generation, false}) {
		return errEmergency
	}
	key, err := readPrivate(s.path("master.key"))
	if err != nil || len(key) != 32 || keyID(key) != mark.KeyID {
		return errors.New("proxy restricted recovery: restore matching master key")
	}
	var integrity string
	if s.db.QueryRow("PRAGMA integrity_check").Scan(&integrity) != nil || integrity != "ok" {
		return errDatabase
	}
	err = s.db.QueryRow("SELECT server_id,generation,key_id,initial_admin,phase FROM server WHERE singleton=1").
		Scan(&s.id.Server, &s.id.Generation, &s.id.KeyID, &s.id.Admin, &s.phase)
	if err != nil || s.id != mark.identity || s.id.Server == "" || s.id.Generation == "" || s.id.Admin == "" {
		return errDatabase
	}
	s.complete = mark.Complete
	if err := s.checkRun(); err != nil {
		return err
	}
	if s.phase != "complete" && s.run.Status != "ready" {
		return errRun
	}
	switch s.phase {
	case "registered", "account":
		if mark.Complete {
			return errIdentity
		}
	case "delivered": // The completion marker can be on either side of its rename.
	case "complete":
		if !mark.Complete {
			return errIdentity
		}
	default:
		return errIdentity
	}
	if s.phase == "registered" {
		var users int
		if s.db.QueryRow("SELECT count(*) FROM users").Scan(&users) != nil || users != 0 {
			return errAccount
		}
	} else if !absent(s.path(PasswordFile)) {
		return errFiles
	}
	return nil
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
	err := s.commit("create_admin", s.id.Admin, "initialization", "committed", func(tx *sql.Tx) error {
		if _, err := tx.Exec("INSERT INTO users VALUES(?,'admin',?,1,1,1,1)", s.id.Admin, hash); err != nil {
			return err
		}
		_, err := tx.Exec("UPDATE server SET phase='account',pending_hash=NULL")
		return err
	})
	if err != nil {
		return err
	}
	s.phase = "account"
	checkpoint("account-created")
	return nil
}

// Claim before writing to the terminal. A failed or interrupted write must
// never be retried. The verified private file remains available independently.
func (s *State) initialize(deliver func(string) error) error {
	file := filepath.Join(filepath.Dir(s.dir), PasswordFile)
	if s.phase == "registered" {
		if err := s.createAdministrator(file); err != nil {
			return err
		}
	}
	var hash []byte
	var version int
	err := s.db.QueryRow(`SELECT password_hash,credential_version FROM users
		WHERE id=? AND username='admin' AND administrator=1 AND enabled=1 AND password_change_required=1`, s.id.Admin).Scan(&hash, &version)
	if err != nil || version < 1 {
		return errAccount
	}
	var password string
	if version == 1 {
		password, err = passwordFromFile(file, hash)
		if err != nil {
			return err
		}
	} else {
		var resets int
		err = s.db.QueryRow("SELECT count(*) FROM global_audit WHERE action='reset_admin' AND subject=? AND outcome='committed'", s.id.Admin).Scan(&resets)
		if err != nil || resets != version-1 || s.phase == "account" {
			return errAccount
		}
	}
	if s.phase == "complete" {
		return nil
	}
	if s.phase == "account" {
		err = s.commit("deliver_initial", s.id.Admin, "private_file", "committed", func(tx *sql.Tx) error {
			_, err := tx.Exec("UPDATE server SET phase='delivered'")
			return err
		})
		if err != nil {
			return err
		}
		checkpoint("delivery-claimed")
		if err := deliver(password); err != nil {
			return &presentationFailure{err}
		}
		checkpoint("presented")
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
	err := s.commit("complete", s.id.Server, "initialization", "committed", func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE server SET phase='complete'")
		return err
	})
	if err == nil {
		checkpoint("complete")
	}
	return err
}

func passwordFromFile(path string, hash []byte) (string, error) {
	raw, err := readPrivate(path)
	if err != nil || len(raw) < 2 || raw[len(raw)-1] != '\n' || bcrypt.CompareHashAndPassword(hash, raw[:len(raw)-1]) != nil {
		return "", errDelivery
	}
	return string(raw[:len(raw)-1]), nil
}
