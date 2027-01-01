package proxyapi_test

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"
)

type member struct {
	UserID, Username, Role string
}

type memberResponse struct {
	RequestID, EnvironmentID, UserID, Username string
	Role                                       *string
	Changed, Replayed                          bool
	DeduplicateUntil                           time.Time
	Notice                                     string
	Members                                    []member
	Error                                      struct {
		Code    string
		Details struct{ Field string }
	}
}

func (c *console) members(token, envID, method, key, body string, status int) memberResponse {
	c.t.Helper()
	path := "/environments/" + envID + "/members"
	w := httptest.NewRecorder()
	c.handler.ServeHTTP(w, userRequest(token, method, path, key, body))
	var got memberResponse
	if json.Unmarshal(w.Body.Bytes(), &got) != nil || w.Code != status || got.RequestID == "" || w.Header().Get("Cache-Control") != "no-store" {
		c.t.Fatalf("%s %s: got %d (%s), want %d with request ID and no-store", method, path, w.Code, got.Error.Code, status)
	}
	c.doc.validate(c.t, method, "/environments/{envId}/members", []byte(body), w)
	return got
}

func (c *console) newMember(admin, username string) (string, string) {
	c.t.Helper()
	created := c.users(admin, "POST", "/users", "create-"+username, `{"username":"`+username+`"}`, 201)
	limited := c.signIn(username, created.TemporaryPassword, 200)
	c.call("/password", limited.Token, change(created.TemporaryPassword, replacement), 200)
	return created.UserID, c.signIn(username, replacement, 200).Token
}

func TestEnvironmentCreationWithAdministrators(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	leeID, lee := c.newMember(admin, "lee")
	wangID, _ := c.newMember(admin, "wang")
	unknown := c.environments(admin, "POST", "", "unknown", `{"name":"Alpha","administrators":["nobody"]}`, 422)
	if unknown.Error.Code != "user_not_found" || unknown.Error.Details.Field != "administrators" {
		t.Fatal("missing safe unknown administrator location")
	}
	duplicate := c.environments(admin, "POST", "", "duplicate", `{"name":"Alpha","administrators":["lee","lee"]}`, 422)
	if duplicate.Error.Code != "duplicate_administrator" || duplicate.Error.Details.Field != "administrators" {
		t.Fatal("missing duplicate administrator refusal")
	}
	c.environments(admin, "POST", "", "malformed", `{"name":"Alpha","administrators":"lee"}`, 400)
	if list := c.environments(admin, "GET", "", "", "", 200).Environments; len(list) != 0 {
		t.Fatal("invalid initial administrators created an environment")
	}
	const body = `{"name":"Alpha","description":"east","administrators":["lee","wang"]}`
	created := c.environments(admin, "POST", "", "alpha", body, 201)
	if created.EnvironmentID == "" || !created.Changed {
		t.Fatal("missing created environment")
	}
	list := c.environments(admin, "GET", "", "", "", 200).Environments
	if len(list) != 1 || list[0].Role != "administrator" {
		t.Fatal("creator lost inherited environment administration")
	}
	got := c.members(admin, created.EnvironmentID, "GET", "", "", 200)
	if got.EnvironmentID != created.EnvironmentID || len(got.Members) != 2 ||
		got.Members[0] != (member{UserID: leeID, Username: "lee", Role: "administrator"}) ||
		got.Members[1] != (member{UserID: wangID, Username: "wang", Role: "administrator"}) {
		t.Fatalf("unexpected initial members: %#v", got.Members)
	}
	leeEnvs := c.environments(lee, "GET", "", "", "", 200).Environments
	if len(leeEnvs) != 1 || leeEnvs[0].EnvironmentID != created.EnvironmentID || leeEnvs[0].Role != "administrator" {
		t.Fatal("initial administrator cannot manage the environment")
	}
	empty := c.environments(admin, "POST", "", "beta", `{"name":"Beta"}`, 201)
	if members := c.members(admin, empty.EnvironmentID, "GET", "", "", 200).Members; members == nil || len(members) != 0 {
		t.Fatal("creation itself must not add an explicit member")
	}
	c.stop()
	c.start()
	replay := c.environments(admin, "POST", "", "alpha", `{"description":"east","name":"Alpha","administrators":["wang","lee"]}`, 201)
	if !replay.Replayed || replay.RequestID != created.RequestID || replay.EnvironmentID != created.EnvironmentID {
		t.Fatal("lost original creation receipt")
	}
	c.environments(admin, "POST", "", "alpha", `{"name":"Alpha","administrators":["lee"]}`, 409)
	if members := c.members(admin, created.EnvironmentID, "GET", "", "", 200).Members; len(members) != 2 {
		t.Fatal("replay changed initial administrators")
	}
}

