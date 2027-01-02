package proxyapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hackycy/hackycy-cli/internal/proxyapi"
	"github.com/hackycy/hackycy-cli/internal/proxystate"
)

type console struct {
	doc           contract
	t             *testing.T
	root, initial string
	now           time.Time
	elapsed       time.Duration
	clock         sync.Mutex
	handler       http.Handler
	state         *proxystate.State
}

func newConsole(t *testing.T) *console {
	t.Helper()
	c := &console{doc: readContract(t), t: t, root: t.TempDir(), now: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)}
	c.start()
	t.Cleanup(func() { c.stop() })
	return c
}

func (c *console) start() {
	s, err := proxystate.Open(c.root, func() time.Time {
		c.clock.Lock()
		defer c.clock.Unlock()
		now := c.now
		c.now = c.now.Add(c.elapsed)
		return now
	})
	if err != nil {
		c.t.Fatal(err)
	}
	c.state = s
	if err = s.Start(true, func(password string) error { c.initial = password; return nil }); err != nil {
		c.t.Fatal(err)
	}
	c.handler = proxyapi.SameOrigin(proxyapi.Sessions(s))
}

func (c *console) current() time.Time {
	c.clock.Lock()
	defer c.clock.Unlock()
	return c.now
}

func (c *console) setNow(at time.Time) {
	c.clock.Lock()
	c.now = at
	c.clock.Unlock()
}

func (c *console) advance(d time.Duration) {
	c.clock.Lock()
	c.now = c.now.Add(d)
	c.clock.Unlock()
}

func (c *console) stop() {
	if c.state != nil {
		if err := c.state.Close(); err != nil {
			c.t.Error(err)
		}
		c.state = nil
	}
}

type response struct {
	CSRFToken string
	User      struct {
		UserID, Username             string
		IdleSeconds, LifetimeSeconds int
		IssuedAt, ExpiresAt          time.Time
		Administrator                bool
	}
	Token     string
	Status    string
	RequestID string
	Error     struct{ Code string }
}

func (c *console) call(path, token string, body any, status int) response {
	c.t.Helper()
	method := "POST"
	if body == nil {
		method = "GET"
	}
	data, err := json.Marshal(body)
	if err != nil {
		c.t.Fatal(err)
	}
	req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(string(data)))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	c.handler.ServeHTTP(w, req)
	c.doc.validate(c.t, method, path, data, w)
	var got response
	if json.Unmarshal(w.Body.Bytes(), &got) != nil || w.Code != status || got.RequestID == "" || status >= 400 && got.Error.Code == "" || w.Header().Get("Set-Cookie") != "" {
		c.t.Fatalf("%s %s: got %d (%s), want %d with JSON request ID and no cookies", method, path, w.Code, got.Error.Code, status)
	}
	return got
}

func credentials(password string) map[string]string {
	return map[string]string{"username": "admin", "password": password}
}
func (c *console) login(password string) response {
	c.t.Helper()
	got := c.call("/login", "", credentials(password), 200)
	if len(got.Token) < 20 || strings.Contains(got.Token, password) {
		c.t.Fatal("missing opaque script session")
	}
	return got
}

func TestInitialLoginRestrictsScript(t *testing.T) {
	c := newConsole(t)
	c.call("/me", "", nil, 401)
	c.call("/login", "", credentials("wrong"), 401)
	session := c.login(c.initial)
	if session.Status != "password_change_required" {
		t.Fatal("expected mandatory change at login")
	}
	if got := c.call("/me", session.Token, nil, 403); got.Error.Code != "password_change_required" {
		t.Fatal("initial password granted access")
	}
}

const replacement = "new password for session tests"

func change(current, next string) map[string]string {
	return map[string]string{"currentPassword": current, "newPassword": next}
}

func TestChangeRevokesAllSessionsAndSurvivesRestart(t *testing.T) {
	c := newConsole(t)
	one, two := c.login(c.initial), c.login(c.initial)
	c.call("/password", one.Token, change("wrong", replacement), 403)
	c.call("/password", one.Token, change(c.initial, c.initial), 422)
	c.call("/password", one.Token, change(c.initial, replacement), 200)
	if _, err := os.Stat(filepath.Join(c.root, proxystate.PasswordFile)); !os.IsNotExist(err) {
		t.Fatal("initial password file remains")
	}
	c.call("/password", one.Token, change(c.initial, "another"), 401)
	c.call("/me", two.Token, nil, 401)
	c.call("/login", "", credentials(c.initial), 401)
	current := c.login(replacement)
	c.stop()
	c.start()
	got := c.call("/me", current.Token, nil, 200)
	if got.User.UserID == "" || got.User.Username != "admin" || !got.User.Administrator {
		t.Fatal("expected current administrator")
	}
}

