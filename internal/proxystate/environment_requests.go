package proxystate

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode"
)

const environmentSchema = `
CREATE TABLE IF NOT EXISTS environment_requests (
 request_id TEXT PRIMARY KEY, generation TEXT NOT NULL, actor_id TEXT NOT NULL,
 actor_name TEXT NOT NULL, login_id TEXT NOT NULL, scope TEXT NOT NULL,
 key_hash BLOB NOT NULL, intent_hash BLOB NOT NULL, deadline TEXT NOT NULL,
 environment_id TEXT NOT NULL, outcome TEXT NOT NULL, reason TEXT NOT NULL,
 UNIQUE(actor_id,scope,key_hash)
) STRICT;`

type EnvironmentChange struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type EnvironmentResult struct {
	RequestID        string    `json:"requestId"`
	EnvironmentID    string    `json:"environmentId"`
	DeduplicateUntil time.Time `json:"deduplicateUntil"`
	Changed          bool      `json:"changed"`
	Replayed         bool      `json:"replayed"`
}

type EnvironmentFailure string

func (e EnvironmentFailure) Error() string { return string(e) }

const (
	InvalidEnvironmentName EnvironmentFailure = "invalid_environment_name"
	EnvironmentNameTaken   EnvironmentFailure = "environment_name_taken"
)

const EnvironmentForbidden EnvironmentFailure = "environment_forbidden"

type environmentWrite struct {
	req                 Request
	actor               Session
	current             Environment
	changedFields       string
	action              string
	keyHash, intentHash []byte
}

func (s *State) ChangeEnvironment(req Request, id, key string, change EnvironmentChange) (EnvironmentResult, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return EnvironmentResult{}, errDatabase
	}
	defer tx.Rollback()
	w := environmentWrite{req: req, action: "create_environment"}
	if id == "" {
		w.actor, err = s.administrator(tx, req, w.action)
	} else {
		w.action = "update_environment"
		w.actor, err = s.authorize(tx, req, w.action)
		if err == nil {
			w.current, err = s.visibleEnvironment(tx, req, w.actor, id, w.action)
		}
	}
	if err != nil {
		return EnvironmentResult{}, err
	}
	if !w.actor.Administrator {
		return EnvironmentResult{}, s.refuseEnvironment(tx, w, EnvironmentForbidden)
	}
	if !validRequestKey(key) {
		return EnvironmentResult{}, s.refuseEnvironment(tx, w, ErrInvalidRequest)
	}
	change.Name = strings.TrimSpace(change.Name)
	content, _ := json.Marshal(change)
	w.keyHash, w.intentHash = digest(key), digest(string(content))
	if result, err := s.replayEnvironment(tx, w); err != nil || result.Replayed {
		return result, err
	}
	if change.Name == "" || strings.IndexFunc(change.Name, unicode.IsControl) >= 0 {
		return s.finishEnvironment(tx, w, id, "refused", InvalidEnvironmentName)
	}
	if id != "" && change.Name == w.current.Name && change.Description == w.current.Description {
		return s.finishEnvironment(tx, w, id, "unchanged", "")
	}
	nameKey := environmentNameKey(change.Name)
	var written sql.Result
	if id == "" {
		id = rand.Text()
		written, err = tx.Exec(`INSERT INTO environments(id,name,description,name_key) VALUES(?,?,?,?) ON CONFLICT(name_key) DO NOTHING`, id, change.Name, change.Description, nameKey)
	} else {
		written, err = tx.Exec(`UPDATE environments SET name=?,description=?,name_key=? WHERE id=?
 AND NOT EXISTS(SELECT 1 FROM environments WHERE name_key=? AND id<>?)`, change.Name, change.Description, nameKey, id, nameKey, id)
	}
	if err != nil {
		return EnvironmentResult{}, errDatabase
	}
	if n, err := written.RowsAffected(); err != nil {
		return EnvironmentResult{}, errDatabase
	} else if n == 0 {
		return s.finishEnvironment(tx, w, w.current.EnvironmentID, "refused", EnvironmentNameTaken)
	}
	var fields []string
	if w.current.Name != change.Name {
		fields = append(fields, "name")
	}
	if w.current.Description != change.Description {
		fields = append(fields, "description")
	}
	w.changedFields = strings.Join(fields, ",")
	return s.finishEnvironment(tx, w, id, "committed", "")
}

