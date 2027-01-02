//go:build acceptance

package acceptance

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ncruces/go-sqlite3"
)

type proxyEvent struct {
	ID, Type, Data string
}

func (event proxyEvent) payload(t *testing.T) map[string]any {
	t.Helper()
	var payload map[string]any
	if json.Unmarshal([]byte(event.Data), &payload) != nil {
		t.Fatalf("event data is not JSON: %q", event.Data)
	}
	return payload
}

var errProxyStreamTimeout = errors.New("proxy stream timeout")

type proxyStream struct {
	events chan proxyEvent
	done   chan error
	body   io.ReadCloser
	cancel context.CancelFunc
}

func (stream *proxyStream) close() {
	stream.cancel()
	_ = stream.body.Close()
}

func openProxyStream(t *testing.T, base, path, token string) *proxyStream {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	req, err := http.NewRequestWithContext(ctx, "GET", base+path, nil)
	mustStore(t, err)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Transport: &http.Transport{DisableKeepAlives: true}}).Do(req)
	mustStore(t, err)
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "text/event-stream; charset=utf-8" ||
		resp.Header.Get("Cache-Control") != "no-store" || resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		body, _ := io.ReadAll(resp.Body)
		cancel()
		_ = resp.Body.Close()
		t.Fatalf("GET %s: %d %v %q", path, resp.StatusCode, resp.Header, body)
	}
	stream := &proxyStream{events: make(chan proxyEvent), done: make(chan error, 1), body: resp.Body, cancel: cancel}
	t.Cleanup(stream.close)
	go func() {
		reader := bufio.NewReader(resp.Body)
		for {
			var event proxyEvent
			got := false
			for {
				line, err := reader.ReadString('\n')
				if err != nil {
					stream.done <- err
					return
				}
				line = strings.TrimRight(line, "\r\n")
				if line == "" {
					if got {
						break
					}
					continue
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
				got = true
			}
			select {
			case stream.events <- event:
			case <-ctx.Done():
				return
			}
		}
	}()
	return stream
}

func (stream *proxyStream) next(wait time.Duration) (proxyEvent, error) {
	select {
	case event := <-stream.events:
		return event, nil
	case err := <-stream.done:
		return proxyEvent{}, err
	case <-time.After(wait):
		return proxyEvent{}, errProxyStreamTimeout
	}
}

func (stream *proxyStream) event(t *testing.T) proxyEvent {
	t.Helper()
	event, err := stream.next(5 * time.Second)
	if err != nil {
		t.Fatalf("expected event: %v", err)
	}
	return event
}

func (stream *proxyStream) expectEnd(t *testing.T) {
	t.Helper()
	event, err := stream.next(5 * time.Second)
	if err == nil {
		t.Fatalf("expected stream end, got %#v", event)
	}
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected stream EOF, got %v", err)
	}
}

func (stream *proxyStream) expectClosed(t *testing.T) {
	t.Helper()
	event, err := stream.next(5 * time.Second)
	if err == nil {
		t.Fatalf("expected closed stream, got %#v", event)
	}
	if !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("expected closed stream, got %v", err)
	}
}

func (stream *proxyStream) expectNothing(t *testing.T) {
	t.Helper()
	event, err := stream.next(300 * time.Millisecond)
	if err == nil {
		t.Fatalf("unexpected event %#v", event)
	}
	if !errors.Is(err, errProxyStreamTimeout) {
		t.Fatalf("stream ended unexpectedly: %v", err)
	}
}