func (c *console) authenticated() string {
	c.t.Helper()
	c.call("/password", c.login(c.initial).Token, change(c.initial, replacement), 200)
	return c.login(replacement).Token
}

func TestSessionDeadlines(t *testing.T) {
	c := newConsole(t)
	token := c.authenticated()
	issued := c.now
	idle := issued.Add(2 * time.Hour)
	c.now = idle.Add(-time.Nanosecond)
	got := c.call("/me", token, nil, 200).User
	if got.IdleSeconds != 7200 || got.LifetimeSeconds != 86400 || !got.ExpiresAt.Equal(idle) || !got.IssuedAt.Equal(issued) {
		t.Fatal("poll changed expiry or missing session limits")
	}
	c.now = idle
	c.call("/me", token, nil, 401)
	c.now = idle.Add(time.Nanosecond)
	c.call("/activity", token, struct{}{}, 401)
}

func TestActivityCannotExtendAbsoluteDeadline(t *testing.T) {
	c := newConsole(t)
	c.call("/activity", c.login(c.initial).Token, struct{}{}, 403)
	token := c.authenticated()
	limit := c.now.Add(24 * time.Hour)
	for range 23 {
		c.now = c.now.Add(time.Hour)
		c.call("/activity", token, struct{}{}, 200)
	}
	c.now = limit.Add(-time.Nanosecond)
	if got := c.call("/activity", token, struct{}{}, 200); !got.User.ExpiresAt.Equal(limit) {
		t.Fatal("renewal exceeded maximum lifetime")
	}
	c.now = limit
	c.call("/activity", token, struct{}{}, 401)
	c.now = limit.Add(time.Nanosecond)
	c.call("/me", token, nil, 401)
}

func TestLogoutScopesAndTemporaryPassword(t *testing.T) {
	c := newConsole(t)
	first := c.login(c.initial)
	c.call("/logout", first.Token, map[string]string{"scope": "current"}, 200)
	c.call("/me", first.Token, nil, 401)
	one, two := c.authenticated(), c.login(replacement).Token
	c.call("/logout", one, map[string]string{"scope": "current"}, 200)
	c.call("/me", one, nil, 401)
	c.call("/me", two, nil, 200)
	three := c.login(replacement).Token
	c.call("/logout", two, map[string]string{"scope": "all"}, 200)
	c.call("/me", two, nil, 401)
	c.call("/me", three, nil, 401)
	previous := c.login(replacement).Token
	c.stop()
	var temp string
	if err := proxystate.ResetAdministrator(c.root, time.Now, "admin", true, func(password string) error { temp = password; return nil }); err != nil {
		t.Fatal(err)
	}
	c.start()
	c.call("/me", previous, nil, 401)
	session := c.login(temp)
	c.call("/me", session.Token, nil, 403)
	c.call("/password", session.Token, change(temp, "after reset"), 200)
	c.call("/me", c.login("after reset").Token, nil, 200)
}

type browser struct {
	*console
	origin string
	cookie *http.Cookie
	csrf   string
}

func (b *browser) visit(path string, body any, status int) response {
	b.t.Helper()
	method := "POST"
	if body == nil {
		method = "GET"
	}
	data, err := json.Marshal(body)
	if err != nil {
		b.t.Fatal(err)
	}
	req := httptest.NewRequest(method, b.origin+"/api/v1"+path, strings.NewReader(string(data)))
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", b.origin)
		req.Header.Set("X-CSRF-Token", b.csrf)
	}
	if b.cookie != nil {
		req.AddCookie(b.cookie)
	}
	w := httptest.NewRecorder()
	b.handler.ServeHTTP(w, req)
	b.doc.validate(b.t, method, path, data, w)
	var got response
	if json.Unmarshal(w.Body.Bytes(), &got) != nil || w.Code != status || got.RequestID == "" || got.Token != "" {
		b.t.Fatalf("%s %s: got %d (%s), want %d without a bearer token", method, path, w.Code, got.Error.Code, status)
	}
	for _, cookie := range w.Result().Cookies() {
		if !cookie.HttpOnly || cookie.Secure != strings.HasPrefix(b.origin, "https:") || cookie.SameSite != http.SameSiteStrictMode || cookie.Domain != "" {
			b.t.Fatal("unprotected cookie")
		}
		b.cookie = cookie
	}
	if got.CSRFToken != "" {
		b.csrf = got.CSRFToken
	}
	return got
}

