//go:build acceptance

package acceptance

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ncruces/go-sqlite3"
)

func TestProxySessionInterruption(t *testing.T) {
	binary, dir, env := proxyFixture(t)
	root := filepath.Join(dir, "state")
	file := filepath.Join(root, "initial-admin-password")
	database := filepath.Join(root, "control", "server.db")
	start := func() (runningDiffStandalone, string) {
		p := startDiffStandalone(t, binary, dir, env, "proxy", "server", "-p", "0", "--state-dir", root, "--log-format=json", "--verbose")
		address, _ := proxyStartup(t, p)
		return p, address.String() + "api/v1/"
	}
	process, base := start()
	client := &http.Client{Timeout: 5 * time.Second}
	defer client.CloseIdleConnections()
	type result struct {
		RequestID, Token, Status string
		CleanupPending           bool
		Error                    struct{ Code, NextAction string }
		User                     struct {
			UserID, Username string
			Administrator    bool
		}
	}
	call := func(path, token string, body map[string]string, want int) result {
		t.Helper()
		method := "POST"
		if body == nil {
			method = "GET"
		}
		data, err := json.Marshal(body)
		mustStore(t, err)
		req, err := http.NewRequestWithContext(t.Context(), method, base+path, bytes.NewReader(data))
		mustStore(t, err)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		mustStore(t, err)
		defer resp.Body.Close()
		var got result
		mustStore(t, json.NewDecoder(resp.Body).Decode(&got))
		if resp.StatusCode != want || got.RequestID == "" || (want >= 400 && got.Token != "") {
			t.Fatalf("%s %s: got %d, want %d with request ID and no credential on failure", method, path, resp.StatusCode, want)
		}
		return got
	}
	initial, next := readInitialPassword(t, root), rand.Text()
	login := func(value string, status int) result {
		return call("login", "", map[string]string{"username": "admin", "password": value}, status)
	}
	change := map[string]string{"currentPassword": initial, "newPassword": next}
	rejected := login(next, 401)
	first := login(initial, 200)
	if first.Status != "password_change_required" {
		t.Fatal("unrestricted login")
	}
	call("me", first.Token, nil, 403)
	db := openServer(t, database)
	mustStore(t, db.Exec(`CREATE TRIGGER pause_session_audit BEFORE INSERT ON global_audit
 WHEN NEW.action IN ('change_password','login') BEGIN SELECT RAISE(ABORT,'audit paused'); END`))
	login(initial, 503)
	call("password", first.Token, change, 503)
	if readInitialPassword(t, root) != initial {
		t.Fatal("audit rollback removed initial credential")
	}
	mustStore(t, db.Exec("DROP TRIGGER pause_session_audit"))
	login(next, 401)
	second := login(initial, 200)
	// Replace the file with a directory so safe cleanup must decline removal.
	mustStore(t, os.Rename(file, file+".saved"))
	mustStore(t, os.Mkdir(file, 0700))
	changed := call("password", first.Token, change, 200)
	if !changed.CleanupPending {
		t.Fatal("cleanup failure not reported")
	}
	login(initial, 401)
	call("me", second.Token, nil, 401)
	active := login(next, 200)
	mustStore(t, os.Remove(file))
	mustStore(t, os.Rename(file+".saved", file))
	mustStore(t, db.Close())
	stop := func(p runningDiffStandalone) {
		mustStore(t, p.command.Process.Kill())
		if waitForDiffProcess(t, p) == nil {
			t.Fatal("expected interrupted server")
		}
		data, err := os.ReadFile(database)
		mustStore(t, err)
		for _, secret := range []string{initial, next, first.Token, second.Token, active.Token} {
			if len(secret) < 20 || bytes.Contains(data, []byte(secret)) || strings.Contains(p.stderr.String(), secret) {
				t.Fatal("missing or exposed session material")
			}
		}
	}
	stop(process)
	process, base = start()
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("restart did not resume cleanup")
	}
	login(initial, 401)
	call("me", first.Token, nil, 401)
	got := call("me", active.Token, nil, 200)
	if !got.User.Administrator || got.User.Username != "admin" {
		t.Fatal("identity lost after restart")
	}
	call("activity", active.Token, map[string]string{}, 200)
	logout := call("logout", active.Token, map[string]string{"scope": "all"}, 200)
	call("me", active.Token, nil, 401)
	blocked, unaffected := login(next, 200), login(next, 200)
	db = openServer(t, database)
	mustStore(t, db.Exec(`CREATE TRIGGER pause_logout BEFORE INSERT ON global_audit
 WHEN NEW.action='logout' BEGIN SELECT RAISE(ABORT,'audit paused'); END`))
	pending := call("logout", blocked.Token, map[string]string{"scope": "current"}, 503)
	if pending.Error.Code != "logout_pending" || pending.Error.NextAction != "contact_operator" {
		t.Fatal("interrupted logout did not report the block and next step")
	}
	call("me", blocked.Token, nil, 401)
	call("me", unaffected.Token, nil, 200)
	mustStore(t, db.Exec("DROP TRIGGER pause_logout"))
	mustStore(t, db.Close())
	stop(process)
	control := filepath.Dir(database)
	marker := "logout-" + pending.RequestID + ".json"
	checkControlPermissions(t, control, marker)
	raw, err := os.ReadFile(filepath.Join(control, marker))
	mustStore(t, err)
	var record struct {
		Generation, RequestID, LoginID, UserID, Source, Scope string
		BlockedAt                                             time.Time
	}
	if json.Unmarshal(raw, &record) != nil || record.RequestID != pending.RequestID ||
		record.LoginID != blocked.RequestID || record.UserID != got.User.UserID || record.Source != "script" ||
		record.Scope != "current" || record.BlockedAt.IsZero() || record.Generation == "" ||
		bytes.Contains(raw, []byte(blocked.Token)) || bytes.Contains(raw, []byte(next)) {
		t.Fatal("missing, inconsistent or unredacted local logout evidence")
	}
	process, base = start()
	if _, err := os.Stat(filepath.Join(control, marker)); !os.IsNotExist(err) {
		t.Fatal("resolved logout marker remains")
	}
	call("me", blocked.Token, nil, 401)
	call("me", unaffected.Token, nil, 200)
	stop(process)
	db = openServer(t, database)
	if scalar(t, db, "SELECT generation FROM startup_audit WHERE action='recover_logout' AND outcome='blocked' AND related="+sqlite3.Quote(pending.RequestID)) != record.Generation {
		t.Fatal("recovered logout does not match local evidence")
	}
	for _, event := range []struct{ id, action, outcome string }{
		{rejected.RequestID, "login", "refused"},
		{first.RequestID, "login", "committed"},
		{changed.RequestID, "change_password", "committed"},
		{logout.RequestID, "logout", "committed"},
		{pending.RequestID, "logout", "committed"},
	} {
		if scalar(t, db, "SELECT action||':'||outcome FROM session_audit WHERE id="+sqlite3.Quote(event.id)) != event.action+":"+event.outcome {
			t.Fatal("missing correlated session evidence")
		}
	}
	if scalar(t, db, "SELECT count(*) FROM session_audit WHERE action='revoke_session' AND reason='change_password'") != "2" ||
		scalar(t, db, "SELECT count(*) FROM session_audit WHERE action='revoke_session' AND reason='logout'") != "2" ||
		scalar(t, db, "SELECT count(*) FROM session_audit WHERE action IN ('activity','me') AND outcome='committed'") != "0" {
		t.Fatal("wrong revocation or background audit history")
	}
	t.Log("verified audit rollback, interrupted cleanup, restart, password rejection, four revocations including interrupted logout and no plaintext in database or diagnostics")
}