func memberRole(t *testing.T, got memberResponse) string {
	t.Helper()
	if got.Role == nil {
		return ""
	}
	return *got.Role
}

func TestMemberRoleMatrixAndIsolation(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	leeID, lee := c.newMember(admin, "lee")
	wangID, _ := c.newMember(admin, "wang")
	a := c.environments(admin, "POST", "", "add-a", `{"name":"Alpha"}`, 201).EnvironmentID
	b := c.environments(admin, "POST", "", "add-b", `{"name":"Beta"}`, 201).EnvironmentID
	invisible := c.environments(admin, "POST", "", "add-c", `{"name":"Gamma"}`, 201).EnvironmentID

	c.members("", a, "GET", "", "", 401)
	c.members("", a, "PUT", "unauth", `{"username":"wang","role":"editor"}`, 401)
	c.members("", a, "PUT", "", `{`, 401)
	c.members("", a, "DELETE", "unauth", `{"username":"wang"}`, 401)

	for _, write := range []struct {
		key, body string
	}{
		{"grant-viewer", `{"username":"lee","role":"administrator"}`},
		{"grant-b", `{"username":"lee","role":"viewer"}`},
	} {
		envID := a
		if write.key == "grant-b" {
			envID = b
		}
		got := c.members(admin, envID, "PUT", write.key, write.body, 200)
		if got.EnvironmentID != envID || !got.Changed || got.Replayed || got.Notice != "" || got.DeduplicateUntil.Before(c.now.Add(24*time.Hour)) {
			t.Fatalf("unexpected grant result: %#v", got)
		}
	}
	list := c.environments(lee, "GET", "", "", "", 200).Environments
	if len(list) != 2 || list[0].EnvironmentID != a || list[0].Role != "administrator" || list[1].EnvironmentID != b || list[1].Role != "viewer" {
		t.Fatalf("wrong visible environments or roles: %#v", list)
	}
	if got := c.environments(lee, "GET", invisible, "", "", 404); got.Error.Code != "environment_not_found" {
		t.Fatal("invisible environment exposed to member")
	}
	if got := c.environments(lee, "GET", a, "", "", 200); got.Environment.Role != "administrator" {
		t.Fatal("wrong effective role for A")
	}
	if got := c.environments(lee, "GET", b, "", "", 200); got.Environment.Role != "viewer" {
		t.Fatal("wrong effective role for B")
	}

	gotA := c.members(lee, a, "GET", "", "", 200)
	if len(gotA.Members) != 1 || gotA.Members[0] != (member{UserID: leeID, Username: "lee", Role: "administrator"}) {
		t.Fatalf("unexpected A members: %#v", gotA.Members)
	}
	if got := c.members(lee, b, "GET", "", "", 403); got.Error.Code != "environment_forbidden" {
		t.Fatalf("viewer listed members: %#v", got)
	}
	for _, method := range []string{"GET", "PUT", "DELETE"} {
		body := ""
		key := ""
		if method == "PUT" {
			key, body = "viewer-write", `{"username":"wang","role":"editor"}`
		} else if method == "DELETE" {
			key, body = "viewer-remove", `{"username":"wang"}`
		}
		if got := c.members(lee, invisible, method, key, body, 404); got.Error.Code != "environment_not_found" || len(got.Members) != 0 {
			t.Fatalf("%s on invisible environment leaked details: %#v", method, got)
		}
	}
	// Authorization precedes request validation on visible environments.
	for _, write := range []struct{ method, key, body string }{
		{"PUT", "", `{`},
		{"PUT", "bad-key", `{"username":"wang","role":"editor"}`},
		{"PUT", "bad-role", `{"username":"wang","role":"superuser"}`},
		{"PUT", "unknown", `{"username":"nobody","role":"editor"}`},
		{"DELETE", "", `{`},
		{"DELETE", "bad-remove", `{"username":"wang"}`},
	} {
		if got := c.members(lee, b, write.method, write.key, write.body, 403); got.Error.Code != "environment_forbidden" {
			t.Fatalf("viewer write %s disclosed validation: %#v", write.method, got)
		}
	}
	// Administrator of A manages A's members but cannot change global identity
	// or its own environment's settings.
	if got := c.members(lee, a, "PUT", "lee-adds-wang", `{"username":"wang","role":"editor"}`, 200); memberRole(t, got) != "editor" || got.UserID != wangID || !got.Changed {
		t.Fatalf("environment administrator could not grant: %#v", got)
	}
	if got := c.members(lee, a, "PUT", "lee-bad-role", `{"username":"wang","role":"superuser"}`, 422); got.Error.Code != "invalid_role" || got.Error.Details.Field != "role" {
		t.Fatalf("missing invalid role refusal: %#v", got)
	}
	if got := c.members(lee, a, "PUT", "lee-unknown", `{"username":"nobody","role":"editor"}`, 422); got.Error.Code != "user_not_found" || got.Error.Details.Field != "username" {
		t.Fatalf("missing unknown user refusal: %#v", got)
	}
	if got := c.members(lee, a, "PUT", "lee-bad-body", `{"username":"wang","role":"editor","administrator":true}`, 400); got.Error.Code != "invalid_request" {
		t.Fatalf("unexpected body validation: %#v", got)
	}
	if got := c.environments(lee, "PUT", a, "rename", `{"name":"Other"}`, 403); got.Error.Code != "environment_forbidden" {
		t.Fatal("environment administrator changed settings")
	}
	if got := c.members(admin, invisible, "GET", "", "", 200); len(got.Members) != 0 {
		t.Fatal("global administrator should see no explicit members in C")
	}
	if got := c.members(admin, a, "GET", "", "", 200); len(got.Members) != 2 || got.Members[0].Username != "lee" || got.Members[1].Username != "wang" {
		t.Fatalf("unexpected A members: %#v", got.Members)
	}
	// Single explicit role per user and environment.
	changed := c.members(admin, a, "PUT", "wang-admin", `{"username":"wang","role":"administrator"}`, 200)
	if memberRole(t, changed) != "administrator" || !changed.Changed {
		t.Fatalf("expected role change: %#v", changed)
	}
	if members := c.members(admin, a, "GET", "", "", 200).Members; len(members) != 2 || members[1].Role != "administrator" {
		t.Fatalf("duplicate explicit role: %#v", members)
	}

	// Visible denials belong to the environment; invisible denials are global.
	db := c.environmentFixture()
	var local, remote, global int
	if err := db.QueryRow(`SELECT
 (SELECT count(*) FROM environment_audit WHERE environment_id=? AND action='list_environment_members' AND actor_id=? AND actor_name='lee' AND reason='environment_forbidden' AND outcome='refused'),
 (SELECT count(*) FROM environment_audit WHERE environment_id=? AND actor_id=?), 
 (SELECT count(*) FROM global_audit WHERE action='list_environment_members' AND subject=? AND reason='environment_not_found' AND outcome='refused')`,
		b, leeID, invisible, leeID, leeID).Scan(&local, &remote, &global); err != nil || local != 1 || remote != 0 || global != 1 {
		t.Fatalf("wrong denial audit placement: %v local=%d invisible=%d global=%d", err, local, remote, global)
	}
}

