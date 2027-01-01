package proxystate

import (
	"database/sql"
	"time"
)

// Only live environments and explicit memberships participate. These are the
// shared IDs for environment management. Audit history outlives both objects.
const userEnvironmentSchema = `
CREATE TABLE IF NOT EXISTS environments (
 id TEXT PRIMARY KEY, name TEXT NOT NULL, description TEXT NOT NULL DEFAULT '', name_key TEXT
) STRICT;
CREATE TABLE IF NOT EXISTS environment_roles (
 environment_id TEXT NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 role TEXT NOT NULL, PRIMARY KEY(environment_id,user_id)
) STRICT;
CREATE TABLE IF NOT EXISTS environment_audit (
 id TEXT PRIMARY KEY, recorded_at TEXT NOT NULL, generation TEXT NOT NULL,
 environment_id TEXT NOT NULL, source TEXT NOT NULL, action TEXT NOT NULL,
 subject TEXT NOT NULL, actor_id TEXT NOT NULL, related TEXT NOT NULL,
 reason TEXT NOT NULL DEFAULT 'global_action', outcome TEXT NOT NULL DEFAULT 'committed',
 changed_fields TEXT NOT NULL DEFAULT '',
 actor_name TEXT NOT NULL DEFAULT '', subject_name TEXT NOT NULL DEFAULT '',
 before_role TEXT NOT NULL DEFAULT '', after_role TEXT NOT NULL DEFAULT ''
) STRICT;`

func (s *State) userEffects(tx *sql.Tx, req Request, actor Session, user Account, action string) error {
	// Record the local effect before deleting memberships. No session, global
	// role history or other environment's name is copied to an environment.
	effect := userPolicies[action].environmentEffect
	all := user.Administrator || action == "grant_administrator"
	_, err := tx.Exec(`INSERT INTO environment_audit(id,recorded_at,generation,environment_id,source,action,subject,subject_name,actor_id,actor_name,related)
 SELECT lower(hex(randomblob(16))),?,?,e.id,?,?,?,?,?,?,? FROM environments e
 WHERE ? OR EXISTS(SELECT 1 FROM environment_roles r WHERE r.environment_id=e.id AND r.user_id=?)`,
		s.now().UTC().Format(time.RFC3339Nano), s.id.Generation, req.Source, effect, user.UserID, user.Username, actor.UserID, actor.Username, req.ID, all, user.UserID)
	if err != nil {
		return errAudit
	}
	return nil
}
