package proxystate

import (
	"database/sql"
	"time"
)

// Only live environments and explicit memberships participate. These are the
// shared IDs for environment management. Audit history outlives both objects.
const userEnvironmentSchema = `
CREATE TABLE IF NOT EXISTS environments (
 id TEXT PRIMARY KEY, name TEXT NOT NULL
) STRICT;
CREATE TABLE IF NOT EXISTS environment_roles (
 environment_id TEXT NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 role TEXT NOT NULL, PRIMARY KEY(environment_id,user_id)
) STRICT;
CREATE TABLE IF NOT EXISTS environment_audit (
 id TEXT PRIMARY KEY, recorded_at TEXT NOT NULL, generation TEXT NOT NULL,
 environment_id TEXT NOT NULL, source TEXT NOT NULL, action TEXT NOT NULL,
 subject TEXT NOT NULL, actor_id TEXT NOT NULL, related TEXT NOT NULL
) STRICT;`

func (s *State) userEffects(tx *sql.Tx, req Request, actor Session, user Account, action string) error {
	// Record the local effect before deleting memberships. No session, global
	// role history or other environment's name is copied to an environment.
	var effect string
	switch action {
	case "delete_user":
		effect = "authorization_revoked"
	case "grant_administrator":
		effect = "administrator_granted"
	case "revoke_administrator":
		effect = "administrator_revoked"
	case "enable_user":
		effect = "access_enabled"
	case "disable_user":
		effect = "access_disabled"
	case "reset_password", "force_logout":
		effect = "sessions_revoked"
	}
	all := user.Administrator || action == "grant_administrator"
	_, err := tx.Exec(`INSERT INTO environment_audit
 SELECT lower(hex(randomblob(16))),?,?,e.id,?,?,?,?,? FROM environments e
 WHERE ? OR EXISTS(SELECT 1 FROM environment_roles r WHERE r.environment_id=e.id AND r.user_id=?)`,
		s.now().UTC().Format(time.RFC3339Nano), s.id.Generation, req.Source, effect, user.UserID, actor.UserID, req.ID, all, user.UserID)
	if err != nil {
		return errAudit
	}
	return nil
}