func TestMemberLifecycleIdempotencyAndNotice(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	adminID := c.call("/me", admin, nil, 200).User.UserID
	leeID, lee := c.newMember(admin, "lee")
	wangID, wang := c.newMember(admin, "wang")
	zhaoID, zhao := c.newMember(admin, "zhao")
	_ = zhao
	a := c.environments(admin, "POST", "", "add-a", `{"name":"Alpha"}`, 201).EnvironmentID

	viewer := c.members(admin, a, "PUT", "lee-viewer", `{"username":"lee","role":"viewer"}`, 200)
	if viewer.UserID != leeID || viewer.Username != "lee" || memberRole(t, viewer) != "viewer" || !viewer.Changed || viewer.Replayed || viewer.Notice != "" {
		t.Fatalf("unexpected viewer grant: %#v", viewer)
	}
	c.call("/me", lee, nil, 200)
	if got := c.environments(lee, "GET", a, "", "", 200).Environment; got.Role != "viewer" {
		t.Fatal("role change did not apply immediately")
	}
	c.members(admin, a, "PUT", "lee-editor", `{"username":"lee","role":"editor"}`, 200)
	if got := c.environments(lee, "GET", a, "", "", 200).Environment; got.Role != "editor" {
		t.Fatal("viewer promotion did not apply immediately")
	}
	c.call("/me", lee, nil, 200)
	c.members(admin, a, "PUT", "lee-admin", `{"username":"lee","role":"administrator"}`, 200)
	if got := c.members(lee, a, "GET", "", "", 200); len(got.Members) != 1 || got.Members[0].Role != "administrator" {
		t.Fatalf("promoted administrator lost management: %#v", got)
	}
	// Another explicit administrator avoids the last-administrator notice.
	c.members(admin, a, "PUT", "wang-admin", `{"username":"wang","role":"administrator"}`, 200)
	demoted := c.members(admin, a, "PUT", "lee-demote", `{"username":"lee","role":"editor"}`, 200)
	if !demoted.Changed || memberRole(t, demoted) != "editor" || demoted.Notice != "" {
		t.Fatalf("unexpected demotion: %#v", demoted)
	}
	if got := c.members(lee, a, "GET", "", "", 403); got.Error.Code != "environment_forbidden" {
		t.Fatalf("demoted member kept management: %#v", got)
	}
	c.call("/me", lee, nil, 200)
	last := c.members(admin, a, "DELETE", "wang-remove", `{"username":"wang"}`, 200)
	if !last.Changed || last.Role != nil || last.UserID != wangID || last.Notice != "last_environment_administrator" {
		t.Fatalf("missing last explicit administrator notice: %#v", last)
	}
	c.call("/me", wang, nil, 200)
	if got := c.environments(wang, "GET", a, "", "", 404); got.Error.Code != "environment_not_found" {
		t.Fatal("removed member retained environment visibility")
	}
	if got := c.environments(admin, "GET", a, "", "", 200); got.Environment.Role != "administrator" {
		t.Fatal("control plane administrator lost management after last explicit removal")
	}
	c.members(admin, a, "PUT", "lee-admin-again", `{"username":"lee","role":"administrator"}`, 200)
	demoteLast := c.members(admin, a, "PUT", "lee-last-demote", `{"username":"lee","role":"viewer"}`, 200)
	if demoteLast.Notice != "last_environment_administrator" || memberRole(t, demoteLast) != "viewer" {
		t.Fatalf("demoting last explicit administrator lacked notice: %#v", demoteLast)
	}
	unchanged := c.members(admin, a, "PUT", "lee-same", `{"username":"lee","role":"viewer"}`, 200)
	if unchanged.Changed || unchanged.Replayed || memberRole(t, unchanged) != "viewer" || unchanged.Notice != "" {
		t.Fatalf("expected no-change result: %#v", unchanged)
	}

	first := c.members(admin, a, "PUT", "zhao-editor", `{"username":"zhao","role":"editor"}`, 200)
	if first.UserID != zhaoID || memberRole(t, first) != "editor" || !first.Changed {
		t.Fatalf("unexpected grant: %#v", first)
	}
	c.members(admin, a, "PUT", "zhao-editor", `{"role":"editor","username":"zhao"}`, 200)
	c.members(admin, a, "PUT", "zhao-editor", `{"username":"zhao","role":"viewer"}`, 409)
	c.members(admin, a, "PUT", "zhao-editor", `{"username":"lee","role":"editor"}`, 409)
	c.members(admin, a, "DELETE", "zhao-editor", `{"username":"zhao"}`, 409)
	revoked := c.members(admin, a, "DELETE", "zhao-remove", `{"username":"zhao"}`, 200)
	if !revoked.Changed || revoked.Role != nil || revoked.UserID != zhaoID {
		t.Fatalf("unexpected removal: %#v", revoked)
	}
	again := c.members(admin, a, "DELETE", "zhao-remove-again", `{"username":"zhao"}`, 200)
	if again.Changed || again.Role != nil {
		t.Fatalf("repeated removal changed state: %#v", again)
	}
	c.stop()
	c.start()
	replaySet := c.members(admin, a, "PUT", "zhao-editor", `{"username":"zhao","role":"editor"}`, 200)
	if !replaySet.Replayed || replaySet.RequestID != first.RequestID || !replaySet.Changed || memberRole(t, replaySet) != "editor" {
		t.Fatalf("lost grant receipt: %#v", replaySet)
	}
	replayRevoke := c.members(admin, a, "DELETE", "zhao-remove", `{"username":"zhao"}`, 200)
	if !replayRevoke.Replayed || replayRevoke.RequestID != revoked.RequestID || !replayRevoke.Changed || replayRevoke.Role != nil {
		t.Fatalf("lost removal receipt: %#v", replayRevoke)
	}
	// The shared environment-scoped request ledger rejects cross-action reuse.
	if got := c.environments(admin, "PUT", a, "zhao-remove", `{"name":"Alpha"}`, 409); got.Error.Code != "idempotency_conflict" {
		t.Fatalf("member key reused for environment update: %#v", got)
	}
	c.environments(admin, "PUT", a, "rename-key", `{"name":"Alpha","description":"east"}`, 200)
	if got := c.members(admin, a, "PUT", "rename-key", `{"username":"zhao","role":"editor"}`, 409); got.Error.Code != "idempotency_conflict" {
		t.Fatalf("environment key reused for member change: %#v", got)
	}
	b := c.environments(admin, "POST", "", "add-b", `{"name":"Beta"}`, 201).EnvironmentID
	if got := c.members(admin, b, "PUT", "zhao-editor", `{"username":"zhao","role":"editor"}`, 200); !got.Changed || got.EnvironmentID != b {
		t.Fatalf("same key in another environment must be independent: %#v", got)
	}

	// Invalid input is neither echoed nor persisted.
	badRole := c.members(admin, a, "PUT", "bad-role", `{"username":"lee","role":"secret-role-value"}`, 422)
	if badRole.Error.Code != "invalid_role" || badRole.Error.Details.Field != "role" {
		t.Fatalf("unexpected invalid role refusal: %#v", badRole)
	}
	badName := c.members(admin, a, "PUT", "bad-name", `{"username":"secret-name-value","role":"viewer"}`, 422)
	if badName.Error.Code != "user_not_found" || badName.Error.Details.Field != "username" {
		t.Fatalf("unexpected unknown user refusal: %#v", badName)
	}
	db := c.environmentFixture()
	var roleRows, unclean, committed, unchangedRows, replays, refused int
	if err := db.QueryRow(`SELECT
 (SELECT count(*) FROM environment_audit WHERE environment_id=? AND action IN ('set_environment_role','revoke_environment_role') AND actor_id=? AND actor_name='admin' AND changed_fields='role' AND reason='administrator' AND outcome='committed'),
 (SELECT count(*) FROM environment_audit WHERE environment_id=? AND (before_role LIKE '%secret%' OR after_role LIKE '%secret%' OR subject_name LIKE '%secret%' OR reason LIKE '%secret%')),
 (SELECT count(*) FROM environment_audit WHERE environment_id=? AND action='set_environment_role' AND outcome='committed' AND subject=? AND subject_name='lee' AND before_role='' AND after_role='viewer'),
 (SELECT count(*) FROM environment_audit WHERE environment_id=? AND action='set_environment_role' AND outcome='unchanged' AND subject=? AND before_role='viewer' AND after_role='viewer' AND changed_fields=''),
 (SELECT count(*) FROM environment_audit WHERE environment_id=? AND action='replay_member_request' AND outcome='committed'),
 (SELECT count(*) FROM environment_audit WHERE environment_id=? AND outcome='refused' AND ((action='set_environment_role' AND reason='invalid_role') OR (action='set_environment_role' AND reason='user_not_found')))`,
		a, adminID, a, a, leeID, a, leeID, a, a).Scan(&committed, &unclean, &roleRows, &unchangedRows, &replays, &refused); err != nil || committed < 3 || unclean != 0 || roleRows != 1 || unchangedRows != 1 || replays != 3 || refused != 2 {
		t.Fatalf("unexpected member audit: err=%v committed=%d unclean=%d role=%d unchanged=%d replays=%d refused=%d", err, committed, unclean, roleRows, unchangedRows, replays, refused)
	}
	var leak int
	if err := db.QueryRow(`SELECT
 (SELECT count(*) FROM environment_audit WHERE actor_name LIKE '%secret%' OR subject_name LIKE '%secret%' OR reason LIKE '%secret%' OR before_role LIKE '%secret%' OR after_role LIKE '%secret%')
 +(SELECT count(*) FROM environment_requests WHERE target_name LIKE '%secret%' OR role LIKE '%secret%' OR notice LIKE '%secret%')`).Scan(&leak); err != nil || leak != 0 {
		t.Fatalf("raw invalid input persisted in audit or request ledger: %v %d", err, leak)
	}
}

