package proxystate

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const userSchema = `
CREATE TABLE IF NOT EXISTS user_requests (
 request_id TEXT PRIMARY KEY REFERENCES global_audit(id) DEFERRABLE INITIALLY DEFERRED,
 actor_id TEXT NOT NULL, actor_name TEXT NOT NULL, subject_name TEXT NOT NULL,
 key_hash BLOB NOT NULL, intent_hash BLOB NOT NULL, deadline TEXT NOT NULL,
 UNIQUE(actor_id,key_hash)
) STRICT;
CREATE VIEW IF NOT EXISTS user_audit AS
 SELECT a.*, r.actor_id, r.actor_name, r.subject_name FROM global_audit a
 JOIN user_requests r ON r.request_id=a.id OR (a.action IN ('replay_user_request','presentation') AND r.request_id=a.related);`

type UserFailure string

func (e UserFailure) Error() string { return string(e) }

const (
	SelfLogoutRequired UserFailure = "self_logout_required"
	LastAdministrator  UserFailure = "last_administrator"
	UserMissing        UserFailure = "user_not_found"
	InvalidUsername    UserFailure = "invalid_username"
	UsernameTaken      UserFailure = "username_taken"
	KeyConflict        UserFailure = "idempotency_conflict"
)

type UserChange struct {
	Action, Target, Username, Key string
	keyHash, passwordHash         []byte
}

type UserResult struct {
	RequestID         string    `json:"requestId"`
	UserID            string    `json:"userId"`
	DeduplicateUntil  time.Time `json:"deduplicateUntil"`
	Changed           bool      `json:"changed"`
	Replayed          bool      `json:"replayed"`
	TemporaryPassword string    `json:"temporaryPassword,omitempty"`
}

func (change UserChange) fingerprint() []byte {
	return digest(change.Action + "\x00" + change.Target + "\x00" + change.Username)
}

type globalAction string

const (
	accountManagement   globalAction = "user"
	environmentCreation globalAction = "environment"
)

