package proxyapi_test

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type account struct {
	UserID, Username                               string
	Administrator, Enabled, PasswordChangeRequired bool
}

type userResponse struct {
	RequestID, UserID, TemporaryPassword string
	DeduplicateUntil                     time.Time
	Users                                []account
	Replayed, Changed                    bool
	Error                                struct {
		Code    string
		Details struct{ Field string }
	}
}

func (c *console) users(token, method, path, key, body string, status int) userResponse {
	c.t.Helper()
	req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	w := httptest.NewRecorder()
	c.handler.ServeHTTP(w, req)
	var got userResponse
	if json.Unmarshal(w.Body.Bytes(), &got) != nil || w.Code != status || got.RequestID == "" || w.Header().Get("Cache-Control") != "no-store" {
		c.t.Fatalf("%s %s: got %d (%s), want %d with request ID and no-store", method, path, w.Code, got.Error.Code, status)
	}
	if method == "DELETE" {
		path = "/users/{userId}"
	} else if strings.HasPrefix(path, "/users/") {
		path = "/users/{userId}/{action}"
	}
	c.doc.validate(c.t, method, path, []byte(body), w)
	return got
}

func TestUserDirectoryRequiresAdministrator(t *testing.T) {
	c := newConsole(t)
	c.users("", "GET", "/users", "", "", 401)
	c.users(c.login(c.initial).Token, "GET", "/users", "", "", 403)
	admin := c.authenticated()
	got := c.users(admin, "GET", "/users", "", "", 200)
	id := c.call("/me", admin, nil, 200).User.UserID
	if len(got.Users) != 1 || got.Users[0] != (account{UserID: id, Username: "admin", Administrator: true, Enabled: true}) {
		t.Fatal("expected the active administrator without credentials")
	}
}

func (c *console) signIn(name, password string, status int) response {
	c.t.Helper()
	return c.call("/login", "", map[string]string{"username": name, "password": password}, status)
}

func TestCreateUserDeliversOnlyOnce(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	const body = `{"username":"lee"}`
	create := func(key, content string, status int) userResponse {
		t.Helper()
		return c.users(admin, "POST", "/users", key, content, status)
	}
	create("", body, 400)
	create("invalid", `{"username":" "}`, 422)
	create("overreach", `{"username":"lee","administrator":true}`, 400)
	first := create("new", body, 201)
	if first.UserID == "" || len(first.TemporaryPassword) < 20 || first.DeduplicateUntil.Before(c.now.Add(24*time.Hour)) || first.Replayed || !first.Changed {
		t.Fatal("missing one-time delivery or receipt")
	}
	c.stop()
	c.start()
	replay := create("new", `{ "username" : "lee" }`, 201)
	if !replay.Replayed || replay.RequestID != first.RequestID || replay.UserID != first.UserID || replay.TemporaryPassword != "" || !first.DeduplicateUntil.Equal(replay.DeduplicateUntil) {
		t.Fatal("replay exposed credential or lost original result")
	}
	create("new", `{"username":"different"}`, 409)
	create("duplicate", body, 409)
	users := c.users(admin, "GET", "/users", "", "", 200).Users
	if len(users) != 2 || users[1] != (account{UserID: first.UserID, Username: "lee", Enabled: true, PasswordChangeRequired: true}) {
		t.Fatal("expected a new, restricted account")
	}
	limited := c.signIn("lee", first.TemporaryPassword, 200)
	if limited.Status != "password_change_required" {
		t.Fatal("temporary password granted access")
	}
	c.users(limited.Token, "POST", "/users", "new", body, 403)
	c.call("/password", limited.Token, change(first.TemporaryPassword, replacement), 200)
	ordinary := c.signIn("lee", replacement, 200)
	c.users(ordinary.Token, "GET", "/users", "", "", 403)
	c.users(ordinary.Token, "POST", "/users", "new", "{}", 403)
	c.users("", "POST", "/users", "", "{}", 401)
}

func (c *console) newLee(admin string) (string, string) {
	c.t.Helper()
	guest := c.users(admin, "POST", "/users", "create", `{"username":"lee"}`, 201)
	limited := c.signIn("lee", guest.TemporaryPassword, 200)
	c.call("/password", limited.Token, change(guest.TemporaryPassword, replacement), 200)
	return guest.UserID, c.signIn("lee", replacement, 200).Token
}

