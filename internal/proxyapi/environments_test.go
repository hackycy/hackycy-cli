package proxyapi_test

import (
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

type environment struct {
	EnvironmentID, Name, Description, Role string
	Bound                                  bool
}

type environmentResponse struct {
	RequestID, EnvironmentID string
	Environments             []environment
	Environment              environment
	Changed, Replayed        bool
	DeduplicateUntil         time.Time
	Error                    struct {
		Code    string
		Details struct{ Field string }
	}
}

func (c *console) environments(token, method, id, key, body string, status int) environmentResponse {
	c.t.Helper()
	path := "/environments"
	if id != "" {
		path += "/" + id
	}
	w := httptest.NewRecorder()
	c.handler.ServeHTTP(w, userRequest(token, method, path, key, body))
	var got environmentResponse
	if json.Unmarshal(w.Body.Bytes(), &got) != nil || w.Code != status || got.RequestID == "" || w.Header().Get("Cache-Control") != "no-store" {
		c.t.Fatalf("%s %s: got %d (%s), want %d with request ID and no-store", method, path, w.Code, got.Error.Code, status)
	}
	if id != "" {
		path = "/environments/{envId}"
	}
	c.doc.validate(c.t, method, path, []byte(body), w)
	return got
}

func TestEnvironmentDirectoryStartsEmpty(t *testing.T) {
	c := newConsole(t)
	c.environments("", "GET", "", "", "", 401)
	c.environments(c.login(c.initial).Token, "GET", "", "", "", 403)
	admin := c.authenticated()
	for range 2 {
		if list := c.environments(admin, "GET", "", "", "", 200).Environments; list == nil || len(list) != 0 {
			t.Fatal("expected no automatic local environment")
		}
		c.stop()
		c.start()
	}
}

func TestEnvironmentCreationAndRestart(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	const body = `{"name":"  Straße　","description":"north"}`
	c.environments(admin, "POST", "", "", body, 400)
	c.environments(admin, "POST", "", "invalid", `{"name":"  "}`, 422)
	c.environments(admin, "POST", "", "malformed", `{"name":"A","bound":true}`, 400)
	created := c.environments(admin, "POST", "", "first", body, 201)
	if created.EnvironmentID == "" || !created.Changed || created.Replayed || created.DeduplicateUntil.Before(c.now.Add(24*time.Hour)) {
		t.Fatal("expected stable environment ID and receipt")
	}
	c.stop()
	c.start()
	replay := c.environments(admin, "POST", "", "first", `{"description":"north","name":"Straße"}`, 201)
	if !replay.Replayed || replay.RequestID != created.RequestID || replay.EnvironmentID != created.EnvironmentID {
		t.Fatal("lost original creation")
	}
	c.environments(admin, "POST", "", "first", `{"name":"other"}`, 409)
	duplicate := c.environments(admin, "POST", "", "second", `{"name":" STRASSE "}`, 409)
	if duplicate.Error.Details.Field != "name" {
		t.Fatal("missing duplicate name location")
	}
	got := c.environments(admin, "GET", "", "", "", 200).Environments
	if len(got) != 1 || got[0] != (environment{EnvironmentID: created.EnvironmentID, Name: "Straße", Description: "north", Role: "administrator"}) {
		t.Fatal("expected one unbound environment and effective administrator")
	}
}

func (c *console) environmentFixture() *sql.DB {
	c.t.Helper()
	db, err := sql.Open("sqlite3", filepath.Join(c.root, "control", "server.db"))
	if err != nil {
		c.t.Fatal(err)
	}
	c.t.Cleanup(func() { db.Close() })
	return db
}

func TestEnvironmentUpgradePreservesMembership(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	uid, lee := c.newLee(admin)
	c.stop()
	db := c.environmentFixture()
	if _, err := db.Exec(`DROP TABLE environments;
 CREATE TABLE environments (id TEXT PRIMARY KEY, name TEXT NOT NULL) STRICT;
 INSERT INTO environments VALUES('A','Alpha'),('B','Beta');
 `); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO environment_roles VALUES('A',?,'viewer')`, uid); err != nil {
		t.Fatal(err)
	}
	c.start()
	list := c.environments(lee, "GET", "", "", "", 200).Environments
	if len(list) != 1 || list[0] != (environment{EnvironmentID: "A", Name: "Alpha", Role: "viewer"}) {
		t.Fatal("lost existing role or exposed another environment")
	}
	c.environments(admin, "POST", "", "taken", `{"name":"alpha"}`, 409)
}

func (c *console) grantViewer(id, uid string) {
	c.t.Helper()
	if _, err := c.environmentFixture().Exec("INSERT INTO environment_roles VALUES(?,?,'viewer')", id, uid); err != nil {
		c.t.Fatal(err)
	}
}

func TestEnvironmentDeepLinkRequiresCurrentAccess(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	id := c.environments(admin, "POST", "", "create-A", `{"name":"anotherID"}`, 201).EnvironmentID
	uid, lee := c.newLee(admin)
	c.environments("", "GET", id, "", "", 401)
	c.environments(lee, "POST", "", "", "{}", 403)
	for _, target := range []string{id, "anotherID"} {
		if got := c.environments(lee, "GET", target, "", "", 404); got.Error.Code != "environment_not_found" || got.Environment.Name != "" {
			t.Fatal("invisible and missing targets must be indistinguishable")
		}
	}
	c.environments(admin, "GET", "anotherID", "", "", 404)
	c.grantViewer(id, uid)
	if e := c.environments(lee, "GET", id, "", "", 200).Environment; e.Role != "viewer" || e.EnvironmentID != id || e.Name != "anotherID" {
		t.Fatal("wrong workspace")
	}
	c.action(admin, uid, "grant-administrator", "grant", 200)
	admin2 := c.signIn("lee", replacement, 200).Token
	next := c.environments(admin2, "POST", "", "create-B", `{"name":"Second"}`, 201).EnvironmentID
	if e := c.environments(admin, "GET", next, "", "", 200).Environment; e.Role != "administrator" {
		t.Fatal("existing administrator cannot manage a new environment")
	}
	c.action(admin, uid, "revoke-administrator", "revoke", 200)
	lee = c.signIn("lee", replacement, 200).Token
	c.environments(lee, "GET", next, "", "", 404)
	if list := c.environments(lee, "GET", "", "", "", 200).Environments; len(list) != 1 || list[0].Role != "viewer" {
		t.Fatal("creation gave an explicit membership")
	}
}

func TestEnvironmentRenameAndDescription(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	a := c.environments(admin, "POST", "", "add-a", `{"name":"Local","description":"old"}`, 201).EnvironmentID
	b := c.environments(admin, "POST", "", "add-b", `{"name":"Remote"}`, 201).EnvironmentID
	uid, lee := c.newLee(admin)
	c.grantViewer(a, uid)
	c.environments("", "PUT", a, "", "{}", 401)
	c.environments(lee, "PUT", a, "", "{}", 403)
	c.environments(lee, "PUT", b, "", "{}", 404)
	c.environments(admin, "PUT", "Local", "", "{}", 404)
	c.environments(admin, "PUT", a, "", "{}", 400)
	c.environments(admin, "PUT", a, "taken", `{"name":" REMOTE "}`, 409)
	const update = `{"name":" Edge ","description":"east"}`
	first := c.environments(admin, "PUT", a, "edit", update, 200)
	unchanged := c.environments(admin, "PUT", a, "same", update, 200)
	if !first.Changed || first.EnvironmentID != a || unchanged.Changed || unchanged.Replayed {
		t.Fatal("expected one change with same ID")
	}
	c.environments(admin, "PUT", a, "describe", `{"name":"Edge","description":"west"}`, 200)
	c.environments(admin, "PUT", a, "edit", `{"name":"different"}`, 409)
	c.environments(admin, "PUT", b, "reuse-name", `{"name":"Local"}`, 200)
	c.stop()
	c.start()
	replay := c.environments(admin, "PUT", a, "edit", update, 200)
	if !replay.Replayed || replay.RequestID != first.RequestID {
		t.Fatal("edit receipt lost")
	}
	if e := c.environments(lee, "GET", a, "", "", 200).Environment; e != (environment{EnvironmentID: a, Name: "Edge", Description: "west", Role: "viewer"}) {
		t.Fatal("rename lost access or replay overwrote newer description")
	}
	c.environments(lee, "GET", b, "", "", 404)
}

func TestEnvironmentAuditOutageAndLostReply(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	db := c.environmentFixture()
	exec := func(stmt string) {
		t.Helper()
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	exec(`CREATE TRIGGER global_down BEFORE INSERT ON global_audit BEGIN SELECT RAISE(ABORT,'offline'); END`)
	const create = `{"name":"North","description":"private-input"}`
	c.environments(admin, "POST", "", "sensitive-key", create, 503)
	if len(c.environments(admin, "GET", "", "", "", 200).Environments) != 0 {
		t.Fatal("created without global audit")
	}
	exec("DROP TRIGGER global_down")
	c.handler.ServeHTTP(interruptedResponse{httptest.NewRecorder()}, userRequest(admin, "POST", "/environments", "sensitive-key", create))
	c.stop()
	c.start()
	first := c.environments(admin, "POST", "", "sensitive-key", create, 201)
	if !first.Replayed {
		t.Fatal("lost reply caused new environment")
	}
	id := first.EnvironmentID
	exec(`CREATE TRIGGER local_down BEFORE INSERT ON environment_audit BEGIN SELECT RAISE(ABORT,'offline'); END`)
	const rename = `{"name":"South"}`
	c.environments(admin, "PUT", id, "edit", rename, 503)
	c.environments(admin, "POST", "", "other", rename, 503)
	if e := c.environments(admin, "GET", id, "", "", 200).Environment; e.Name != "North" || e.Description != "private-input" {
		t.Fatal("changed during local outage")
	}
	exec("DROP TRIGGER local_down")
	edit := c.environments(admin, "PUT", id, "edit", rename, 200)
	denied := c.environments(admin, "PUT", id, "invalid", `{"name":"\u0001private-input"}`, 422)
	var generation, local string
	if err := db.QueryRow(`SELECT g.generation,e.id FROM global_audit g JOIN environment_audit e ON e.related=g.id AND g.subject=e.environment_id
 WHERE g.id=? AND g.outcome='committed' AND e.environment_id=?`, first.RequestID, id).Scan(&generation, &local); err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM environment_audit WHERE id=? AND environment_id=? AND outcome='committed')
 AND EXISTS(SELECT 1 FROM environment_audit WHERE id=? AND outcome='refused' AND reason='invalid_environment_name')
 AND NOT EXISTS(SELECT 1 FROM environment_audit WHERE subject<>environment_id OR reason LIKE '%private-input%' OR related='sensitive-key')
 AND NOT EXISTS(SELECT 1 FROM global_audit WHERE action='create_environment' AND (subject<>? OR reason LIKE '%private-input%' OR related='sensitive-key'))`, edit.RequestID, id, denied.RequestID, id).Scan(&ok); err != nil || !ok {
		t.Fatal("inconsistent or unsafe audit")
	}
	t.Logf("generation=%s environment=%s creation=%s localEffect=%s update=%s refusal=%s", generation, id, first.RequestID, local, edit.RequestID, denied.RequestID)
}

