package proxyapi_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

var errStreamTimeout = errors.New("stream timeout")

type sseEvent struct {
	ID, Type, Data string
}

func (event sseEvent) payload(t *testing.T) map[string]any {
	t.Helper()
	var payload map[string]any
	if err := json.Unmarshal([]byte(event.Data), &payload); err != nil {
		t.Fatalf("event data is not JSON: %q", event.Data)
	}
	return payload
}

type liveStream struct {
	events chan sseEvent
	done   chan error
	body   io.ReadCloser
	cancel context.CancelFunc
	once   sync.Once
}

func readSSE(reader *bufio.Reader) (sseEvent, error) {
	var event sseEvent
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return event, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			if event.ID == "" && event.Type == "" && event.Data == "" {
				continue
			}
			return event, nil
		}
		field, value, _ := strings.Cut(line, ":")
		value = strings.TrimPrefix(value, " ")
		switch field {
		case "id":
			event.ID = value
		case "event":
			event.Type = value
		case "data":
			event.Data = value
		}
	}
}

func openStreamURL(t *testing.T, url string, headers map[string]string) (*http.Response, *liveStream) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	resp, err := client.Do(req)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	stream := &liveStream{events: make(chan sseEvent), done: make(chan error, 1), body: resp.Body, cancel: cancel}
	t.Cleanup(func() { stream.close() })
	if resp.StatusCode != http.StatusOK {
		return resp, stream
	}
	go func() {
		reader := bufio.NewReader(resp.Body)
		for {
			event, err := readSSE(reader)
			if err != nil {
				stream.done <- err
				return
			}
			select {
			case stream.events <- event:
			case <-ctx.Done():
				return
			}
		}
	}()
	return resp, stream
}

func (stream *liveStream) close() {
	stream.once.Do(func() {
		stream.cancel()
		_ = stream.body.Close()
	})
}

func (stream *liveStream) next(wait time.Duration) (sseEvent, error) {
	select {
	case event := <-stream.events:
		return event, nil
	case err := <-stream.done:
		return sseEvent{}, err
	case <-time.After(wait):
		return sseEvent{}, errStreamTimeout
	}
}

func (stream *liveStream) expectEvent(t *testing.T) sseEvent {
	t.Helper()
	event, err := stream.next(3 * time.Second)
	if err != nil {
		t.Fatalf("expected event: %v", err)
	}
	return event
}

func (stream *liveStream) expectEnd(t *testing.T) {
	t.Helper()
	event, err := stream.next(3 * time.Second)
	if err == nil {
		t.Fatalf("expected stream end, got event %#v", event)
	}
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected stream EOF, got %v", err)
	}
}

func (stream *liveStream) expectNothing(t *testing.T) {
	t.Helper()
	event, err := stream.next(200 * time.Millisecond)
	if err == nil {
		t.Fatalf("unexpected event %#v", event)
	}
	if !errors.Is(err, errStreamTimeout) {
		t.Fatalf("stream ended unexpectedly: %v", err)
	}
}

func (c *console) openStream(url, token string) *liveStream {
	c.t.Helper()
	headers := map[string]string{}
	if token != "" {
		headers["Authorization"] = "Bearer " + token
	}
	resp, stream := openStreamURL(c.t, url, headers)
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		c.t.Fatalf("GET %s: got %d %q", url, resp.StatusCode, body)
	}
	assertEventHeaders(c.t, resp)
	return stream
}

func assertEventHeaders(t *testing.T, resp *http.Response) {
	t.Helper()
	if resp.Header.Get("Content-Type") != "text/event-stream; charset=utf-8" ||
		resp.Header.Get("Cache-Control") != "no-store" ||
		resp.Header.Get("Content-Security-Policy") != "default-src 'none'; frame-ancestors 'none'" ||
		resp.Header.Get("Referrer-Policy") != "no-referrer" ||
		resp.Header.Get("X-Content-Type-Options") != "nosniff" ||
		resp.Header.Get("X-Accel-Buffering") != "no" {
		t.Fatalf("event headers = %v", resp.Header)
	}
}

func (c *console) eventServer() *httptest.Server {
	c.t.Helper()
	server := httptest.NewServer(c.handler)
	c.t.Cleanup(server.Close)
	return server
}