func TestProxyEventStreams(t *testing.T) {
	s := startUserServer(t)
	leeID, leePassword, lee := s.createPasswordUser(s.admin, "lee")
	alpha := s.memberCall("POST", "environments", s.admin, rand.Text(), map[string]any{"name": "Alpha"}, 201)["environmentId"].(string)
	beta := s.memberCall("POST", "environments", s.admin, rand.Text(), map[string]any{"name": "Beta"}, 201)["environmentId"].(string)
	gamma := s.memberCall("POST", "environments", s.admin, rand.Text(), map[string]any{"name": "Gamma"}, 201)["environmentId"].(string)
	s.memberCall("PUT", "environments/"+alpha+"/members", s.admin, rand.Text(), map[string]string{"username": "lee", "role": "administrator"}, 200)
	s.memberCall("PUT", "environments/"+beta+"/members", s.admin, rand.Text(), map[string]string{"username": "lee", "role": "viewer"}, 200)

	db := openServer(t, s.database)
	global := openProxyStream(t, s.base, "me/events", lee)
	alphaStream := openProxyStream(t, s.base, "environments/"+alpha+"/events", lee)
	betaStream := openProxyStream(t, s.base, "environments/"+beta+"/events", lee)
	adminAlpha := openProxyStream(t, s.base, "environments/"+alpha+"/events", s.admin)

	// Polling, reconnects and open subscriptions never renew session activity.
	activeQuery := "SELECT active FROM sessions WHERE user_id=" + sqlite3.Quote(leeID)
	before := scalar(t, db, activeQuery)
	for range 3 {
		s.memberCall("GET", "me", lee, "", nil, 200)
		s.memberCall("GET", "environments", lee, "", nil, 200)
		s.memberCall("GET", "environments/"+alpha, lee, "", nil, 200)
		openProxyStream(t, s.base, "me/events", lee).close()
	}
	if after := scalar(t, db, activeQuery); before != after {
		t.Fatalf("background polling or subscriptions renewed the session: %s -> %s", before, after)
	}

	// Invisible environments cannot be subscribed; the refusal is global-only.
	req, err := http.NewRequestWithContext(t.Context(), "GET", s.base+"environments/"+gamma+"/events", nil)
	mustStore(t, err)
	req.Header.Set("Authorization", "Bearer "+lee)
	resp, err := http.DefaultClient.Do(req)
	mustStore(t, err)
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound || !strings.Contains(string(body), "environment_not_found") {
		t.Fatalf("invisible environment stream: %d %q", resp.StatusCode, body)
	}

	// A role change notifies the affected user globally and the environment
	// administrators, with only stable identifiers, and leaves other
	// environments and non-administrator subscribers untouched.
	s.memberCall("PUT", "environments/"+alpha+"/members", s.admin, rand.Text(), map[string]string{"username": "lee", "role": "editor"}, 200)
	members := adminAlpha.event(t)
	membersPayload := members.payload(t)
	if members.ID == "" || members.Type != "members" || membersPayload["eventId"] != members.ID ||
		membersPayload["type"] != "members" || membersPayload["environmentId"] != alpha || membersPayload["relatedId"] != leeID || len(membersPayload) != 4 {
		t.Fatalf("unexpected members event: %#v %v", members, membersPayload)
	}
	visible := global.event(t)
	visiblePayload := visible.payload(t)
	if visible.Type != "environment" || visiblePayload["environmentId"] != alpha || len(visiblePayload) != 3 {
		t.Fatalf("unexpected global event: %#v %v", visible, visiblePayload)
	}
	if strings.Contains(members.Data, "lee") || strings.Contains(visible.Data, "Alpha") {
		t.Fatal("notification disclosed a username or environment name")
	}
	alphaStream.expectNothing(t)
	betaStream.expectNothing(t)
	if got := s.memberCall("GET", "environments/"+alpha, lee, "", nil, 200)["environment"].(map[string]any)["role"]; got != "editor" {
		t.Fatalf("script did not see the new role: %v", got)
	}

	// Revoking access ends that environment's stream only; the global notice
	// omits the now-hidden environment ID and other environments stay usable.
	s.memberCall("DELETE", "environments/"+alpha+"/members", s.admin, rand.Text(), map[string]string{"username": "lee"}, 200)
	removed := global.event(t)
	if removed.Type != "environment" || len(removed.payload(t)) != 2 {
		t.Fatalf("revocation event leaked identifiers: %#v %v", removed, removed.payload(t))
	}
	alphaStream.expectEnd(t)
	revoked := adminAlpha.event(t)
	if revoked.Type != "members" || revoked.payload(t)["environmentId"] != alpha || revoked.payload(t)["relatedId"] != leeID {
		t.Fatalf("unexpected administrator revocation event: %#v %v", revoked, revoked.payload(t))
	}
	s.memberCall("GET", "environments/"+alpha, lee, "", nil, 404)
	if got := s.memberCall("GET", "environments/"+beta, lee, "", nil, 200)["environment"].(map[string]any)["role"]; got != "viewer" {
		t.Fatalf("other environment became unavailable: %v", got)
	}
	s.memberCall("PUT", "environments/"+beta, s.admin, rand.Text(), map[string]string{"name": "Beta2", "description": "renamed"}, 200)
	renamed := betaStream.event(t)
	if renamed.Type != "environment" || renamed.payload(t)["environmentId"] != beta {
		t.Fatalf("unexpected rename event: %#v %v", renamed, renamed.payload(t))
	}
	if notice := global.event(t); notice.Type != "environment" || notice.payload(t)["environmentId"] != beta {
		t.Fatalf("unexpected global rename event: %#v %v", notice, notice.payload(t))
	}

	// Revoking the session emits a session event and closes every stream.
	s.memberCall("POST", "users/"+leeID+"/force-logout", s.admin, rand.Text(), map[string]string{}, 200)
	session := global.event(t)
	if session.Type != "session" || len(session.payload(t)) != 2 {
		t.Fatalf("unexpected session event: %#v %v", session, session.payload(t))
	}
	global.expectEnd(t)
	betaStream.expectEnd(t)
	s.memberCall("GET", "me", lee, "", nil, 401)

	// Denials are audited with fixed codes and no successful subscription
	// creates audit noise; no credential or session value is stored.
	audit := scalar(t, db, `SELECT
 (SELECT count(*) FROM global_audit WHERE action='environment_events' AND subject=`+sqlite3.Quote(leeID)+` AND reason='environment_not_found' AND outcome='refused') || ':' ||
 (SELECT count(*) FROM global_audit WHERE action IN ('me_events','environment_events') AND outcome='committed')`)
	if audit != "1:0" {
		t.Fatalf("unexpected event audit (denied:committed): %s", audit)
	}
	t.Logf("lee=%s alpha=%s beta=%s gamma=%s audit(denied:committed)=%s", leeID, alpha, beta, gamma, audit)

	// Shutting the service down releases active subscriptions.
	fresh := s.login("lee", leePassword)
	remaining := openProxyStream(t, s.base, "me/events", fresh)
	environment := openProxyStream(t, s.base, "environments/"+beta+"/events", fresh)
	if err := s.process.command.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	if err := waitForDiffProcess(t, s.process); err != nil {
		t.Fatalf("interrupt: %v, stderr %s", err, s.process.stderr)
	}
	remaining.expectClosed(t)
	environment.expectClosed(t)
	raw, err := os.ReadFile(s.database)
	mustStore(t, err)
	for _, secret := range []string{s.admin, lee, fresh, leePassword} {
		if len(secret) < 20 || strings.Contains(string(raw), secret) || strings.Contains(s.process.stderr.String(), secret) {
			t.Fatal("session or password material leaked into storage or logs")
		}
	}
}