func TestEnvironmentGlobalKeyCannotChangeActions(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	c.users(admin, "POST", "/users", "user-key", `{"username":"lee"}`, 201)
	c.environments(admin, "POST", "", "user-key", `{"name":"East"}`, 409)
	c.environments(admin, "POST", "", "environment-key", `{"name":"West"}`, 201)
	c.users(admin, "POST", "/users", "environment-key", `{"username":"sky"}`, 409)
	if len(c.environments(admin, "GET", "", "", "", 200).Environments) != 1 || len(c.users(admin, "GET", "/users", "", "", 200).Users) != 2 {
		t.Fatal("one global request key committed two actions")
	}
}

func TestEnvironmentConcurrentNames(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	replies := make(chan *httptest.ResponseRecorder, 2)
	start := make(chan struct{})
	for key, body := range map[string]string{"local": `{"name":"North"}`, "remote": `{"name":" NORTH "}`} {
		go func() {
			w := httptest.NewRecorder()
			req := userRequest(admin, "POST", "/environments", key, body)
			<-start
			c.handler.ServeHTTP(w, req)
			replies <- w
		}()
	}
	close(start)
	a, b := <-replies, <-replies
	if a.Code != 201 {
		a, b = b, a
	}
	if a.Code != 201 || b.Code != 409 || len(c.environments(admin, "GET", "", "", "", 200).Environments) != 1 {
		t.Fatalf("expected one creation and one conflict, got %d %d", a.Code, b.Code)
	}
}