func (c *console) getJSON(server *httptest.Server, path, token string, want int) map[string]any {
	c.t.Helper()
	req, err := http.NewRequest("GET", server.URL+"/api/v1"+path, nil)
	if err != nil {
		c.t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result map[string]any
	if json.Unmarshal(body, &result) != nil || resp.StatusCode != want {
		c.t.Fatalf("GET %s: got %d %q, want %d", path, resp.StatusCode, body, want)
	}
	return result
}

func TestEventStreamAccessAndFraming(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	leeID, lee := c.newMember(admin, "lee")
	alpha := c.environments(admin, "POST", "", "add-alpha", `{"name":"Alpha"}`, 201).EnvironmentID
	beta := c.environments(admin, "POST", "", "add-beta", `{"name":"Beta"}`, 201).EnvironmentID
	c.members(admin, alpha, "PUT", "lee-alpha", `{"username":"lee","role":"viewer"}`, 200)
	server := c.eventServer()

	// Unauthenticated and malformed requests stay JSON problems, never streams.
	for _, path := range []string{"/me/events", "/environments/" + alpha + "/events"} {
		resp, stream := openStreamURL(t, server.URL+"/api/v1"+path, map[string]string{})
		body, _ := io.ReadAll(resp.Body)
		stream.close()
		var problem response
		if resp.StatusCode != http.StatusUnauthorized || resp.Header.Get("Content-Type") != "application/json" ||
			json.Unmarshal(body, &problem) != nil || problem.Error.Code != "unauthorized" || problem.RequestID == "" {
			t.Fatalf("GET %s without session: %d %v %q", path, resp.StatusCode, resp.Header, body)
		}
	}
	for _, path := range []string{"/me/events", "/environments/" + alpha + "/events"} {
		req, _ := http.NewRequest("POST", server.URL+"/api/v1"+path, nil)
		req.Header.Set("Authorization", "Bearer "+admin)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusMethodNotAllowed || resp.Header.Get("Allow") != "GET" || !strings.Contains(string(body), "method_not_allowed") {
			t.Fatalf("POST %s: %d %v %q", path, resp.StatusCode, resp.Header, body)
		}
	}

	// A temporary password session cannot subscribe.
	guest := c.users(admin, "POST", "/users", "temp", `{"username":"temp"}`, 201)
	limited := c.signIn("temp", guest.TemporaryPassword, 200)
	resp, stream := openStreamURL(t, server.URL+"/api/v1/me/events", map[string]string{"Authorization": "Bearer " + limited.Token})
	body, _ := io.ReadAll(resp.Body)
	stream.close()
	if resp.StatusCode != http.StatusForbidden || !strings.Contains(string(body), "password_change_required") {
		t.Fatalf("temporary password subscribed: %d %q", resp.StatusCode, body)
	}

	// Invisible environments return 404 before disclosing anything.
	resp, stream = openStreamURL(t, server.URL+"/api/v1/environments/"+beta+"/events", map[string]string{"Authorization": "Bearer " + lee})
	body, _ = io.ReadAll(resp.Body)
	stream.close()
	if resp.StatusCode != http.StatusNotFound || !strings.Contains(string(body), "environment_not_found") {
		t.Fatalf("invisible environment stream: %d %q", resp.StatusCode, body)
	}

	// Script bearer and same-origin browser cookie both subscribe; cross-site
	// browser requests are rejected before authentication.
	leeStream := c.openStream(server.URL+"/api/v1/me/events", lee)
	alphaStream := c.openStream(server.URL+"/api/v1/environments/"+alpha+"/events", lee)
	adminStream := c.openStream(server.URL+"/api/v1/environments/"+alpha+"/events", admin)
	b := browser{console: c, origin: "https://console.example"}
	b.visit("/session", nil, 200)
	b.visit("/login", credentials(replacement), 200)
	_, cookieStream := openStreamURL(t, server.URL+"/api/v1/me/events", map[string]string{"Cookie": "ycy_proxy_session=" + b.cookie.Value, "Sec-Fetch-Site": "same-origin"})
	if cookieStream.body == nil {
		t.Fatal("missing browser stream")
	}
	cookieStream.close()
	resp, stream = openStreamURL(t, server.URL+"/api/v1/me/events", map[string]string{"Cookie": "ycy_proxy_session=" + b.cookie.Value, "Sec-Fetch-Site": "cross-site"})
	body, _ = io.ReadAll(resp.Body)
	stream.close()
	if resp.StatusCode != http.StatusForbidden || !strings.Contains(string(body), "origin_forbidden") {
		t.Fatalf("cross-site stream: %d %q", resp.StatusCode, body)
	}

	// A role change emits one members event to environment administrators and
	// one environment event to the affected user. Viewers and editors do not
	// receive member events, and payloads contain only the stable identifiers
	// allowed by the contract.
	c.members(admin, alpha, "PUT", "lee-editor", `{"username":"lee","role":"editor"}`, 200)
	global := leeStream.expectEvent(t)
	payload := global.payload(t)
	if global.ID == "" || global.Type != "environment" || payload["eventId"] != global.ID || payload["type"] != "environment" ||
		payload["environmentId"] != alpha || len(payload) != 3 {
		t.Fatalf("unexpected global event: %#v %v", global, payload)
	}
	environmentEvent := adminStream.expectEvent(t)
	environmentPayload := environmentEvent.payload(t)
	if environmentEvent.ID == "" || environmentEvent.Type != "members" ||
		environmentPayload["eventId"] != environmentEvent.ID || environmentPayload["type"] != "members" ||
		environmentPayload["environmentId"] != alpha || environmentPayload["relatedId"] != leeID || len(environmentPayload) != 4 {
		t.Fatalf("unexpected environment event: %#v %v", environmentEvent, environmentPayload)
	}
	if strings.Contains(global.Data, "lee") || strings.Contains(global.Data, "Alpha") {
		t.Fatal("event disclosed a username or environment name")
	}
	alphaStream.expectNothing(t)

	// An unchanged role and a replayed request emit no notifications.
	c.members(admin, alpha, "PUT", "lee-editor-again", `{"username":"lee","role":"editor"}`, 200)
	leeStream.expectNothing(t)
	alphaStream.expectNothing(t)
	adminStream.expectNothing(t)
}

func TestEventStreamContractShape(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	_, lee := c.newMember(admin, "lee")
	alpha := c.environments(admin, "POST", "", "add-alpha", `{"name":"Alpha"}`, 201).EnvironmentID
	c.members(admin, alpha, "PUT", "lee-viewer", `{"username":"lee","role":"viewer"}`, 200)
	server := c.eventServer()
	stream := c.openStream(server.URL+"/api/v1/environments/"+alpha+"/events", admin)
	global := c.openStream(server.URL+"/api/v1/me/events", lee)
	c.members(admin, alpha, "PUT", "lee-editor", `{"username":"lee","role":"editor"}`, 200)
	event := stream.expectEvent(t)
	c.doc.validateEvent(t, "/environments/{envId}/events", event.Data)
	c.doc.validateEvent(t, "/me/events", global.expectEvent(t).Data)
}

func TestEventStreamAccessLossAndIsolation(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	leeID, lee := c.newMember(admin, "lee")
	alpha := c.environments(admin, "POST", "", "add-alpha", `{"name":"Alpha"}`, 201).EnvironmentID
	beta := c.environments(admin, "POST", "", "add-beta", `{"name":"Beta"}`, 201).EnvironmentID
	c.members(admin, alpha, "PUT", "lee-alpha-admin", `{"username":"lee","role":"administrator"}`, 200)
	c.members(admin, beta, "PUT", "lee-beta-viewer", `{"username":"lee","role":"viewer"}`, 200)
	server := c.eventServer()
	global := c.openStream(server.URL+"/api/v1/me/events", lee)
	alphaStream := c.openStream(server.URL+"/api/v1/environments/"+alpha+"/events", lee)
	betaStream := c.openStream(server.URL+"/api/v1/environments/"+beta+"/events", lee)
	adminStream := c.openStream(server.URL+"/api/v1/environments/"+alpha+"/events", admin)

	// Downgrading to editor keeps the environment subscription open but stops
	// member events for the downgraded user; the affected user learns about
	// the role change on the global stream and other environments stay silent.
	c.members(admin, alpha, "PUT", "lee-alpha-editor", `{"username":"lee","role":"editor"}`, 200)
	envEvent := adminStream.expectEvent(t)
	envPayload := envEvent.payload(t)
	if envEvent.Type != "members" || envPayload["environmentId"] != alpha || envPayload["relatedId"] != leeID {
		t.Fatalf("unexpected downgrade event: %#v %v", envEvent, envPayload)
	}
	globalEvent := global.expectEvent(t)
	if globalEvent.Type != "environment" || globalEvent.payload(t)["environmentId"] != alpha {
		t.Fatalf("unexpected global downgrade event: %#v", globalEvent)
	}
	alphaStream.expectNothing(t)
	betaStream.expectNothing(t)
	if got := c.environments(lee, "GET", alpha, "", "", 200).Environment.Role; got != "editor" {
		t.Fatalf("script did not see immediate role change: %s", got)
	}

	// Losing access ends only that environment's stream. The global stream
	// learns that visibility changed without receiving the now-hidden ID.
	c.members(admin, alpha, "DELETE", "lee-alpha-remove", `{"username":"lee"}`, 200)
	removed := global.expectEvent(t)
	removedPayload := removed.payload(t)
	if removed.Type != "environment" || removedPayload["type"] != "environment" || len(removedPayload) != 2 {
		t.Fatalf("revocation event disclosed hidden identifiers: %#v %v", removed, removedPayload)
	}
	alphaStream.expectEnd(t)
	c.getJSON(server, "/environments/"+alpha, lee, 404)
	c.getJSON(server, "/environments/"+beta, lee, 200)

	// The other authorized environment remains subscribed and reflects updates.
	c.environments(admin, "PUT", beta, "rename-beta", `{"name":"Beta2","description":"updated"}`, 200)
	betaEvent := betaStream.expectEvent(t)
	betaPayload := betaEvent.payload(t)
	if betaEvent.Type != "environment" || betaPayload["environmentId"] != beta || len(betaPayload) != 3 {
		t.Fatalf("unexpected rename event: %#v %v", betaEvent, betaPayload)
	}
	renamedGlobal := global.expectEvent(t)
	if renamedGlobal.Type != "environment" || renamedGlobal.payload(t)["environmentId"] != beta {
		t.Fatalf("unexpected global rename event: %#v", renamedGlobal)
	}

	// An environment that lee cannot see never notifies them.
	c.environments(admin, "POST", "", "create-gamma", `{"name":"Gamma"}`, 201)
	global.expectNothing(t)
}

func TestEventStreamSessionRevocation(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	leeID, lee := c.newMember(admin, "lee")
	alpha := c.environments(admin, "POST", "", "add-alpha", `{"name":"Alpha"}`, 201).EnvironmentID
	c.members(admin, alpha, "PUT", "lee-viewer", `{"username":"lee","role":"viewer"}`, 200)
	server := c.eventServer()
	global := c.openStream(server.URL+"/api/v1/me/events", lee)
	environment := c.openStream(server.URL+"/api/v1/environments/"+alpha+"/events", lee)

	// A forced logout emits a session event, then closes every stream.
	c.action(admin, leeID, "force-logout", "lee-force-logout", 200)
	session := global.expectEvent(t)
	payload := session.payload(t)
	if session.Type != "session" || payload["eventId"] != session.ID || payload["type"] != "session" || len(payload) != 2 {
		t.Fatalf("unexpected session event: %#v %v", session, payload)
	}
	global.expectEnd(t)
	environment.expectEnd(t)
	c.getJSON(server, "/me", lee, 401)

	// A fresh login subscribes again; logging out of the current session ends it.
	fresh := c.signIn("lee", replacement, 200).Token
	again := c.openStream(server.URL+"/api/v1/me/events", fresh)
	c.call("/logout", fresh, map[string]string{"scope": "current"}, 200)
	if ended := again.expectEvent(t); ended.Type != "session" {
		t.Fatalf("logout event = %#v", ended)
	}
	again.expectEnd(t)
	c.getJSON(server, "/me", fresh, 401)
}

func TestEventStreamDoesNotExtendSessionDeadlines(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	_, lee := c.newMember(admin, "lee")
	alpha := c.environments(admin, "POST", "", "add-alpha", `{"name":"Alpha"}`, 201).EnvironmentID
	c.members(admin, alpha, "PUT", "lee-viewer", `{"username":"lee","role":"viewer"}`, 200)
	issued := c.current()
	idle := issued.Add(2 * time.Hour)
	server := c.eventServer()
	global := c.openStream(server.URL+"/api/v1/me/events", lee)
	environment := c.openStream(server.URL+"/api/v1/environments/"+alpha+"/events", lee)
	for range 5 {
		c.advance(time.Minute)
		c.call("/activity", admin, struct{}{}, 200)
		c.getJSON(server, "/me", lee, 200)
		c.getJSON(server, "/environments", lee, 200)
		c.getJSON(server, "/environments/"+alpha, lee, 200)
		reconnected := c.openStream(server.URL+"/api/v1/me/events", lee)
		reconnected.close()
	}
	c.setNow(idle.Add(-time.Nanosecond))
	expiry := c.getJSON(server, "/me", lee, 200)["user"].(map[string]any)["expiresAt"]
	if parsed, err := time.Parse(time.RFC3339Nano, expiry.(string)); err != nil || !parsed.Equal(idle) {
		t.Fatalf("background queries or subscriptions extended idle expiry: %v %v", expiry, err)
	}
	recent := c.openStream(server.URL+"/api/v1/me/events", lee)
	c.setNow(idle)
	// Any state change revalidates open streams; the expired session ends with
	// a session event instead of being renewed.
	c.environments(admin, "PUT", alpha, "rename-canary", `{"name":"Alpha2","description":""}`, 200)
	for _, stream := range []*liveStream{global, recent} {
		if event := stream.expectEvent(t); event.Type != "session" {
			t.Fatalf("expired stream event = %#v", event)
		}
		stream.expectEnd(t)
	}
	environment.expectEnd(t)
	c.getJSON(server, "/me", lee, 401)
}

func TestEventStreamRespectsAbsoluteDeadline(t *testing.T) {
	c := newConsole(t)
	token := c.authenticated()
	limit := c.current().Add(24 * time.Hour)
	for range 23 {
		c.advance(time.Hour)
		c.call("/activity", token, struct{}{}, 200)
	}
	server := c.eventServer()
	c.setNow(limit.Add(-time.Nanosecond))
	c.openStream(server.URL+"/api/v1/me/events", token).close()
	c.getJSON(server, "/environments", token, 200)
	expiry := c.getJSON(server, "/me", token, 200)["user"].(map[string]any)["expiresAt"]
	if parsed, err := time.Parse(time.RFC3339Nano, expiry.(string)); err != nil || !parsed.Equal(limit) {
		t.Fatalf("subscription or polling exceeded absolute lifetime: %v", expiry)
	}
	c.setNow(limit)
	c.getJSON(server, "/me", token, 401)
	c.call("/activity", token, struct{}{}, 401)
}

func TestEventStreamsReleaseOnShutdown(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	_, lee := c.newMember(admin, "lee")
	alpha := c.environments(admin, "POST", "", "add-alpha", `{"name":"Alpha"}`, 201).EnvironmentID
	c.members(admin, alpha, "PUT", "lee-viewer", `{"username":"lee","role":"viewer"}`, 200)
	server := c.eventServer()
	global := c.openStream(server.URL+"/api/v1/me/events", lee)
	environment := c.openStream(server.URL+"/api/v1/environments/"+alpha+"/events", lee)
	c.stop()
	global.expectEnd(t)
	environment.expectEnd(t)
}

func TestEventStreamUserChanges(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	leeID, lee := c.newMember(admin, "lee")
	alpha := c.environments(admin, "POST", "", "add-alpha", `{"name":"Alpha"}`, 201).EnvironmentID
	c.members(admin, alpha, "PUT", "lee-admin", `{"username":"lee","role":"administrator"}`, 200)
	server := c.eventServer()
	adminStream := c.openStream(server.URL+"/api/v1/environments/"+alpha+"/events", admin)
	leeGlobal := c.openStream(server.URL+"/api/v1/me/events", lee)
	leeEnv := c.openStream(server.URL+"/api/v1/environments/"+alpha+"/events", lee)

	c.action(admin, leeID, "disable", "disable-lee", 200)
	disabled := adminStream.expectEvent(t)
	if disabled.Type != "members" || disabled.payload(t)["environmentId"] != alpha || disabled.payload(t)["relatedId"] != leeID {
		t.Fatalf("unexpected disable event: %#v", disabled)
	}
	if session := leeGlobal.expectEvent(t); session.Type != "session" {
		t.Fatalf("disabled session event = %#v", session)
	}
	leeGlobal.expectEnd(t)
	leeEnv.expectEnd(t)

	c.action(admin, leeID, "enable", "enable-lee", 200)
	enabled := adminStream.expectEvent(t)
	if enabled.Type != "members" || enabled.payload(t)["relatedId"] != leeID {
		t.Fatalf("unexpected enable event: %#v", enabled)
	}
}

func TestEventStreamAuditAndInterruption(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	leeID, lee := c.newMember(admin, "lee")
	alpha := c.environments(admin, "POST", "", "add-alpha", `{"name":"Alpha"}`, 201).EnvironmentID
	beta := c.environments(admin, "POST", "", "add-beta", `{"name":"Beta"}`, 201).EnvironmentID
	c.members(admin, alpha, "PUT", "lee-viewer", `{"username":"lee","role":"viewer"}`, 200)
	server := c.eventServer()
	db := c.environmentFixture()

	c.openStream(server.URL+"/api/v1/me/events", lee)
	stream := c.openStream(server.URL+"/api/v1/environments/"+alpha+"/events", admin)
	c.getJSON(server, "/environments/"+beta+"/events", lee, 404)
	c.getJSON(server, "/me/events", "not-a-session", 401)
	var denied, subscribed int
	if err := db.QueryRow(`SELECT
 (SELECT count(*) FROM global_audit WHERE action='environment_events' AND subject=? AND reason='environment_not_found' AND outcome='refused'),
 (SELECT count(*) FROM global_audit WHERE action IN ('me_events','environment_events') AND outcome='committed')`, leeID).Scan(&denied, &subscribed); err != nil ||
		denied != 1 || subscribed != 0 {
		t.Fatalf("unexpected subscription audit: %v denied=%d subscribed=%d", err, denied, subscribed)
	}
	if err := db.QueryRow(`SELECT count(*) FROM global_audit WHERE action='me_events' AND reason='invalid_session' AND outcome='refused'`).Scan(&denied); err != nil || denied != 1 {
		t.Fatalf("missing invalid session audit: %v %d", err, denied)
	}

	// Interrupt the audit write: the role change rolls back and no event is
	// emitted; the same key replayed after recovery commits once and notifies once.
	if _, err := db.Exec(`CREATE TRIGGER pause_member_audit BEFORE INSERT ON environment_audit
 WHEN NEW.action='set_environment_role' BEGIN SELECT RAISE(ABORT,'audit paused'); END`); err != nil {
		t.Fatal(err)
	}
	c.members(admin, alpha, "PUT", "lee-editor-paused", `{"username":"lee","role":"editor"}`, 503)
	stream.expectNothing(t)
	if _, err := db.Exec("DROP TRIGGER pause_member_audit"); err != nil {
		t.Fatal(err)
	}
	c.members(admin, alpha, "PUT", "lee-editor-paused", `{"username":"lee","role":"editor"}`, 200)
	replayed := stream.expectEvent(t)
	if replayed.Type != "members" {
		t.Fatalf("recovered change event = %#v", replayed)
	}
	stream.expectNothing(t)

	var leaked int
	if err := db.QueryRow(`SELECT count(*) FROM environment_audit WHERE actor_name LIKE '%' || ? || '%' OR reason LIKE '%' || ? || '%'`, lee, lee).Scan(&leaked); err != nil {
		t.Fatal(err)
	}
	rows, err := db.Query(`SELECT action, reason, outcome, special FROM (SELECT action, reason, outcome, related AS special FROM environment_audit UNION ALL SELECT action, reason, outcome, subject FROM global_audit)`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var action, reason, outcome, related string
		if rows.Scan(&action, &reason, &outcome, &related) != nil {
			t.Fatal(err)
		}
		for _, secret := range []string{lee, admin, replacement} {
			if strings.Contains(action, secret) || strings.Contains(reason, secret) || strings.Contains(outcome, secret) || strings.Contains(related, secret) {
				t.Fatal("audit stored session or credential material")
			}
		}
	}
}

func TestEventStreamPasswordChangeAndOriginAudit(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	_, lee := c.newMember(admin, "lee")
	alpha := c.environments(admin, "POST", "", "add-alpha", `{"name":"Alpha"}`, 201).EnvironmentID
	c.members(admin, alpha, "PUT", "lee-viewer", `{"username":"lee","role":"viewer"}`, 200)
	server := c.eventServer()
	stream := c.openStream(server.URL+"/api/v1/me/events", lee)

	// Cross-site SSE requests are refused and audited with fixed codes only.
	resp, rejected := openStreamURL(t, server.URL+"/api/v1/environments/"+alpha+"/events", map[string]string{
		"Authorization": "Bearer " + lee, "Origin": "https://attacker.example",
	})
	body, _ := io.ReadAll(resp.Body)
	rejected.close()
	if resp.StatusCode != http.StatusForbidden || !strings.Contains(string(body), "origin_forbidden") {
		t.Fatalf("cross-origin stream: %d %q", resp.StatusCode, body)
	}
	db := c.environmentFixture()
	var audit, committed int
	if err := db.QueryRow(`SELECT
 (SELECT count(*) FROM global_audit WHERE action='environment_events' AND reason='origin_forbidden' AND outcome='refused'),
 (SELECT count(*) FROM environment_audit WHERE environment_id=? AND action='set_environment_role' AND outcome='committed')`, alpha).Scan(&audit, &committed); err != nil || audit != 1 || committed != 1 {
		t.Fatalf("unexpected origin denial audit: %v %d %d", err, audit, committed)
	}

	// Changing the password revokes all sessions and notifies the open stream.
	c.call("/password", lee, change(replacement, "lee next password"), 200)
	if event := stream.expectEvent(t); event.Type != "session" {
		t.Fatalf("password change event = %#v", event)
	}
	stream.expectEnd(t)
	c.getJSON(server, "/me", lee, 401)
}

func TestEventStreamPendingLogoutAndRestrictionCloseStreams(t *testing.T) {
	c := newConsole(t)
	admin := c.authenticated()
	leeID, lee := c.newMember(admin, "lee")
	server := c.eventServer()
	db := c.environmentFixture()

	logoutStream := c.openStream(server.URL+"/api/v1/me/events", lee)
	if _, err := db.Exec(`CREATE TRIGGER pause_logout BEFORE INSERT ON global_audit
 WHEN NEW.action='logout' BEGIN SELECT RAISE(ABORT,'audit paused'); END`); err != nil {
		t.Fatal(err)
	}
	c.call("/logout", lee, map[string]string{"scope": "current"}, 503)
	if event := logoutStream.expectEvent(t); event.Type != "session" {
		t.Fatalf("pending logout event = %#v", event)
	}
	logoutStream.expectEnd(t)
	if _, err := db.Exec("DROP TRIGGER pause_logout"); err != nil {
		t.Fatal(err)
	}

	restricted := c.signIn("lee", replacement, 200).Token
	restrictionStream := c.openStream(server.URL+"/api/v1/me/events", restricted)
	if _, err := db.Exec(`CREATE TRIGGER pause_disable BEFORE INSERT ON global_audit
 WHEN NEW.action='disable_user' BEGIN SELECT RAISE(ABORT,'audit paused'); END`); err != nil {
		t.Fatal(err)
	}
	c.action(admin, leeID, "disable", "disable-paused", 503)
	if event := restrictionStream.expectEvent(t); event.Type != "session" {
		t.Fatalf("pending restriction event = %#v", event)
	}
	restrictionStream.expectEnd(t)
	if _, err := db.Exec("DROP TRIGGER pause_disable"); err != nil {
		t.Fatal(err)
	}
}