func TestMemberAuditOutageAtomicity(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	leeID, lee := c.newMember(admin, "lee")
	a := c.environments(admin, "POST", "", "add-a", `{"name":"Alpha"}`, 201).EnvironmentID
	c.members(admin, a, "PUT", "seed", `{"username":"lee","role":"viewer"}`, 200)
	db := c.environmentFixture()
	if _, err := db.Exec(`CREATE TRIGGER deny_member BEFORE INSERT ON environment_audit
 WHEN NEW.action IN ('set_environment_role','revoke_environment_role') BEGIN SELECT RAISE(ABORT,'offline'); END`); err != nil {
		t.Fatal(err)
	}
	if got := c.members(admin, a, "PUT", "blocked", `{"username":"lee","role":"editor"}`, 503); got.RequestID == "" {
		t.Fatal("missing request ID on audit outage")
	}
	if got := c.members(admin, a, "GET", "", "", 200); len(got.Members) != 1 || got.Members[0] != (member{UserID: leeID, Username: "lee", Role: "viewer"}) {
		t.Fatalf("role changed without audit: %#v", got.Members)
	}
	var rows int
	if err := db.QueryRow("SELECT count(*) FROM environment_requests WHERE actor_id=(SELECT id FROM users WHERE username='admin') AND key_hash=(SELECT key_hash FROM environment_requests WHERE request_id=(SELECT request_id FROM environment_audit WHERE action='set_environment_role' AND outcome='committed' ORDER BY recorded_at LIMIT 1))").Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("DROP TRIGGER deny_member"); err != nil {
		t.Fatal(err)
	}
	retried := c.members(admin, a, "PUT", "blocked", `{"username":"lee","role":"editor"}`, 200)
	if !retried.Changed || retried.Replayed || memberRole(t, retried) != "editor" {
		t.Fatalf("retry after outage did not commit once: %#v", retried)
	}
	if _, err := db.Exec(`CREATE TRIGGER deny_revoke BEFORE INSERT ON environment_audit
 WHEN NEW.action='revoke_environment_role' BEGIN SELECT RAISE(ABORT,'offline'); END`); err != nil {
		t.Fatal(err)
	}
	c.members(admin, a, "DELETE", "blocked-revoke", `{"username":"lee"}`, 503)
	if got := c.members(admin, a, "GET", "", "", 200); len(got.Members) != 1 || got.Members[0].Role != "editor" {
		t.Fatalf("member removed without audit: %#v", got.Members)
	}
	if _, err := db.Exec("DROP TRIGGER deny_revoke"); err != nil {
		t.Fatal(err)
	}
	removed := c.members(admin, a, "DELETE", "blocked-revoke", `{"username":"lee"}`, 200)
	if !removed.Changed || removed.Replayed || removed.Role != nil {
		t.Fatalf("retry after outage did not commit once: %#v", removed)
	}
	c.call("/me", lee, nil, 200)
}

