package proxystate

import (
	"database/sql"
	"errors"
)

var ErrAdministrator = errors.New("administrator required")

type Account struct {
	UserID                 string `json:"userId"`
	Username               string `json:"username"`
	Administrator          bool   `json:"administrator"`
	Enabled                bool   `json:"enabled"`
	PasswordChangeRequired bool   `json:"passwordChangeRequired"`
}

func (s *State) administrator(tx *sql.Tx, req Request, action string) (Session, error) {
	actor, err := s.authorize(tx, req, action)
	if err != nil {
		return Session{}, err
	}
	if !actor.Administrator {
		return Session{}, s.deny(tx, req, action, actor, "administrator_required", ErrAdministrator)
	}
	return actor, nil
}

const accountFields = "id,username,administrator,enabled,password_change_required"

func (u *Account) scan(row interface{ Scan(...any) error }) error {
	return row.Scan(&u.UserID, &u.Username, &u.Administrator, &u.Enabled, &u.PasswordChangeRequired)
}

func (s *State) Users(req Request) ([]Account, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, errDatabase
	}
	defer tx.Rollback()
	if _, err = s.administrator(tx, req, "list_users"); err != nil {
		return nil, err
	}
	rows, err := tx.Query("SELECT " + accountFields + " FROM users ORDER BY username")
	if err != nil {
		return nil, errDatabase
	}
	defer rows.Close()
	users := []Account{}
	for rows.Next() {
		var u Account
		if u.scan(rows) != nil {
			return nil, errDatabase
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// Keep the availability check, emergency behavior and local audit effect
// together. Only actions that reduce access can use an emergency marker.
type userPolicy struct {
	protectLastAdministrator bool
	emergencyRestriction     bool
	environmentEffect        string
}

var userPolicies = map[string]userPolicy{
	"disable_user":         {protectLastAdministrator: true, emergencyRestriction: true, environmentEffect: "access_disabled"},
	"enable_user":          {environmentEffect: "access_enabled"},
	"delete_user":          {protectLastAdministrator: true, environmentEffect: "authorization_revoked"},
	"grant_administrator":  {environmentEffect: "administrator_granted"},
	"revoke_administrator": {protectLastAdministrator: true, emergencyRestriction: true, environmentEffect: "administrator_revoked"},
	"reset_password":       {protectLastAdministrator: true, environmentEffect: "sessions_revoked"},
	"force_logout":         {emergencyRestriction: true, environmentEffect: "sessions_revoked"},
}

func (s *State) updateUser(tx *sql.Tx, req Request, actor Session, change UserChange) (UserResult, error) {
	var u Account
	err := u.scan(tx.QueryRow("SELECT "+accountFields+" FROM users WHERE id=?", change.Target))
	if errors.Is(err, sql.ErrNoRows) {
		return s.finishUser(tx, req, actor, change, Account{}, "refused", UserMissing)
	}
	if err != nil {
		return UserResult{}, errDatabase
	}
	if change.Action == "force_logout" && actor.UserID == u.UserID {
		return s.finishUser(tx, req, actor, change, u, "refused", SelfLogoutRequired)
	}
	if _, pending := s.restrictions.Load(u.UserID); pending {
		return UserResult{}, s.deny(tx, req, change.Action, actor, "restriction_pending", ErrRestrictionPending)
	}
	if change.Action == "grant_administrator" && u.Administrator || change.Action == "revoke_administrator" && !u.Administrator ||
		change.Action == "disable_user" && !u.Enabled || change.Action == "enable_user" && u.Enabled {
		return s.finishUser(tx, req, actor, change, u, "unchanged", "")
	}
	// Authorization, the last-admin check and the write share the single
	// SQLite writer transaction. An unclaimed password cannot run the console.
	policy := userPolicies[change.Action]
	if policy.protectLastAdministrator && u.Enabled && u.Administrator && !u.PasswordChangeRequired {
		other, err := s.otherAdministrator(tx, u.UserID)
		if err != nil {
			return UserResult{}, err
		}
		if !other {
			return s.finishUser(tx, req, actor, change, u, "refused", LastAdministrator)
		}
	}
	if policy.emergencyRestriction && s.started {
		return s.restrict(tx, req, actor, change, u)
	}
	return s.applyUser(tx, req, actor, change, u)
}

func (s *State) otherAdministrator(tx *sql.Tx, id string) (bool, error) {
	rows, err := tx.Query("SELECT id FROM users WHERE id<>? AND enabled=1 AND administrator=1 AND password_change_required=0", id)
	if err != nil {
		return false, errDatabase
	}
	defer rows.Close()
	for rows.Next() {
		var user Session
		if rows.Scan(&user.UserID) != nil {
			return false, errDatabase
		}
		if !s.blocked(user) {
			return true, nil
		}
	}
	return false, rows.Err()
}

func (s *State) applyUser(tx *sql.Tx, req Request, actor Session, change UserChange, u Account) (UserResult, error) {
	var err error
	if err := s.userEffects(tx, req, actor, u, change.Action); err != nil {
		return UserResult{}, err
	}
	if change.Action != "enable_user" {
		if err = s.revoke(tx, req, u.UserID, change.Action, "", true); err != nil {
			return UserResult{}, err
		}
	}
	switch change.Action {
	case "reset_password":
		_, err = tx.Exec("UPDATE users SET password_hash=?,credential_version=?,password_change_required=1 WHERE id=?", change.passwordHash, req.ID, u.UserID)
	case "delete_user":
		_, err = tx.Exec("DELETE FROM users WHERE id=?", u.UserID)
	case "disable_user", "enable_user":
		_, err = tx.Exec("UPDATE users SET enabled=? WHERE id=?", change.Action == "enable_user", u.UserID)
	case "grant_administrator", "revoke_administrator":
		_, err = tx.Exec("UPDATE users SET administrator=? WHERE id=?", change.Action == "grant_administrator", u.UserID)
	case "force_logout":
	default:
		return UserResult{}, ErrInvalidRequest
	}
	if err != nil {
		return UserResult{}, errDatabase
	}
	result, err := s.finishUser(tx, req, actor, change, u, "committed", "")
	if err == nil && result.Changed {
		var items []announcement
		for _, environmentID := range s.environmentEffects(req.ID) {
			items = append(items, announcement{event: newEvent(EventMembers, environmentID, u.UserID), environmentID: environmentID, audience: s.environmentAdministrators(environmentID)})
		}
		s.announce(items...)
	}
	return result, err
}
