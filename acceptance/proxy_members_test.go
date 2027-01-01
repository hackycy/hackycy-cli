//go:build acceptance

package acceptance

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/ncruces/go-sqlite3"
)

func (s *userServer) memberCall(method, path, token, key string, body any, status int) map[string]any {
	s.t.Helper()
	var data []byte
	if body != nil {
		var err error
		data, err = json.Marshal(body)
		mustStore(s.t, err)
	}
	req, err := http.NewRequestWithContext(s.t.Context(), method, s.base+path, bytes.NewReader(data))
	mustStore(s.t, err)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	resp, err := s.client.Do(req)
	mustStore(s.t, err)
	defer resp.Body.Close()
	var got map[string]any
	mustStore(s.t, json.NewDecoder(resp.Body).Decode(&got))
	if resp.StatusCode != status {
		s.t.Fatalf("%s %s: got %d %v, want %d", method, path, resp.StatusCode, got, status)
	}
	if got["requestId"] == "" {
		s.t.Fatal("missing request ID")
	}
	return got
}

func (s *userServer) createPasswordUser(admin, name string) (string, string, string) {
	s.t.Helper()
	created := s.call("users", admin, rand.Text(), map[string]string{"username": name}, 201)
	password := rand.Text()
	limited := s.call("login", "", "", map[string]string{"username": name, "password": created.TemporaryPassword}, 200)
	s.call("password", limited.Token, "", map[string]string{"currentPassword": created.TemporaryPassword, "newPassword": password}, 200)
	return created.UserID, password, s.login(name, password)
}

func memberNames(t *testing.T, got map[string]any) string {
	t.Helper()
	items, ok := got["members"].([]any)
	if !ok {
		t.Fatalf("missing member list: %v", got)
	}
	var names, roles []string
	for _, raw := range items {
		m := raw.(map[string]any)
		names = append(names, m["username"].(string))
		roles = append(roles, m["role"].(string))
	}
	return strings.Join(names, ",") + ":" + strings.Join(roles, ",")
}