func TestMemberSameNameAndGlobalDemotion(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	adminID := c.call("/me", admin, nil, 200).User.UserID
	leeID, lee := c.newMember(admin, "lee")
	a := c.environments(admin, "POST", "", "add-a", `{"name":"Alpha"}`, 201).EnvironmentID
	b := c.environments(admin, "POST", "", "add-b", `{"name":"Beta"}`, 201).EnvironmentID
	c.members(admin, b, "PUT", "lee-viewer", `{"username":"lee","role":"viewer"}`, 200)

	c.action(admin, leeID, "grant-administrator", "promote", 200)
	c.call("/me", lee, nil, 401)
	leeAdmin := c.signIn("lee", replacement, 200).Token
	if !c.call("/me", leeAdmin, nil, 200).User.Administrator {
		t.Fatal("promotion did not take effect on login")
	}
	envs := c.environments(leeAdmin, "GET", "", "", "", 200).Environments
	if len(envs) != 2 || envs[0].EnvironmentID != a || envs[0].Role != "administrator" || envs[1].EnvironmentID != b || envs[1].Role != "administrator" {
		t.Fatalf("control plane administrator did not inherit all environments: %#v", envs)
	}
	if got := c.members(admin, b, "GET", "", "", 200).Members; len(got) != 1 || got[0] != (member{UserID: leeID, Username: "lee", Role: "viewer"}) {
		t.Fatalf("promotion changed explicit environment role: %#v", got)
	}
	created := c.environments(leeAdmin, "POST", "", "lee-adds-c", `{"name":"Gamma"}`, 201)
	if members := c.members(admin, created.EnvironmentID, "GET", "", "", 200).Members; len(members) != 0 {
		t.Fatal("control plane administrator became an explicit member on creation")
	}

	c.action(admin, leeID, "revoke-administrator", "demote", 200)
	c.call("/me", leeAdmin, nil, 401)
	lee2 := c.signIn("lee", replacement, 200).Token
	if c.call("/me", lee2, nil, 200).User.Administrator {
		t.Fatal("demotion did not revoke control plane authority")
	}
	envs = c.environments(lee2, "GET", "", "", "", 200).Environments
	if len(envs) != 1 || envs[0].EnvironmentID != b || envs[0].Role != "viewer" {
		t.Fatalf("demotion did not retain only explicit role: %#v", envs)
	}
	for _, hidden := range []string{a, created.EnvironmentID} {
		if got := c.environments(lee2, "GET", hidden, "", "", 404); got.Error.Code != "environment_not_found" {
			t.Fatal("demoted user retained inherited access")
		}
		if got := c.members(lee2, hidden, "GET", "", "", 404); got.Error.Code != "environment_not_found" {
			t.Fatal("demoted user retained member visibility")
		}
	}
	if got := c.members(lee2, b, "GET", "", "", 403); got.Error.Code != "environment_forbidden" {
		t.Fatalf("demoted viewer read members: %#v", got)
	}
	if got := c.members(lee2, b, "PUT", "write", `{"username":"lee","role":"editor"}`, 403); got.Error.Code != "environment_forbidden" {
		t.Fatal("demoted viewer changed roles")
	}
	if got := c.action(admin, adminID, "revoke-administrator", "last-admin", 409); got.Error.Code != "last_administrator" {
		t.Fatalf("last available administrator was demoted: %#v", got)
	}

	c.action(admin, leeID, "delete", "delete-lee", 200)
	c.call("/me", lee2, nil, 401)
	recreated := c.users(admin, "POST", "/users", "recreate-lee", `{"username":"lee"}`, 201)
	if recreated.UserID == leeID {
		t.Fatal("recycled username reused the original ID")
	}
	limited := c.signIn("lee", recreated.TemporaryPassword, 200)
	c.call("/password", limited.Token, change(recreated.TemporaryPassword, replacement), 200)
	newLee := c.signIn("lee", replacement, 200).Token
	if envs = c.environments(newLee, "GET", "", "", "", 200).Environments; len(envs) != 0 {
		t.Fatalf("same-name user inherited environment access: %#v", envs)
	}
	if got := c.environments(newLee, "GET", b, "", "", 404); got.Error.Code != "environment_not_found" {
		t.Fatal("same-name user saw the original environment")
	}
	if got := c.members(admin, b, "GET", "", "", 200).Members; len(got) != 0 {
		t.Fatalf("deleted user's explicit role survived: %#v", got)
	}
	c.members(admin, b, "PUT", "new-lee-viewer", `{"username":"lee","role":"viewer"}`, 200)
	if got := c.members(admin, b, "GET", "", "", 200).Members; len(got) != 1 || got[0].UserID != recreated.UserID || got[0].Username != "lee" {
		t.Fatalf("same-name member resolved to wrong identity: %#v", got)
	}
	db := c.environmentFixture()
	var old, fresh int
	if err := db.QueryRow(`SELECT
 (SELECT count(*) FROM environment_audit WHERE environment_id=? AND action='set_environment_role' AND subject=? AND subject_name='lee'),
 (SELECT count(*) FROM environment_audit WHERE environment_id=? AND action='set_environment_role' AND subject=? AND subject_name='lee')`, b, leeID, b, recreated.UserID).Scan(&old, &fresh); err != nil || old != 1 || fresh != 1 {
		t.Fatalf("history did not retain original IDs: %v old=%d fresh=%d", err, old, fresh)
	}
}

