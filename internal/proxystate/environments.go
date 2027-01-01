package proxystate

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"golang.org/x/text/cases"
)

// Upgrade the original ID/name directory in place. A collision must never
// merge environments or transfer membership to a different ID.
func (s *State) prepareEnvironments() error {
	tx, err := s.db.Begin()
	if err != nil {
		return errDatabase
	}
	defer tx.Rollback()
	var ready bool
	if tx.QueryRow("SELECT EXISTS(SELECT 1 FROM pragma_table_info('environments') WHERE name='name_key')").Scan(&ready) != nil {
		return errDatabase
	}
	if !ready {
		if _, err := tx.Exec(`ALTER TABLE environments ADD COLUMN description TEXT NOT NULL DEFAULT '';
 ALTER TABLE environments ADD COLUMN name_key TEXT`); err != nil {
			return errDatabase
		}
	}
	if tx.QueryRow("SELECT EXISTS(SELECT 1 FROM pragma_table_info('environment_audit') WHERE name='outcome')").Scan(&ready) != nil {
		return errDatabase
	}
	if !ready {
		if _, err := tx.Exec(`ALTER TABLE environment_audit ADD COLUMN reason TEXT NOT NULL DEFAULT 'global_action';
 ALTER TABLE environment_audit ADD COLUMN outcome TEXT NOT NULL DEFAULT 'committed'`); err != nil {
			return errDatabase
		}
	}
	for _, column := range []struct{ table, name, definition string }{
		{"environment_audit", "changed_fields", "TEXT NOT NULL DEFAULT ''"},
		{"environment_audit", "actor_name", "TEXT NOT NULL DEFAULT ''"},
		{"environment_audit", "subject_name", "TEXT NOT NULL DEFAULT ''"},
		{"environment_audit", "before_role", "TEXT NOT NULL DEFAULT ''"},
		{"environment_audit", "after_role", "TEXT NOT NULL DEFAULT ''"},
		{"environment_requests", "target_id", "TEXT NOT NULL DEFAULT ''"},
		{"environment_requests", "target_name", "TEXT NOT NULL DEFAULT ''"},
		{"environment_requests", "role", "TEXT NOT NULL DEFAULT ''"},
		{"environment_requests", "notice", "TEXT NOT NULL DEFAULT ''"},
	} {
		if tx.QueryRow("SELECT EXISTS(SELECT 1 FROM pragma_table_info('"+column.table+"') WHERE name=?)", column.name).Scan(&ready) != nil {
			return errDatabase
		}
		if !ready {
			if _, err := tx.Exec("ALTER TABLE " + column.table + " ADD COLUMN " + column.name + " " + column.definition); err != nil {
				return errDatabase
			}
		}
	}
	rows, err := tx.Query("SELECT id,name FROM environments WHERE name_key IS NULL")
	if err != nil {
		return errDatabase
	}
	defer rows.Close()
	for rows.Next() {
		var id, name string
		if rows.Scan(&id, &name) != nil {
			return errDatabase
		}
		if _, err := tx.Exec("UPDATE environments SET name_key=? WHERE id=?", environmentNameKey(name), id); err != nil {
			return errDatabase
		}
	}
	if rows.Err() != nil {
		return errDatabase
	}
	if _, err := tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS environment_names ON environments(name_key)"); err != nil || tx.Commit() != nil {
		return errDatabase
	}
	return nil
}

func environmentNameKey(name string) string {
	return cases.Fold().String(strings.TrimSpace(name))
}

type Environment struct {
	EnvironmentID string `json:"environmentId"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Role          string `json:"role"`
	Bound         bool   `json:"bound"`
}

const visibleEnvironments = `SELECT e.id,e.name,e.description,CASE WHEN ?1 THEN 'administrator' ELSE r.role END
 FROM environments e LEFT JOIN environment_roles r ON r.environment_id=e.id AND r.user_id=?2
 WHERE (?1 OR r.role IN ('viewer','editor','administrator'))`

func (s *State) Environments(req Request) ([]Environment, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, errDatabase
	}
	defer tx.Rollback()
	actor, err := s.authorize(tx, req, "list_environments")
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query(visibleEnvironments+" ORDER BY e.name", actor.Administrator, actor.UserID)
	if err != nil {
		return nil, errDatabase
	}
	defer rows.Close()
	result := []Environment{}
	for rows.Next() {
		var e Environment
		if rows.Scan(&e.EnvironmentID, &e.Name, &e.Description, &e.Role) != nil {
			return nil, errDatabase
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

func (s *State) Environment(req Request, id string) (Environment, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return Environment{}, errDatabase
	}
	defer tx.Rollback()
	actor, err := s.authorize(tx, req, "get_environment")
	if err != nil {
		return Environment{}, err
	}
	return s.visibleEnvironment(tx, req, actor, id, "get_environment")
}

const EnvironmentMissing EnvironmentFailure = "environment_not_found"

const (
	RoleViewer        = "viewer"
	RoleEditor        = "editor"
	RoleAdministrator = "administrator"
)

func roleAtLeast(have, required string) bool {
	rank := map[string]int{RoleViewer: 1, RoleEditor: 2, RoleAdministrator: 3}
	return rank[have] >= rank[required] && rank[have] > 0
}

// authorizeEnvironment rechecks the session, visibility and effective role
// for every request. Refusals on visible environments stay in that
// environment's audit; invisible targets remain global-only.
func (s *State) authorizeEnvironment(tx *sql.Tx, req Request, action, id, required string) (Session, Environment, error) {
	actor, err := s.authorize(tx, req, action)
	if err != nil {
		return Session{}, Environment{}, err
	}
	environment, err := s.visibleEnvironment(tx, req, actor, id, action)
	if err != nil {
		return Session{}, Environment{}, err
	}
	if !roleAtLeast(environment.Role, required) {
		if err = s.refuseEnvironmentAccess(tx, req, action, actor, id, "environment_forbidden"); err != nil {
			return Session{}, Environment{}, err
		}
		return Session{}, Environment{}, EnvironmentForbidden
	}
	return actor, environment, nil
}

func (s *State) refuseEnvironmentAccess(tx *sql.Tx, req Request, action string, actor Session, environmentID, reason string) error {
	_, err := tx.Exec(`INSERT INTO environment_audit(id,recorded_at,generation,environment_id,source,action,subject,actor_id,actor_name,related,reason,outcome) VALUES(?,?,?,?,?,?,?,?,?,?,?,'refused')`,
		req.ID, s.now().UTC().Format(time.RFC3339Nano), s.id.Generation, environmentID, req.Source, action, environmentID, actor.UserID, actor.Username, actor.loginID, reason)
	if err != nil {
		return errAudit
	}
	if tx.Commit() != nil {
		return errAudit
	}
	return nil
}

func (s *State) visibleEnvironment(tx *sql.Tx, req Request, actor Session, id, action string) (Environment, error) {
	var e Environment
	err := tx.QueryRow(visibleEnvironments+" AND e.id=?3", actor.Administrator, actor.UserID, id).Scan(&e.EnvironmentID, &e.Name, &e.Description, &e.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return Environment{}, s.deny(tx, req, action, actor, string(EnvironmentMissing), EnvironmentMissing)
	}
	if err != nil {
		return Environment{}, errDatabase
	}
	return e, nil
}