func TestResetPasswordInvalidatesEverySessionOnce(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	id, token := c.newLee(admin)
	b := browser{console: c, origin: "https://console.example"}
	b.visit("/session", nil, 200)
	b.visit("/login", map[string]string{"username": "lee", "password": replacement}, 200)
	reset := "/users/" + id + "/reset-password"
	c.users(token, "POST", reset, "reset", "{}", 403)
	c.users(admin, "POST", "/users/unknown/reset-password", "missing", "{}", 404)
	first := c.users(admin, "POST", reset, "reset", "{}", 200)
	if first.UserID != id || first.TemporaryPassword == "" {
		t.Fatal("missing temporary password")
	}
	b.visit("/me", nil, 401)
	c.call("/me", token, nil, 401)
	c.signIn("lee", replacement, 401)
	session := c.signIn("lee", first.TemporaryPassword, 200)
	if session.Status != "password_change_required" {
		t.Fatal("reset granted access")
	}
	replay := c.users(admin, "POST", reset, "reset", "{}", 200)
	if replay.RequestID != first.RequestID || replay.TemporaryPassword != "" || !replay.Replayed {
		t.Fatal("reset repeated")
	}
	c.call("/password", session.Token, change(first.TemporaryPassword, replacement), 200)
}

func (c *console) action(token, id, action, key string, status int) userResponse {
	c.t.Helper()
	if action == "delete" {
		return c.users(token, "DELETE", "/users/"+id, key, "", status)
	}
	return c.users(token, "POST", "/users/"+id+"/"+action, key, "{}", status)
}

func TestUserAccessChanges(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	id, token := c.newLee(admin)
	for _, step := range []struct {
		action                 string
		enabled, administrator bool
	}{
		{"grant-administrator", true, true}, {"revoke-administrator", true, false}, {"force-logout", true, false}, {"disable", false, false},
	} {
		other := c.signIn("lee", replacement, 200)
		got := c.action(admin, id, step.action, step.action, 200)
		if got.UserID != id || !got.Changed || got.TemporaryPassword != "" {
			t.Fatalf("wrong result for %s", step.action)
		}
		c.call("/me", token, nil, 401)
		c.call("/me", other.Token, nil, 401)
		if !step.enabled {
			c.signIn("lee", replacement, 401)
			c.action(admin, id, "enable", "enable", 200)
		}
		token = c.signIn("lee", replacement, 200).Token
		if c.call("/me", token, nil, 200).User.Administrator != step.administrator {
			t.Fatal("login did not see new permissions")
		}
		if step.administrator {
			if c.action(admin, id, step.action, "already-admin", 200).Changed {
				t.Fatal("grant should have no effect")
			}
			c.users(token, "GET", "/users", "", "", 200)
		} else {
			c.users(token, "GET", "/users", "", "", 403)
		}
		replay := c.action(admin, id, step.action, step.action, 200)
		if !replay.Replayed {
			t.Fatal("missing receipt")
		}
		c.call("/me", token, nil, 200)
	}
	c.action(admin, id, "delete", "delete", 200)
	c.call("/me", token, nil, 401)
	c.signIn("lee", replacement, 401)
	next := c.users(admin, "POST", "/users", "new-lee", `{"username":"lee"}`, 201)
	if next.UserID == id || c.action(admin, id, "delete", "delete", 200).UserID != id {
		t.Fatal("recreated username reused ID or history")
	}
	c.action(admin, id, "grant-administrator", "old-target", 404)
	c.action(admin, next.UserID, "disable", "delete", 409)
	c.signIn("lee", next.TemporaryPassword, 200)
}