func TestEditorRoleCannotManageMembers(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	_, lee := c.newMember(admin, "lee")
	a := c.environments(admin, "POST", "", "add-a", `{"name":"Alpha"}`, 201).EnvironmentID
	c.members(admin, a, "PUT", "lee-editor", `{"username":"lee","role":"editor"}`, 200)
	if got := c.environments(lee, "GET", a, "", "", 200).Environment; got.Role != "editor" {
		t.Fatal("wrong editor role")
	}
	if got := c.members(lee, a, "GET", "", "", 403); got.Error.Code != "environment_forbidden" {
		t.Fatalf("editor listed members: %#v", got)
	}
	for _, write := range []struct{ method, key, body string }{
		{"PUT", "set", `{"username":"lee","role":"administrator"}`},
		{"PUT", "", `{`},
		{"DELETE", "remove", `{"username":"lee"}`},
		{"DELETE", "", `{`},
	} {
		if got := c.members(lee, a, write.method, write.key, write.body, 403); got.Error.Code != "environment_forbidden" {
			t.Fatalf("editor write %s succeeded or leaked validation: %#v", write.method, got)
		}
	}
	if got := c.environments(lee, "PUT", a, "rename", `{"name":"Other"}`, 403); got.Error.Code != "environment_forbidden" {
		t.Fatal("editor updated environment settings")
	}
	if got := c.environments(lee, "POST", "", "create", `{"name":"Other"}`, 403); got.Error.Code != "administrator_required" {
		t.Fatal("editor created an environment")
	}
	if got := c.members(admin, a, "GET", "", "", 200).Members; len(got) != 1 || got[0].Role != "editor" {
		t.Fatalf("editor changed roles: %#v", got)
	}
}

