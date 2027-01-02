package proxystate

import (
	"database/sql"
	"errors"
	"time"
)

type Member struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

type MemberFailure string

func (e MemberFailure) Error() string { return string(e) }

const (
	InvalidRole       MemberFailure = "invalid_role"
	MemberUserMissing MemberFailure = "user_not_found"
)

const LastEnvironmentAdministrator = "last_environment_administrator"

type MemberResult struct {
	RequestID        string    `json:"requestId"`
	EnvironmentID    string    `json:"environmentId"`
	UserID           string    `json:"userId"`
	Username         string    `json:"username"`
	Role             *string   `json:"role"`
	Changed          bool      `json:"changed"`
	Replayed         bool      `json:"replayed"`
	DeduplicateUntil time.Time `json:"deduplicateUntil"`
	Notice           string    `json:"notice,omitempty"`
}

type memberWrite struct {
	req                 Request
	environmentID       string
	actor               Session
	action              string
	username            string
	role                string
	keyHash, intentHash []byte
}

type memberChange struct {
	userID, username, role, before, after, notice string
	outcome                                       string
	failure                                       error
}

// Members lists only explicit memberships of this environment. Inherited
// control plane administration is not an explicit role and is not listed.
func (s *State) Members(req Request, environmentID string) ([]Member, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, errDatabase
	}
	defer tx.Rollback()
	if _, _, err = s.authorizeEnvironment(tx, req, "list_environment_members", environmentID, RoleAdministrator); err != nil {
		return nil, err
	}
	rows, err := tx.Query(`SELECT r.user_id,u.username,r.role FROM environment_roles r
 JOIN users u ON u.id=r.user_id WHERE r.environment_id=? ORDER BY u.username`, environmentID)
	if err != nil {
		return nil, errDatabase
	}
	defer rows.Close()
	members := []Member{}
	for rows.Next() {
		var m Member
		if rows.Scan(&m.UserID, &m.Username, &m.Role) != nil {
			return nil, errDatabase
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

func (s *State) SetMemberRole(req Request, environmentID, key, username, role string) (MemberResult, error) {
	return s.changeMember(req, environmentID, key, "set_environment_role", username, role)
}

func (s *State) RemoveMember(req Request, environmentID, key, username string) (MemberResult, error) {
	return s.changeMember(req, environmentID, key, "revoke_environment_role", username, "")
}

func (s *State) changeMember(req Request, environmentID, key, action, username, role string) (MemberResult, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return MemberResult{}, errDatabase
	}
	defer tx.Rollback()
	actor, _, err := s.authorizeEnvironment(tx, req, action, environmentID, RoleAdministrator)
	if err != nil {
		return MemberResult{}, err
	}
	w := memberWrite{req: req, environmentID: environmentID, actor: actor, action: action, username: username, role: role}
	if !validRequestKey(key) {
		if err = s.finishMemberDenial(tx, w, "invalid_request"); err != nil {
			return MemberResult{}, err
		}
		return MemberResult{}, ErrInvalidRequest
	}
	w.keyHash = digest(key)
	if action == "set_environment_role" {
		w.intentHash = digest("member\x00set\x00" + username + "\x00" + role)
	} else {
		w.intentHash = digest("member\x00revoke\x00" + username)
	}
	if result, err := s.replayMember(tx, w); err != nil || result.Replayed {
		return result, err
	}
	if action == "set_environment_role" && role != RoleViewer && role != RoleEditor && role != RoleAdministrator {
		return s.finishMember(tx, w, memberChange{outcome: "refused", failure: InvalidRole})
	}
	if username == "" {
		if err = s.finishMemberDenial(tx, w, "invalid_request"); err != nil {
			return MemberResult{}, err
		}
		return MemberResult{}, ErrInvalidRequest
	}
	var userID string
	err = tx.QueryRow("SELECT id FROM users WHERE username=?", username).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return s.finishMember(tx, w, memberChange{outcome: "refused", failure: MemberUserMissing})
	}
	if err != nil {
		return MemberResult{}, errDatabase
	}
	var current string
	err = tx.QueryRow("SELECT role FROM environment_roles WHERE environment_id=? AND user_id=?", environmentID, userID).Scan(&current)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return MemberResult{}, errDatabase
	}
	if action == "set_environment_role" {
		if current == role {
			return s.finishMember(tx, w, memberChange{userID: userID, username: username, role: role, before: current, after: role, outcome: "unchanged"})
		}
		if _, err = tx.Exec(`INSERT INTO environment_roles(environment_id,user_id,role) VALUES(?,?,?)
 ON CONFLICT(environment_id,user_id) DO UPDATE SET role=excluded.role`, environmentID, userID, role); err != nil {
			return MemberResult{}, errDatabase
		}
		notice := ""
		if current == RoleAdministrator {
			notice, err = s.removedLastAdministrator(tx, environmentID)
			if err != nil {
				return MemberResult{}, err
			}
		}
		return s.finishMember(tx, w, memberChange{userID: userID, username: username, role: role, before: current, after: role, notice: notice, outcome: "committed"})
	}
	if current == "" {
		return s.finishMember(tx, w, memberChange{userID: userID, username: username, outcome: "unchanged"})
	}
	if _, err = tx.Exec("DELETE FROM environment_roles WHERE environment_id=? AND user_id=?", environmentID, userID); err != nil {
		return MemberResult{}, errDatabase
	}
	notice := ""
	if current == RoleAdministrator {
		notice, err = s.removedLastAdministrator(tx, environmentID)
		if err != nil {
			return MemberResult{}, err
		}
	}
	return s.finishMember(tx, w, memberChange{userID: userID, username: username, before: current, notice: notice, outcome: "committed"})
}