func (s *State) replayEnvironment(tx *sql.Tx, w environmentWrite) (EnvironmentResult, error) {
	var result EnvironmentResult
	var matches bool
	var outcome, reason string
	err := tx.QueryRow(`SELECT request_id,environment_id,deadline,outcome,reason,generation=? AND intent_hash=?
 FROM environment_requests WHERE actor_id=? AND scope=? AND key_hash=?`, s.id.Generation, w.intentHash, w.actor.UserID, w.current.EnvironmentID, w.keyHash).
		Scan(&result.RequestID, &result.EnvironmentID, &result.DeduplicateUntil, &outcome, &reason, &matches)
	if errors.Is(err, sql.ErrNoRows) {
		if w.current.EnvironmentID == "" {
			_, err := s.checkGlobalKey(tx, w.actor.UserID, w.keyHash, environmentCreation)
			if err == KeyConflict {
				return EnvironmentResult{}, s.refuseEnvironment(tx, w, KeyConflict)
			}
			return EnvironmentResult{}, err
		}
		return EnvironmentResult{}, nil
	}
	if err != nil {
		return EnvironmentResult{}, errDatabase
	}
	if !matches {
		return EnvironmentResult{}, s.refuseEnvironment(tx, w, KeyConflict)
	}
	if err = s.recordEnvironment(tx, w, audit{action: "replay_environment_request", subject: result.EnvironmentID, reason: reason, outcome: outcome, related: result.RequestID}); err != nil {
		return EnvironmentResult{}, err
	}
	result.Changed = outcome == "committed"
	result.Replayed = true
	if outcome == "refused" {
		return result, EnvironmentFailure(reason)
	}
	return result, nil
}

func (s *State) finishEnvironment(tx *sql.Tx, w environmentWrite, id, outcome string, failure EnvironmentFailure) (EnvironmentResult, error) {
	result := EnvironmentResult{RequestID: w.req.ID, EnvironmentID: id, DeduplicateUntil: s.now().UTC().Add(24 * time.Hour), Changed: outcome == "committed"}
	event := audit{action: w.action, subject: id, reason: "administrator", outcome: outcome, related: w.actor.loginID}
	if failure != "" {
		event.reason = string(failure)
	}
	_, err := tx.Exec(`INSERT INTO environment_requests VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`, w.req.ID, s.id.Generation, w.actor.UserID, w.actor.Username, w.actor.loginID, w.current.EnvironmentID, w.keyHash, w.intentHash, result.DeduplicateUntil.Format(time.RFC3339Nano), id, outcome, event.reason)
	if err != nil {
		return EnvironmentResult{}, errDatabase
	}
	if err = s.recordEnvironment(tx, w, event); err != nil {
		return EnvironmentResult{}, err
	}
	if failure != "" {
		return result, failure
	}
	return result, nil
}

func (s *State) refuseEnvironment(tx *sql.Tx, w environmentWrite, denial error) error {
	reason := denial.Error()
	if denial == ErrInvalidRequest {
		reason = "invalid_request"
	}
	if err := s.recordEnvironment(tx, w, audit{action: w.action, subject: w.current.EnvironmentID, reason: reason, outcome: "refused", related: w.actor.loginID}); err != nil {
		return err
	}
	return denial
}

// Creation is a global action with a linked local effect. Updates and
// visible denials belong exclusively to the authorized environment.
func (s *State) recordEnvironment(tx *sql.Tx, w environmentWrite, event audit) error {
	global := w.current.EnvironmentID == ""
	if !global || event.action == "create_environment" && event.outcome == "committed" {
		id, related := w.req.ID, event.related
		if global {
			id, related = rand.Text(), w.req.ID
		}
		_, err := tx.Exec("INSERT INTO environment_audit VALUES(?,?,?,?,?,?,?,?,?,?,?,?)", id, s.now().UTC().Format(time.RFC3339Nano), s.id.Generation, event.subject, w.req.Source, event.action, event.subject, w.actor.UserID, related, event.reason, event.outcome, w.changedFields)
		if err != nil {
			return errAudit
		}
	}
	if global {
		return s.record(tx, w.req, event)
	}
	if tx.Commit() != nil {
		return errAudit
	}
	return nil
}