func TestEnvironmentCreationAdministratorAudit(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	adminID := c.call("/me", admin, nil, 200).User.UserID
	leeID, _ := c.newMember(admin, "lee")
	refused := c.environments(admin, "POST", "", "refused", `{"name":"Alpha","administrators":["secret-unknown"]}`, 422)
	if refused.Error.Code != "user_not_found" {
		t.Fatalf("unexpected refusal: %#v", refused)
	}
	created := c.environments(admin, "POST", "", "created", `{"name":"Alpha","administrators":["lee"]}`, 201)
	db := c.environmentFixture()
	var localActor, roleActor, subjectName, after, reason, outcome, fields, related string
	err := db.QueryRow(`SELECT e.actor_name,r.actor_name,r.subject_name,r.after_role,r.reason,r.outcome,r.changed_fields,r.related
 FROM environment_audit e JOIN environment_audit r ON r.environment_id=e.environment_id AND r.action='set_environment_role'
 WHERE e.environment_id=? AND e.action='create_environment' AND e.related=? AND r.subject=? AND r.reason='initial_administrator'
 AND r.actor_id=? AND r.changed_fields='role' AND r.before_role='' AND r.outcome='committed'`,
		created.EnvironmentID, created.RequestID, leeID, adminID).Scan(&localActor, &roleActor, &subjectName, &after, &reason, &outcome, &fields, &related)
	if err != nil || localActor != "admin" || roleActor != "admin" || subjectName != "lee" || after != "administrator" || reason != "initial_administrator" || outcome != "committed" || fields != "role" || related != created.RequestID {
		t.Fatalf("unexpected creation audit: err=%v %q %q %q %q %q %q %q %q", err, localActor, roleActor, subjectName, after, reason, outcome, fields, related)
	}
	var leak, roles, envs int
	if err := db.QueryRow(`SELECT
 (SELECT count(*) FROM environment_audit WHERE reason LIKE '%secret-unknown%' OR subject_name LIKE '%secret-unknown%' OR actor_name LIKE '%secret-unknown%'),
 (SELECT count(*) FROM environment_roles WHERE user_id=?),
 (SELECT count(*) FROM environments)`, leeID).Scan(&leak, &roles, &envs); err != nil || leak != 0 || roles != 1 || envs != 1 {
		t.Fatalf("unexpected refused creation effect: %v leak=%d roles=%d envs=%d", err, leak, roles, envs)
	}
	var globalReason string
	if err := db.QueryRow("SELECT reason FROM global_audit WHERE id=?", refused.RequestID).Scan(&globalReason); err != nil || globalReason != "user_not_found" {
		t.Fatalf("missing safe refusal reason: %v %q", err, globalReason)
	}
}