// Global keys cannot move between account management and environment
// creation. An uncommitted emergency restriction also reserves its key.
func (s *State) checkGlobalKey(tx *sql.Tx, actorID string, keyHash []byte, kind globalAction) (restriction, error) {
	var conflict bool
	if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM user_requests WHERE actor_id=?1 AND key_hash=?2 AND ?3<>'user')
 OR EXISTS(SELECT 1 FROM environment_requests WHERE actor_id=?1 AND key_hash=?2 AND scope='' AND ?3<>'environment')`, actorID, keyHash, kind).Scan(&conflict); err != nil {
		return restriction{}, errDatabase
	}
	if conflict {
		return restriction{}, KeyConflict
	}
	var pending restriction
	s.restrictions.Range(func(_, value any) bool {
		p := value.(restriction)
		if p.ActorID == actorID && bytes.Equal(p.KeyHash, keyHash) {
			pending = p
			return false
		}
		return true
	})
	if pending.RequestID != "" && kind != accountManagement {
		return restriction{}, KeyConflict
	}
	return pending, nil
}

// Resolve a retry before looking up the current account. A username can now
// belong to someone else, and a committed deletion has no live target.
func (s *State) replayUser(tx *sql.Tx, req Request, actor Session, change UserChange) (UserResult, error) {
	var r UserResult
	var reason, outcome string
	var matches bool
	err := tx.QueryRow(`SELECT a.id,a.subject,a.reason,a.outcome,r.deadline,
 a.generation=? AND r.intent_hash=? FROM user_requests r JOIN global_audit a ON a.id=r.request_id
 WHERE actor_id=? AND key_hash=?`, s.id.Generation, change.fingerprint(), actor.UserID, change.keyHash).
		Scan(&r.RequestID, &r.UserID, &reason, &outcome, &r.DeduplicateUntil, &matches)
	if errors.Is(err, sql.ErrNoRows) {
		pending, err := s.checkGlobalKey(tx, actor.UserID, change.keyHash, accountManagement)
		if err == KeyConflict {
			return UserResult{}, s.deny(tx, req, change.Action, actor, string(KeyConflict), KeyConflict)
		}
		if err != nil {
			return UserResult{}, err
		}
		if pending.RequestID != "" {
			if pending.UserID != change.Target || pending.Action != change.Action {
				return UserResult{}, s.deny(tx, req, change.Action, actor, "idempotency_conflict", KeyConflict)
			}
			_ = s.record(tx, req, audit{action: "replay_user_request", subject: pending.UserID, reason: "restriction_pending", outcome: "blocked", related: pending.RequestID})
			return UserResult{RequestID: pending.RequestID}, ErrRestrictionPending
		}
		return UserResult{}, nil
	}
	if err != nil {
		return UserResult{}, errDatabase
	}
	if !matches {
		return UserResult{}, s.deny(tx, req, change.Action, actor, "idempotency_conflict", KeyConflict)
	}
	if err := s.record(tx, req, audit{action: "replay_user_request", subject: r.UserID, reason: reason, outcome: outcome, related: r.RequestID}); err != nil {
		return UserResult{}, err
	}
	r.Changed = outcome == "committed"
	r.Replayed = true
	if outcome == "refused" {
		return r, UserFailure(reason)
	}
	return r, nil
}

func validRequestKey(key string) bool {
	return len(key) > 0 && len(key) <= 200 && strings.IndexFunc(key, func(r rune) bool { return r < '!' || r > '~' || r == ',' }) < 0
}

func (s *State) ChangeUser(req Request, change UserChange) (UserResult, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return UserResult{}, errDatabase
	}
	defer tx.Rollback()
	actor, err := s.administrator(tx, req, change.Action)
	if err != nil {
		return UserResult{}, err
	}
	if !validRequestKey(change.Key) {
		return UserResult{}, s.deny(tx, req, change.Action, actor, "invalid_request", ErrInvalidRequest)
	}
	change.keyHash = digest(change.Key)
	if r, err := s.replayUser(tx, req, actor, change); err != nil || r.Replayed {
		return r, err
	}
	if change.Action == "create_user" && (strings.TrimSpace(change.Username) != change.Username || change.Username == "" || utf8.RuneCountInString(change.Username) > 64 || strings.IndexFunc(change.Username, unicode.IsControl) >= 0) {
		return s.finishUser(tx, req, actor, change, Account{}, "refused", InvalidUsername)
	}

	if change.Action != "reset_password" && change.Action != "create_user" {
		return s.updateUser(tx, req, actor, change)
	}

	// Release the single connection for bcrypt, then recheck both permission
	// and the receipt in the same transaction as account creation.
	if tx.Rollback() != nil {
		return UserResult{}, errDatabase
	}
	password, hash, err := newPassword()
	if err != nil {
		return UserResult{}, err
	}
	tx, err = s.db.Begin()
	if err != nil {
		return UserResult{}, errDatabase
	}
	defer tx.Rollback()
	actor, err = s.administrator(tx, req, change.Action)
	if err != nil {
		return UserResult{}, err
	}
	if r, err := s.replayUser(tx, req, actor, change); err != nil || r.Replayed {
		return r, err
	}
	change.passwordHash = hash
	var result UserResult
	if change.Action == "create_user" {
		result, err = s.createUser(tx, req, actor, change)
	} else {
		result, err = s.updateUser(tx, req, actor, change)
	}
	if err == nil {
		result.TemporaryPassword = password
	}
	return result, err
}

func (s *State) createUser(tx *sql.Tx, req Request, actor Session, change UserChange) (UserResult, error) {
	target := Account{UserID: rand.Text(), Username: change.Username}
	res, err := tx.Exec(`INSERT INTO users VALUES(?,?,?,0,1,1,?) ON CONFLICT(username) DO NOTHING`, target.UserID, target.Username, change.passwordHash, req.ID)
	if err != nil {
		return UserResult{}, errDatabase
	}
	if n, err := res.RowsAffected(); err != nil {
		return UserResult{}, errDatabase
	} else if n == 0 {
		return s.finishUser(tx, req, actor, change, Account{}, "refused", UsernameTaken)
	}
	return s.finishUser(tx, req, actor, change, target, "committed", "")
}

func (s *State) finishUser(tx *sql.Tx, req Request, actor Session, change UserChange, target Account, outcome string, failure UserFailure) (UserResult, error) {
	r := UserResult{RequestID: req.ID, UserID: target.UserID, DeduplicateUntil: s.now().UTC().Add(24 * time.Hour), Changed: outcome == "committed"}
	_, err := tx.Exec("INSERT INTO user_requests VALUES(?,?,?,?,?,?,?)", req.ID, actor.UserID, actor.Username, target.Username, change.keyHash, change.fingerprint(), r.DeduplicateUntil.Format(time.RFC3339Nano))
	if err != nil {
		return UserResult{}, errDatabase
	}
	event := audit{action: change.Action, subject: target.UserID, reason: "administrator", outcome: outcome, related: actor.loginID}
	if failure != "" {
		event.reason = string(failure)
	}
	if err = s.record(tx, req, event); err != nil {
		return UserResult{}, err
	}
	if failure != "" {
		return r, failure
	}
	return r, nil
}

// RecordUserDelivery describes the server's write, never receipt by the client.
// The response is already final. A missing record means unknown and cannot
// authorize a second presentation of the committed credential.
func (s *State) RecordUserDelivery(req Request, userID string, written bool) {
	outcome := "unconfirmed"
	if written {
		outcome = "written"
	}
	tx, err := s.db.Begin()
	if err != nil {
		return
	}
	defer tx.Rollback()
	_ = s.record(tx, Request{ID: rand.Text(), Source: req.Source}, audit{action: "presentation", subject: userID, reason: "temporary_password", outcome: outcome, related: req.ID})
}