func (s *State) removedLastAdministrator(tx *sql.Tx, environmentID string) (string, error) {
	var remains bool
	if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM environment_roles WHERE environment_id=? AND role=?)", environmentID, RoleAdministrator).Scan(&remains); err != nil {
		return "", errDatabase
	}
	if remains {
		return "", nil
	}
	return LastEnvironmentAdministrator, nil
}

func rolePointer(role string) *string {
	if role == "" {
		return nil
	}
	return &role
}

func (s *State) finishMemberDenial(tx *sql.Tx, w memberWrite, reason string) error {
	_, err := tx.Exec(`INSERT INTO environment_audit(id,recorded_at,generation,environment_id,source,action,subject,actor_id,actor_name,related,reason,outcome) VALUES(?,?,?,?,?,?,?,?,?,?,?,'refused')`,
		w.req.ID, s.now().UTC().Format(time.RFC3339Nano), s.id.Generation, w.environmentID, w.req.Source, w.action, w.environmentID, w.actor.UserID, w.actor.Username, w.actor.loginID, reason)
	if err != nil {
		return errAudit
	}
	return s.commitMemberTx(tx)
}

func (s *State) finishMember(tx *sql.Tx, w memberWrite, change memberChange) (MemberResult, error) {
	reason := "administrator"
	if change.outcome == "refused" {
		reason = change.failure.Error()
	}
	result := MemberResult{
		RequestID:        w.req.ID,
		EnvironmentID:    w.environmentID,
		UserID:           change.userID,
		Username:         change.username,
		Role:             rolePointer(change.role),
		Changed:          change.outcome == "committed",
		DeduplicateUntil: s.now().UTC().Add(24 * time.Hour),
		Notice:           change.notice,
	}
	if change.outcome == "refused" {
		result.Role = nil
	}
	_, err := tx.Exec(`INSERT INTO environment_requests(request_id,generation,actor_id,actor_name,login_id,scope,key_hash,intent_hash,deadline,environment_id,outcome,reason,target_id,target_name,role,notice)
 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		w.req.ID, s.id.Generation, w.actor.UserID, w.actor.Username, w.actor.loginID, w.environmentID, w.keyHash, w.intentHash, result.DeduplicateUntil.Format(time.RFC3339Nano), w.environmentID, change.outcome, reason, change.userID, change.username, change.role, change.notice)
	if err != nil {
		return MemberResult{}, errDatabase
	}
	changedFields := ""
	if change.outcome == "committed" {
		changedFields = "role"
	}
	_, err = tx.Exec(`INSERT INTO environment_audit(id,recorded_at,generation,environment_id,source,action,subject,subject_name,actor_id,actor_name,related,reason,outcome,changed_fields,before_role,after_role)
 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		w.req.ID, s.now().UTC().Format(time.RFC3339Nano), s.id.Generation, w.environmentID, w.req.Source, w.action, change.userID, change.username, w.actor.UserID, w.actor.Username, w.actor.loginID, reason, change.outcome, changedFields, change.before, change.after)
	if err != nil {
		return MemberResult{}, errAudit
	}
	if err = s.commitMemberTx(tx); err != nil {
		return MemberResult{}, err
	}
	if change.outcome == "committed" {
		global := newEvent(EventEnvironment, "", "")
		if s.visibleTo(change.userID, w.environmentID) {
			global.EnvironmentID = w.environmentID
		}
		s.announce(
			announcement{event: global, users: []string{change.userID}},
			announcement{event: newEvent(EventMembers, w.environmentID, change.userID), environmentID: w.environmentID, audience: s.environmentAdministrators(w.environmentID)},
		)
	}
	if change.failure != nil {
		return result, change.failure
	}
	return result, nil
}

func (s *State) commitMemberTx(tx *sql.Tx) error {
	if tx.Commit() != nil {
		return errAudit
	}
	return nil
}

func (s *State) replayMember(tx *sql.Tx, w memberWrite) (MemberResult, error) {
	var result MemberResult
	var outcome, reason, role, notice string
	var matches bool
	err := tx.QueryRow(`SELECT request_id,environment_id,deadline,outcome,reason,target_id,target_name,role,notice,generation=? AND intent_hash=?
 FROM environment_requests WHERE actor_id=? AND scope=? AND key_hash=?`,
		s.id.Generation, w.intentHash, w.actor.UserID, w.environmentID, w.keyHash).
		Scan(&result.RequestID, &result.EnvironmentID, &result.DeduplicateUntil, &outcome, &reason, &result.UserID, &result.Username, &role, &notice, &matches)
	if errors.Is(err, sql.ErrNoRows) {
		return MemberResult{}, nil
	}
	if err != nil {
		return MemberResult{}, errDatabase
	}
	if !matches {
		if err = s.finishMemberDenial(tx, w, "idempotency_conflict"); err != nil {
			return MemberResult{}, err
		}
		return MemberResult{}, KeyConflict
	}
	result.Role = rolePointer(role)
	result.Notice = notice
	result.Changed = outcome == "committed"
	result.Replayed = true
	_, err = tx.Exec(`INSERT INTO environment_audit(id,recorded_at,generation,environment_id,source,action,subject,subject_name,actor_id,actor_name,related,reason,outcome)
 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		w.req.ID, s.now().UTC().Format(time.RFC3339Nano), s.id.Generation, w.environmentID, w.req.Source, "replay_member_request", result.UserID, result.Username, w.actor.UserID, w.actor.Username, result.RequestID, reason, outcome)
	if err != nil {
		return MemberResult{}, errAudit
	}
	if err = s.commitMemberTx(tx); err != nil {
		return MemberResult{}, err
	}
	if outcome == "refused" {
		return result, MemberFailure(reason)
	}
	return result, nil
}