func TestMemberSchemaUpgrade(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	leeID, lee := c.newMember(admin, "lee")
	a := c.environments(admin, "POST", "", "add-a", `{"name":"Alpha"}`, 201).EnvironmentID
	c.stop()
	db := c.environmentFixture()
	if _, err := db.Exec(`DROP TABLE environment_audit;
 CREATE TABLE environment_audit (
 id TEXT PRIMARY KEY, recorded_at TEXT NOT NULL, generation TEXT NOT NULL,
 environment_id TEXT NOT NULL, source TEXT NOT NULL, action TEXT NOT NULL,
 subject TEXT NOT NULL, actor_id TEXT NOT NULL, related TEXT NOT NULL,
 reason TEXT NOT NULL DEFAULT 'global_action', outcome TEXT NOT NULL DEFAULT 'committed',
 changed_fields TEXT NOT NULL DEFAULT ''
) STRICT;
 DROP TABLE environment_requests;
 CREATE TABLE environment_requests (
 request_id TEXT PRIMARY KEY, generation TEXT NOT NULL, actor_id TEXT NOT NULL,
 actor_name TEXT NOT NULL, login_id TEXT NOT NULL, scope TEXT NOT NULL,
 key_hash BLOB NOT NULL, intent_hash BLOB NOT NULL, deadline TEXT NOT NULL,
 environment_id TEXT NOT NULL, outcome TEXT NOT NULL, reason TEXT NOT NULL,
 UNIQUE(actor_id,scope,key_hash)
) STRICT;`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	c.start()
	got := c.members(admin, a, "PUT", "upgrade", `{"username":"lee","role":"editor"}`, 200)
	if !got.Changed || got.UserID != leeID || memberRole(t, got) != "editor" {
		t.Fatalf("upgraded schema did not accept member changes: %#v", got)
	}
	if members := c.members(lee, a, "GET", "", "", 403); members.Error.Code != "environment_forbidden" {
		t.Fatalf("upgraded role matrix broken: %#v", members)
	}
	if members := c.members(admin, a, "GET", "", "", 200).Members; len(members) != 1 || members[0].Role != "editor" {
		t.Fatalf("upgraded member list wrong: %#v", members)
	}
}

func TestInterruptedMemberResponseReplays(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	leeID, _ := c.newMember(admin, "lee")
	a := c.environments(admin, "POST", "", "add-a", `{"name":"Alpha"}`, 201).EnvironmentID
	const body = `{"username":"lee","role":"editor"}`
	req := userRequest(admin, "PUT", "/environments/"+a+"/members", "lost", body)
	c.handler.ServeHTTP(interruptedResponse{httptest.NewRecorder()}, req)
	replay := c.members(admin, a, "PUT", "lost", body, 200)
	if !replay.Replayed || replay.RequestID == "" || replay.UserID != leeID || memberRole(t, replay) != "editor" {
		t.Fatalf("lost member response was not replayed: %#v", replay)
	}
	db := c.environmentFixture()
	var committed, replays int
	if err := db.QueryRow(`SELECT
 (SELECT count(*) FROM environment_audit WHERE environment_id=? AND action='set_environment_role' AND outcome='committed' AND id=?),
 (SELECT count(*) FROM environment_audit WHERE environment_id=? AND action='replay_member_request' AND related=?)`,
		a, replay.RequestID, a, replay.RequestID).Scan(&committed, &replays); err != nil || committed != 1 || replays != 1 {
		t.Fatalf("unexpected interrupted member audit: %v committed=%d replays=%d", err, committed, replays)
	}
	if got := c.members(admin, a, "GET", "", "", 200).Members; len(got) != 1 || got[0] != (member{UserID: leeID, Username: "lee", Role: "editor"}) {
		t.Fatalf("unexpected member state after replay: %#v", got)
	}
}