func TestProxyMemberRolesAndIsolation(t *testing.T) {
	s := startUserServer(t)
	_, _, lee := s.createPasswordUser(s.admin, "lee")
	s.createPasswordUser(s.admin, "wang")

	const path = "environments"
	bad := s.memberCall("POST", path, s.admin, rand.Text(), map[string]any{"name": "Alpha", "administrators": []string{"unknown"}}, 422)
	if bad["error"].(map[string]any)["code"] != "user_not_found" {
		t.Fatal("unknown initial administrator was not refused")
	}
	duplicate := s.memberCall("POST", path, s.admin, rand.Text(), map[string]any{"name": "Alpha", "administrators": []string{"lee", "lee"}}, 422)
	if duplicate["error"].(map[string]any)["code"] != "duplicate_administrator" {
		t.Fatal("duplicate initial administrator was not refused")
	}
	alpha := s.memberCall("POST", path, s.admin, rand.Text(), map[string]any{"name": "Alpha", "administrators": []string{"lee"}}, 201)["environmentId"].(string)
	beta := s.memberCall("POST", path, s.admin, rand.Text(), map[string]any{"name": "Beta"}, 201)["environmentId"].(string)
	gamma := s.memberCall("POST", path, s.admin, rand.Text(), map[string]any{"name": "Gamma"}, 201)["environmentId"].(string)

	if got := memberNames(t, s.memberCall("GET", path+"/"+alpha+"/members", s.admin, "", nil, 200)); got != "lee:administrator" {
		t.Fatalf("unexpected initial members: %s", got)
	}
	s.memberCall("PUT", path+"/"+beta+"/members", s.admin, "lee-viewer", map[string]string{"username": "lee", "role": "viewer"}, 200)
	s.memberCall("PUT", path+"/"+gamma+"/members", s.admin, "wang-gamma", map[string]string{"username": "wang", "role": "administrator"}, 200)
	if got := memberNames(t, s.memberCall("GET", path+"/"+gamma+"/members", s.admin, "", nil, 200)); got != "wang:administrator" {
		t.Fatalf("unexpected gamma members: %s", got)
	}

	list := s.memberCall("GET", path, lee, "", nil, 200)["environments"].([]any)
	if len(list) != 2 || list[0].(map[string]any)["environmentId"] != alpha || list[0].(map[string]any)["role"] != "administrator" || list[1].(map[string]any)["environmentId"] != beta || list[1].(map[string]any)["role"] != "viewer" {
		t.Fatalf("wrong visible environments: %v", list)
	}
	s.memberCall("GET", path+"/"+gamma, lee, "", nil, 404)
	s.memberCall("GET", path+"/"+gamma+"/members", lee, "", nil, 404)
	s.memberCall("PUT", path+"/"+beta+"/members", lee, "lee-self", map[string]string{"username": "lee", "role": "administrator"}, 403)
	s.memberCall("PUT", path+"/"+beta+"/members", lee, "", `{`, 403)
	s.memberCall("DELETE", path+"/"+gamma+"/members", lee, "lee-hidden", map[string]string{"username": "wang"}, 404)
	if got := memberNames(t, s.memberCall("GET", path+"/"+alpha+"/members", lee, "", nil, 200)); got != "lee:administrator" {
		t.Fatalf("environment administrator could not read own members: %s", got)
	}
	// A role change takes effect immediately without revoking the session.
	s.memberCall("PUT", path+"/"+beta+"/members", s.admin, "lee-editor", map[string]string{"username": "lee", "role": "editor"}, 200)
	if got := s.memberCall("GET", path+"/"+beta, lee, "", nil, 200)["environment"].(map[string]any)["role"]; got != "editor" {
		t.Fatalf("role change not visible immediately: %v", got)
	}
	s.call("me", lee, "", nil, 200)
	s.memberCall("PUT", path+"/"+beta+"/members", s.admin, "lee-back", map[string]string{"username": "lee", "role": "viewer"}, 200)
	s.call("me", lee, "", nil, 200)

	// The only explicit administrator can be removed with a hint; the control
	// plane administrator keeps managing the environment.
	last := s.memberCall("DELETE", path+"/"+gamma+"/members", s.admin, "wang-remove", map[string]string{"username": "wang"}, 200)
	if last["notice"] != "last_environment_administrator" || last["role"] != nil || last["changed"] != true {
		t.Fatalf("missing last administrator notice: %v", last)
	}
	if got := memberNames(t, s.memberCall("GET", path+"/"+gamma+"/members", s.admin, "", nil, 200)); got != ":" {
		t.Fatalf("gamma members after removal: %s", got)
	}
	if got := s.memberCall("GET", path+"/"+gamma, s.admin, "", nil, 200)["environment"].(map[string]any)["role"]; got != "administrator" {
		t.Fatal("global administrator lost management after last explicit removal")
	}

}