func TestBrowserSessionBinding(t *testing.T) {
	c := newConsole(t)
	b := browser{console: c, origin: "https://console.example"}
	other := browser{console: c, origin: "http://console.example"}
	c.call("/session", "", nil, 403)
	if got := b.visit("/session", nil, 200); got.Status == "" {
		t.Fatal("missing session status")
	}
	other.visit("/session", nil, 200)
	if b.cookie == nil || b.csrf == "" || b.csrf == other.csrf {
		t.Fatal("missing individual browser credentials")
	}
	before, csrf := b.cookie, b.csrf
	for _, bad := range []string{"", other.csrf} {
		b.csrf = bad
		b.visit("/login", credentials(c.initial), 403)
	}
	b.csrf = csrf
	b.visit("/login", credentials(c.initial), 200)
	if b.cookie.Value == before.Value || b.csrf == csrf {
		t.Fatal("login did not rotate cookie and CSRF")
	}
	b.visit("/me", nil, 403)
	c.call("/me", b.cookie.Value, nil, 401)
	script := c.login(c.initial)
	b.csrf = csrf
	b.visit("/password", change(c.initial, replacement), 403)
	if got := b.visit("/session", nil, 200); got.Status == "" {
		t.Fatal("missing session status")
	}
	b.visit("/password", change(c.initial, replacement), 200)
	c.call("/me", script.Token, nil, 401)
	if b.cookie.MaxAge >= 0 {
		t.Fatal("password change did not expire cookie")
	}
	b.cookie = nil
	if got := b.visit("/session", nil, 200); got.Status == "" {
		t.Fatal("missing session status")
	}
	b.visit("/login", credentials(replacement), 200)
	b.visit("/me", nil, 200)
	b.visit("/activity", struct{}{}, 200)
	b.csrf = other.csrf
	b.visit("/logout", map[string]string{"scope": "current"}, 403)
	if got := b.visit("/session", nil, 200); got.Status == "" {
		t.Fatal("missing session status")
	}
	b.visit("/logout", map[string]string{"scope": "all"}, 200)
	b.visit("/me", nil, 401)
}

func TestSessionRequestValidation(t *testing.T) {
	c := newConsole(t)
	token := c.authenticated()
	for _, tc := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", "/logout", "", 405},
		{"POST", "/me", "{}", 405},
		{"POST", "/activity", "null", 400},
		{"POST", "/activity", "{} {}", 400},
		{"POST", "/logout", `{"scope":"current","scope":"all"}`, 400},
		{"POST", "/logout", `{"scope":"all","userId":"someone-else"}`, 400},
		{"POST", "/logout", `{"scope":"unknown"}`, 400},
	} {
		req := httptest.NewRequest(tc.method, "/api/v1"+tc.path, strings.NewReader(tc.body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c.handler.ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Fatalf("%s %s: got %d want %d", tc.method, tc.path, w.Code, tc.status)
		}
	}
	c.call("/me", token, nil, 200)
}

func TestPasswordChangeRechecksExpiry(t *testing.T) {
	c := newConsole(t)
	token := c.login(c.initial).Token
	c.now = c.now.Add(2*time.Hour - time.Millisecond)
	c.elapsed = time.Millisecond
	c.call("/password", token, change(c.initial, replacement), 401)
	c.login(c.initial)
}

func TestScriptFetchWithoutBrowserCredentials(t *testing.T) {
	c := newConsole(t)
	body, _ := json.Marshal(credentials(c.initial))
	req := httptest.NewRequest("POST", "/api/v1/login", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	// Node's built-in fetch supplies this even outside a browser.
	req.Header.Set("Sec-Fetch-Mode", "cors")
	w := httptest.NewRecorder()
	c.handler.ServeHTTP(w, req)
	var got response
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &got) != nil || got.Token == "" || w.Header().Get("Set-Cookie") != "" {
		t.Fatalf("expected script login, got %d", w.Code)
	}
}

func TestSessionDenialsPrecedeFieldErrors(t *testing.T) {
	c := newConsole(t)
	c.call("/password", "", struct{}{}, 401)
	c.call("/logout", "expired", map[string]string{"extra": "field"}, 401)
	token := c.login(c.initial).Token
	c.call("/activity", token, map[string]string{"extra": "field"}, 403)
	c.call("/logout", token, map[string]string{"extra": "field"}, 400)
}
