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
	"sync"
	"time"

	"github.com/hackycy/hackycy-cli/internal/windowsacl"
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

type phase string

const (
	registered      phase = "registered"
	accountCreated  phase = "account"
	deliveryClaimed phase = "delivered"
	completed       phase = "complete"
)

type State struct {
	restrictions   sync.Map // user ID -> pending restriction
	blocks         sync.Map // pending logout request ID -> pendingLogout
	dir            string
	db             *sql.DB
	now            func() time.Time
	id             identity
	run            runMarker
	started        bool
	phase          phase
	complete       bool
	initialDeleted bool
	hub            *eventHub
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
		case "control.new", "restricted-recovery.json", "restricted-recovery.json.next", "identity.json", "identity.json.next", "emergency.json", "emergency.json.next":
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
		if db.Close() != nil || err != nil || pending.phase != registered {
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
	password, hash, err := newPassword()
	if err != nil {
		return err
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
	err = s.commit(audit{action: "initialize", subject: s.id.Server, reason: "fresh_directory", outcome: "registered"}, func(tx *sql.Tx) error {
		if _, err := tx.Exec(schema); err != nil {
			return err
		}
		_, err := tx.Exec("INSERT INTO server VALUES(1,?,?,?,?,'registered',?,?,NULL,0)",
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
	s := &State{dir: filepath.Join(root, "control"), now: now, hub: newEventHub()}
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
	if s.phase != completed && s.run.Status != "ready" {
		return errRun
	}
	if s.phase != completed {
		if err := s.checkProgress(); err != nil {
			return err
		}
	} else if !s.complete {
		return errIdentity
	}
	if s.phase == registered {
		var users int
		if s.db.QueryRow("SELECT count(*) FROM users").Scan(&users) != nil || users != 0 {
			return errAccount
		}
	} else {
		if !absent(s.path(PasswordFile)) {
			return errFiles
		}
		// A recycled name never proves that the original identity survived.
		// Only an audited deletion after initialization permits its absence.
		var present bool
		err := s.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM users WHERE id=? AND username='admin'),
 EXISTS(SELECT 1 FROM global_audit WHERE generation=? AND action='delete_user' AND subject=? AND outcome='committed')`,
			s.id.Admin, s.id.Generation, s.id.Admin).Scan(&present, &s.initialDeleted)
		if err != nil || present == s.initialDeleted || s.initialDeleted && s.phase != completed {
			return errAccount
		}
	}
	return nil
}