func TestProxyMemberAuditInterruptionAndRestart(t *testing.T) {
	s := startUserServer(t)
	leeID, leePassword, lee := s.createPasswordUser(s.admin, "lee")
	alpha := s.memberCall("POST", "environments", s.admin, rand.Text(), map[string]any{"name": "Alpha", "administrators": []string{"lee"}}, 201)["environmentId"].(string)
	beta := s.memberCall("POST", "environments", s.admin, rand.Text(), map[string]any{"name": "Beta"}, 201)["environmentId"].(string)
	// Global demotion retains only the explicit role.
	s.memberCall("PUT", "environments/"+beta+"/members", s.admin, "lee-viewer", map[string]string{"username": "lee", "role": "viewer"}, 200)
	s.memberCall("PUT", "environments/"+alpha+"/members", s.admin, "lee-admin", map[string]string{"username": "lee", "role": "administrator"}, 200)

	changeKey := rand.Text()
	changed := s.memberCall("PUT", "environments/"+alpha+"/members", s.admin, changeKey, map[string]string{"username": "lee", "role": "editor"}, 200)
	if changedChanged, _ := changed["changed"].(bool); !changedChanged || changed["role"] != "editor" {
		t.Fatalf("member role change failed: %v", changed)
	}
	secretInput := "secret-member-input-" + rand.Text()
	refused := s.memberCall("PUT", "environments/"+alpha+"/members", s.admin, rand.Text(), map[string]string{"username": secretInput, "role": "viewer"}, 422)
	if refused["error"].(map[string]any)["code"] != "user_not_found" {
		t.Fatal("unknown username was not refused")
	}
	badRole := "secret-role-input-" + rand.Text()
	if got := s.memberCall("PUT", "environments/"+alpha+"/members", s.admin, rand.Text(), map[string]string{"username": "lee", "role": badRole}, 422); got["error"].(map[string]any)["code"] != "invalid_role" {
		t.Fatal("invalid role was not refused")
	}

	// Request keys, passwords and tokens never reach the database or logs.
	s.interrupt(changeKey, leePassword, lee, secretInput, badRole)
	s.start()

	db := openServer(t, s.database)
	if got := scalar(t, db, "SELECT count(*) FROM environment_audit WHERE action='set_environment_role' AND subject="+sqlite3.Quote(leeID)+" AND subject_name='lee' AND actor_name='admin' AND after_role='editor' AND outcome='committed'"); got != "1" {
		t.Fatalf("missing committed member audit: %s", got)
	}
	if got := scalar(t, db, "SELECT count(*) FROM environment_audit WHERE reason LIKE '%"+secretInput+"%' OR subject_name LIKE '%"+secretInput+"%' OR reason LIKE '%"+badRole+"%' OR after_role LIKE '%"+badRole+"%'"); got != "0" {
		t.Fatal("invalid member input persisted in audit")
	}
	if got := scalar(t, db, "SELECT count(*) FROM environment_audit WHERE action='set_environment_role' AND outcome='refused'"); got != "2" {
		t.Fatalf("missing member refusal audit: %s", got)
	}

	if err := db.Exec(`CREATE TRIGGER deny_member BEFORE INSERT ON environment_audit
 WHEN NEW.action IN ('set_environment_role','revoke_environment_role') AND NEW.environment_id=` + sqlite3.Quote(alpha) + `
 BEGIN SELECT RAISE(ABORT,'audit paused'); END`); err != nil {
		t.Fatal(err)
	}
	outageKey := rand.Text()
	outage := s.memberCall("PUT", "environments/"+alpha+"/members", s.admin, outageKey, map[string]string{"username": "lee", "role": "administrator"}, 503)
	if outage["error"].(map[string]any)["code"] != "session_unavailable" {
		t.Fatalf("audit outage not reported: %v", outage)
	}
	if got := memberNames(t, s.memberCall("GET", "environments/"+alpha+"/members", s.admin, "", nil, 200)); got != "lee:editor" {
		t.Fatalf("role changed without audit: %s", got)
	}
	mustStore(t, db.Exec("DROP TRIGGER deny_member"))
	mustStore(t, db.Close())

	replay := s.memberCall("PUT", "environments/"+alpha+"/members", s.admin, changeKey, map[string]string{"username": "lee", "role": "editor"}, 200)
	if replay["replayed"] != true || replay["requestId"] != changed["requestId"] || replay["role"] != "editor" {
		t.Fatalf("lost member receipt after restart: %v", replay)
	}
	retried := s.memberCall("PUT", "environments/"+alpha+"/members", s.admin, outageKey, map[string]string{"username": "lee", "role": "administrator"}, 200)
	if retried["replayed"] != false || retried["role"] != "administrator" || retried["changed"] != true {
		t.Fatalf("outage retry did not commit once: %v", retried)
	}
	removed := s.memberCall("DELETE", "environments/"+alpha+"/members", s.admin, rand.Text(), map[string]string{"username": "lee"}, 200)
	if removed["notice"] != "last_environment_administrator" || removed["role"] != nil || removed["changed"] != true {
		t.Fatalf("last explicit administrator removal lost its notice: %v", removed)
	}
	if got := memberNames(t, s.memberCall("GET", "environments/"+alpha+"/members", s.admin, "", nil, 200)); got != ":" {
		t.Fatalf("member removal not reflected: %s", got)
	}
	if got := s.memberCall("GET", "environments/"+alpha, s.admin, "", nil, 200)["environment"].(map[string]any)["role"]; got != "administrator" {
		t.Fatal("global administrator lost management after last explicit removal")
	}

	// Promote and demote the member through global account management.
	s.memberCall("PUT", "environments/"+beta+"/members", s.admin, "lee-viewer-again", map[string]string{"username": "lee", "role": "viewer"}, 200)
	s.call("users/"+leeID+"/grant-administrator", s.admin, rand.Text(), map[string]string{}, 200)
	s.call("me", lee, "", nil, 401)
	promoted := s.login("lee", leePassword)
	s.memberCall("GET", "environments/"+alpha+"/members", promoted, "", nil, 200)
	s.call("users/"+leeID+"/revoke-administrator", s.admin, rand.Text(), map[string]string{}, 200)
	s.call("me", promoted, "", nil, 401)
	demoted := s.login("lee", leePassword)
	list := s.memberCall("GET", "environments", demoted, "", nil, 200)["environments"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["environmentId"] != beta || list[0].(map[string]any)["role"] != "viewer" {
		t.Fatalf("demotion did not keep only explicit role: %v", list)
	}
	s.memberCall("GET", "environments/"+alpha, demoted, "", nil, 404)
	s.memberCall("GET", "environments/"+beta+"/members", demoted, "", nil, 403)

	// Same-name recreation does not inherit the old member or history.
	s.call("users/"+leeID, s.admin, rand.Text(), nil, 200)
	s.call("me", demoted, "", nil, 401)
	recreated := s.call("users", s.admin, rand.Text(), map[string]string{"username": "lee"}, 201)
	newPassword := rand.Text()
	limited := s.login("lee", recreated.TemporaryPassword)
	s.call("password", limited, "", map[string]string{"currentPassword": recreated.TemporaryPassword, "newPassword": newPassword}, 200)
	newLee := s.login("lee", newPassword)
	if got := s.memberCall("GET", "environments", newLee, "", nil, 200)["environments"].([]any); len(got) != 0 {
		t.Fatalf("same-name user inherited access: %v", got)
	}
	if got := memberNames(t, s.memberCall("GET", "environments/"+beta+"/members", s.admin, "", nil, 200)); got != ":" {
		t.Fatalf("deleted member remained: %s", got)
	}

	db = openServer(t, s.database)
	defer db.Close()
	query := func(statement string) string { return scalar(t, db, statement) }
	if query("SELECT count(*) FROM environment_audit WHERE action='set_environment_role' AND outcome='committed' AND subject="+sqlite3.Quote(leeID)+" AND subject_name='lee'") != "4" {
		t.Fatal("original identity history was not retained")
	}
	if query("SELECT reason FROM environment_audit WHERE action='replay_member_request' AND related="+sqlite3.Quote(changed["requestId"])) != "administrator" {
		t.Fatal("missing member replay audit")
	}
	if query("SELECT count(*) FROM environment_audit WHERE action='revoke_environment_role' AND outcome='committed' AND subject="+sqlite3.Quote(leeID)+" AND subject_name='lee' AND before_role='administrator' AND after_role=''") != "1" {
		t.Fatal("missing member removal audit")
	}
	t.Logf("generation=%s alpha=%s beta=%s member=%s change=%s outage=%s", query("SELECT generation FROM global_audit LIMIT 1"), alpha, beta, leeID, changed["requestId"], outage["requestId"])
	t.Log("verified restart replay, audit outage rollback, safe refusal audit, global demotion, same-name recreation and redaction")
}