func TestConcurrentChangesPreserveLastAdministrator(t *testing.T) {
	for _, action := range []string{"disable", "delete", "revoke-administrator", "reset-password"} {
		t.Run(action, func(t *testing.T) {
			c := newConsole(t)
			admin := c.authenticated()
			original := c.call("/me", admin, nil, 200).User.UserID
			guest := c.users(admin, "POST", "/users", "create", `{"username":"lee"}`, 201)
			c.action(admin, guest.UserID, "grant-administrator", "grant", 200)
			refused := c.action(admin, original, action, "before", 409)
			if refused.Error.Code != "last_administrator" {
				t.Fatal("must retain an administrator able to manage users")
			}
			limited := c.signIn("lee", guest.TemporaryPassword, 200)
			c.call("/password", limited.Token, change(guest.TemporaryPassword, replacement), 200)
			lee := c.signIn("lee", replacement, 200).Token
			if c.action(admin, original, action, "before", 409).RequestID != refused.RequestID {
				t.Fatal("replayed refusal was reconsidered")
			}

			start := make(chan struct{})
			type attempt struct {
				token, id string
				code      int
				body      userResponse
			}
			both := make(chan attempt, 2)
			for _, a := range []attempt{{token: admin, id: original}, {token: lee, id: guest.UserID}} {
				go func() {
					path, method, body := "/users/"+a.id+"/"+action, "POST", "{}"
					if action == "delete" {
						method, path, body = "DELETE", "/users/"+a.id, ""
					}
					req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
					req.Header.Set("Authorization", "Bearer "+a.token)
					req.Header.Set("Content-Type", "application/json")
					req.Header.Set("Idempotency-Key", "concurrent")
					w := httptest.NewRecorder()
					<-start
					c.handler.ServeHTTP(w, req)
					a.code = w.Code
					_ = json.Unmarshal(w.Body.Bytes(), &a.body)
					both <- a
				}()
			}
			close(start)
			winner, survivor := <-both, <-both
			if winner.code != 200 {
				winner, survivor = survivor, winner
			}
			if winner.code != 200 || survivor.code != 409 || survivor.body.Error.Code != "last_administrator" {
				t.Fatalf("expected one removal and one refusal, got %d and %d", winner.code, survivor.code)
			}
			c.call("/me", winner.token, nil, 401)
			c.stop()
			c.start()
			users := c.users(survivor.token, "GET", "/users", "", "", 200).Users
			var available []string
			for _, u := range users {
				if u.Enabled && u.Administrator && !u.PasswordChangeRequired {
					available = append(available, u.UserID)
				}
			}
			if len(available) != 1 || available[0] != survivor.id {
				t.Fatal("wrong surviving administrator")
			}
		})
	}
}

func TestConcurrentCreationAndDeadlineReplay(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	const body = `{"username":"ivy"}`
	replies := make(chan *httptest.ResponseRecorder, 2)
	start := make(chan struct{})
	for range 2 {
		go func() {
			req := httptest.NewRequest("POST", "/api/v1/users", strings.NewReader(body))
			req.Header.Set("Authorization", "Bearer "+admin)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", "once")
			w := httptest.NewRecorder()
			<-start
			c.handler.ServeHTTP(w, req)
			replies <- w
		}()
	}
	close(start)
	var first userResponse
	var delivered int
	for range 2 {
		w := <-replies
		c.doc.validate(t, "POST", "/users", []byte(body), w)
		var r userResponse
		if w.Code != 201 || json.Unmarshal(w.Body.Bytes(), &r) != nil || first.RequestID != "" && (first.RequestID != r.RequestID || first.UserID != r.UserID) {
			t.Fatal("concurrent copy did not return original creation")
		}
		if r.TemporaryPassword != "" {
			delivered++
		}
		first = r
	}
	if delivered != 1 {
		t.Fatal("concurrent delivery count must be one")
	}
	c.now = first.DeduplicateUntil.Add(-time.Nanosecond)
	token := c.login(replacement).Token
	for _, offset := range []time.Duration{-1, 0, 1} {
		c.now = first.DeduplicateUntil.Add(offset)
		result := c.users(token, "POST", "/users", "once", body, 201)
		if !result.Replayed || result.TemporaryPassword != "" || result.UserID != first.UserID {
			t.Fatal("repeated delivery at deduplication boundary")
		}
	}
}

func TestInvalidUsernameReportsOnlySafeFieldLocation(t *testing.T) {
	c := newConsole(t)
	token := c.authenticated()
	invalid := c.users(token, "POST", "/users", "invalid", `{"username":" sensitive-input "}`, 422)
	if invalid.Error.Details.Field != "username" || invalid.Error.Code != "invalid_username" {
		t.Fatal("missing safe input location")
	}
}
