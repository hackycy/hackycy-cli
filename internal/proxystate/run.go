package proxystate

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"time"
)

var errRun = errors.New("proxy restricted recovery: inconsistent run marker")

type runMarker struct {
	Server     string `json:"server"`
	Generation string `json:"generation"`
	Run        string `json:"run"`
	Status     string `json:"status"`
}

func (s *State) marker(id, status string) runMarker {
	return runMarker{s.id.Server, s.id.Generation, id, status}
}

func (m runMarker) record() string {
	data, _ := json.Marshal(m)
	return string(data)
}

// The transaction authorizes exactly one replacement of the independent file.
// Until acknowledged, either endpoint is a verifiable interruption point.
func (s *State) checkRun() error {
	data, err := readPrivate(s.path("run.json"))
	if err != nil {
		return errRun
	}
	var current string
	var previous sql.NullString
	err = s.db.QueryRow("SELECT run,previous_run FROM server").Scan(&current, &previous)
	if err != nil || json.Unmarshal([]byte(current), &s.run) != nil || current != s.run.record() ||
		s.run.Server != s.id.Server || s.run.Generation != s.id.Generation {
		return errRun
	}
	switch s.run.Status {
	case "ready":
		if s.run.Run != "" {
			return errRun
		}
	case "running", "stopped":
		if s.run.Run == "" {
			return errRun
		}
	default:
		return errRun
	}
	if !previous.Valid {
		if string(data) != current {
			return errRun
		}
		return nil
	}
	if string(data) != current && string(data) != previous.String {
		return errRun
	}
	return s.publishRun()
}

func (s *State) publishRun() error {
	if writeMarker(s.path("run.json"), s.run) != nil {
		return errRun
	}
	checkpoint("run-published")
	if _, err := s.db.Exec("UPDATE server SET previous_run=NULL"); err != nil {
		return errDatabase
	}
	return nil
}

func (s *State) changeRun(next runMarker, action, reason string) error {
	err := s.commit(audit{action: action, subject: next.Run, reason: reason, outcome: "committed"}, func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE server SET previous_run=run, run=?", next.record())
		return err
	})
	if err != nil {
		return err
	}
	checkpoint("run-committed")
	s.run = next
	return s.publishRun()
}

type presentationFailure struct{ error }

func (p *presentationFailure) Unwrap() error { return p.error }

func (s *State) Start(interactive bool, deliver func(string) error) error {
	err := s.start(interactive, deliver)
	if err == nil {
		return nil
	}
	if failure, ok := err.(*presentationFailure); ok {
		return failure.error
	}
	if err == errDelivery || err == errAccount {
		if auditErr := s.commit(audit{action: "start", subject: s.id.Server, reason: "administrator_unverified", outcome: "refused"}, nil); auditErr != nil {
			err = errors.Join(err, auditErr)
		}
	}
	return recovery(filepath.Dir(s.dir), s.now, err)
}

func (s *State) start(interactive bool, deliver func(string) error) error {
	if err := s.initialize(interactive, deliver); err != nil {
		return err
	}
	if _, err := s.db.Exec(sessionSchema + userSchema + userEnvironmentSchema + environmentSchema); err != nil {
		return errDatabase
	}
	if err := s.prepareEnvironments(); err != nil {
		return err
	}
	if err := s.resumeLogouts(); err != nil {
		return err
	}
	if err := s.resumeRestrictions(); err != nil {
		return err
	}
	reason := "startup"
	if s.run.Status == "running" {
		reason = "interrupted_run"
	}
	if err := s.changeRun(s.marker(rand.Text(), "running"), "start", reason); err != nil {
		return err
	}
	s.started = true
	return nil
}

func (s *State) Close() error {
	if s.hub != nil {
		s.hub.close()
	}
	var err error
	if s.started {
		err = s.changeRun(s.marker(s.run.Run, "stopped"), "stop", "shutdown")
	}
	if s.db.Close() != nil {
		err = errors.Join(err, errDatabase)
	}
	return err
}

// Keep a local diagnostic even if the database cannot be trusted or written.
// Only storage errors with fixed descriptions may cross this boundary.
func recovery(root string, now func() time.Time, cause error) error {
	record := struct {
		At     time.Time `json:"at"`
		Reason string    `json:"reason"`
	}{now().UTC(), cause.Error()}
	if writeMarker(filepath.Join(root, "restricted-recovery.json"), record) != nil {
		return errors.Join(cause, errors.New("cannot persist local recovery reason"))
	}
	return cause
}