func TestEnvironmentRejectsMalformedReplacement(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	id := c.environments(admin, "POST", "", "new", `{"name":"A","description":"preserve"}`, 201).EnvironmentID
	c.environments(admin, "PUT", id, "null", `{"name":"A","description":null}`, 400)
	c.environments(admin, "PUT", id, "missing", `{"description":"not a replacement"}`, 400)
	c.environments(admin, "PUT", id, "unknown", `{"name":"B","environmentId":"other"}`, 400)
	if got := c.environments(admin, "GET", id, "", "", 200).Environment; got.Description != "preserve" {
		t.Fatal("malformed update removed description")
	}
}

func TestEnvironmentAuditFieldChangesAndDeadline(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	const create = `{"name":"Before"}`
	first := c.environments(admin, "POST", "", "add", create, 201)
	id := first.EnvironmentID
	rename := c.environments(admin, "PUT", id, "rename", `{"name":"After"}`, 200)
	describe := c.environments(admin, "PUT", id, "describe", `{"name":"After","description":"private"}`, 200)
	db := c.environmentFixture()
	for req, expected := range map[string]string{rename.RequestID: "name", describe.RequestID: "description"} {
		var fields string
		if err := db.QueryRow("SELECT changed_fields FROM environment_audit WHERE id=?", req).Scan(&fields); err != nil || fields != expected {
			t.Fatalf("expected %s change, got %s (%v)", expected, fields, err)
		}
	}
	c.now = first.DeduplicateUntil.Add(-time.Nanosecond)
	token := c.login(replacement).Token
	for _, offset := range []time.Duration{-1, 0, 1} {
		c.now = first.DeduplicateUntil.Add(offset)
		r := c.environments(token, "POST", "", "add", create, 201)
		if !r.Replayed || r.RequestID != first.RequestID || r.EnvironmentID != id {
			t.Fatal("lost original result around deadline")
		}
	}
}
