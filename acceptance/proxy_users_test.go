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

type userServer struct {
	t                                        *testing.T
	binary, dir, root, database, base, admin string
	env                                      []string
	process                                  runningDiffStandalone
	client                                   *http.Client
}

type userReply struct {
	EnvironmentID string
	Environments  []struct {
		EnvironmentID, Name, Description string
		Bound                            bool
	}
	RequestID, UserID, TemporaryPassword, Token string
	Replayed                                    bool
	Error                                       struct{ Code string }
	User                                        struct {
		UserID        string
		Administrator bool
	}
	Users []struct {
		UserID                 string
		Administrator, Enabled bool
	}
}

func startUserServer(t *testing.T) *userServer {
	t.Helper()
	binary, dir, env := proxyFixture(t)
	root := filepath.Join(dir, "state")
	s := &userServer{t: t, binary: binary, dir: dir, env: env, root: root, database: filepath.Join(root, "control", "server.db"), client: &http.Client{Timeout: 5 * time.Second}}
	t.Cleanup(s.client.CloseIdleConnections)
	s.start()
	initial, next := readInitialPassword(t, root), rand.Text()
	s.call("password", s.login("admin", initial), "", map[string]string{"currentPassword": initial, "newPassword": next}, 200)
	s.admin = s.login("admin", next)
	return s
}

func (s *userServer) start() {
	s.t.Helper()
	s.process = startDiffStandalone(s.t, s.binary, s.dir, s.env, "proxy", "server", "-p", "0", "--state-dir", s.root, "--verbose")
	address, _ := proxyStartup(s.t, s.process)
	s.base = address.String() + "api/v1/"
}

func (s *userServer) interrupt(secrets ...string) {
	s.t.Helper()
	mustStore(s.t, s.process.command.Process.Kill())
	if waitForDiffProcess(s.t, s.process) == nil {
		s.t.Fatal("expected interrupted server")
	}
	db, err := os.ReadFile(s.database)
	mustStore(s.t, err)
	for _, secret := range append(secrets, s.admin) {
		if len(secret) < 20 || bytes.Contains(db, []byte(secret)) || strings.Contains(s.process.stderr.String(), secret) {
			s.t.Fatal("missing or exposed credential")
		}
	}
}

func (s *userServer) login(name, password string) string {
	s.t.Helper()
	return s.call("login", "", "", map[string]string{"username": name, "password": password}, 200).Token
}

func (s *userServer) call(path, token, key string, body map[string]string, status int) userReply {
	s.t.Helper()
	method := "POST"
	var data []byte
	if body == nil {
		method = "GET"
		if key != "" {
			method = "DELETE"
		}
	} else {
		data, _ = json.Marshal(body)
	}
	req, err := http.NewRequestWithContext(s.t.Context(), method, s.base+path, bytes.NewReader(data))
	mustStore(s.t, err)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	mustStore(s.t, err)
	defer resp.Body.Close()
	var got userReply
	mustStore(s.t, json.NewDecoder(resp.Body).Decode(&got))
	if resp.StatusCode != status || got.RequestID == "" || (status >= 400 || got.Replayed) && got.TemporaryPassword != "" {
		s.t.Fatalf("%s %s: got %d (%s), want %d and safe result", method, path, resp.StatusCode, got.Error.Code, status)
	}
	return got
}

func TestProxyUserAuditScopes(t *testing.T) {
	s := startUserServer(t)
	admin := s.call("me", s.admin, "", nil, 200).User.UserID
	last := s.call("users/"+admin+"/disable", s.admin, "last", map[string]string{}, 409)
	name := map[string]string{"username": "lee"}
	guest := s.call("users", s.admin, "create", name, 201)
	path := "users/" + guest.UserID
	db := openServer(t, s.database)
	// Pre-existing environment fixtures, before T12/T13 expose their management.
	mustStore(t, db.Exec(`INSERT INTO environments(id,name) VALUES('A','Alpha'),('B','Beta');
 INSERT INTO environment_roles(environment_id,user_id,role) VALUES('A',`+sqlite3.Quote(guest.UserID)+`,'viewer');
 CREATE TRIGGER deny_effect BEFORE INSERT ON environment_audit WHEN NEW.environment_id='B'
 BEGIN SELECT RAISE(ABORT,'audit paused'); END;`))
	token := s.login("lee", guest.TemporaryPassword)
	grant := path + "/grant-administrator"
	s.call(grant, s.admin, "grant", map[string]string{}, 503)
	if s.call("users", s.admin, "", nil, 200).Users[1].Administrator {
		t.Fatal("partial grant after audit failure")
	}
	logout := s.call("logout", token, "", map[string]string{"scope": "current"}, 200)
	mustStore(t, db.Exec("DROP TRIGGER deny_effect"))
	promoted := s.call(grant, s.admin, "grant", map[string]string{}, 200)
	s.call(grant, s.admin, "grant", map[string]string{}, 200)
	s.call(path+"/revoke-administrator", s.admin, "demote", map[string]string{}, 200)
	session := s.login("lee", guest.TemporaryPassword)
	forced := s.call(path+"/force-logout", s.admin, "force", map[string]string{}, 200)
	s.call("me", session, "", nil, 401)
	deleted := s.call(path, s.admin, "delete", nil, 200)
	next := s.call("users", s.admin, "recreate", name, 201)
	s.call("users/"+next.UserID, s.admin, "remove", nil, 200)
	mustStore(t, db.Close())
	s.interrupt(guest.TemporaryPassword, token, session, next.TemporaryPassword)
	db = openServer(t, s.database)
	query := func(sql string) string { return scalar(t, db, sql) }
	if query("SELECT reason FROM user_audit WHERE outcome='refused' AND id="+sqlite3.Quote(last.RequestID)) != "last_administrator" ||
		query("SELECT actor_id||':'||subject||':'||subject_name FROM user_audit WHERE id="+sqlite3.Quote(deleted.RequestID)) != admin+":"+guest.UserID+":lee" ||
		query("SELECT count(*) FROM user_audit WHERE action='replay_user_request' AND related="+sqlite3.Quote(promoted.RequestID)) != "1" ||
		query("SELECT action FROM session_audit WHERE id="+sqlite3.Quote(forced.RequestID)) != "force_logout" ||
		query("SELECT action FROM session_audit WHERE id="+sqlite3.Quote(logout.RequestID)) != "logout" {
		t.Fatal("missing global account history")
	}
	if query("SELECT group_concat(environment_id ORDER BY environment_id) FROM environment_audit WHERE related="+sqlite3.Quote(promoted.RequestID)) != "A,B" ||
		query("SELECT group_concat(environment_id) FROM environment_audit WHERE action='authorization_revoked' AND subject="+sqlite3.Quote(guest.UserID)+" AND related="+sqlite3.Quote(deleted.RequestID)) != "A" ||
		query("SELECT count(*) FROM environment_audit WHERE subject="+sqlite3.Quote(next.UserID)) != "0" {
		t.Fatal("environment effects missing, duplicated or attributed to new account")
	}
	t.Logf("generation=%s grant=%s deletion=%s subject=%s refusal=%s", query("SELECT generation FROM user_audit WHERE id="+sqlite3.Quote(promoted.RequestID)), promoted.RequestID, deleted.RequestID, guest.UserID, last.RequestID)
	t.Log("verified atomic scoped audits for A and B, explicit grant loss only in A, distinct forced and voluntary logout, refusal, replay and same-name recreation")
}

func TestProxyUserAuditInterruption(t *testing.T) {
	s := startUserServer(t)
	db := openServer(t, s.database)
	data := map[string]string{"username": "lee"}
	mustStore(t, db.Exec(`CREATE TRIGGER deny_user BEFORE INSERT ON global_audit
 WHEN NEW.action IN ('create_user','reset_password','disable_user')
 BEGIN SELECT RAISE(ABORT,'audit unavailable'); END;`))
	s.call("users", s.admin, "create", data, 503)
	if len(s.call("users", s.admin, "", nil, 200).Users) != 1 {
		t.Fatal("unaudited account created")
	}
	mustStore(t, db.Exec("DROP TRIGGER deny_user"))
	guest := s.call("users", s.admin, "create", data, 201)
	path := "users/" + guest.UserID
	pass := rand.Text()
	s.call("password", s.login("lee", guest.TemporaryPassword), "", map[string]string{"currentPassword": guest.TemporaryPassword, "newPassword": pass}, 200)
	token := s.login("lee", pass)
	mustStore(t, db.Exec(`CREATE TRIGGER deny_user BEFORE INSERT ON global_audit
 WHEN NEW.action IN ('reset_password','disable_user')
 BEGIN SELECT RAISE(ABORT,'audit unavailable'); END;`))
	s.call(path+"/reset-password", s.admin, "reset", map[string]string{}, 503)
	s.call("me", token, "", nil, 200)
	key := rand.Text()
	blocked := s.call(path+"/disable", s.admin, key, map[string]string{}, 503)
	if blocked.Error.Code != "restriction_pending" {
		t.Fatal("unconfirmed restriction reported incorrectly")
	}
	s.call("me", token, "", nil, 401)
	s.call("me", s.admin, "", nil, 200)
	mustStore(t, db.Exec("DROP TRIGGER deny_user"))
	pending := s.call(path+"/disable", s.admin, key, map[string]string{}, 503)
	if pending.RequestID != blocked.RequestID || pending.Error.Code != "restriction_pending" {
		t.Fatal("retry lost original pending restriction")
	}
	s.call("users", s.admin, key, map[string]string{"username": "other"}, 409)
	mustStore(t, db.Close())
	s.interrupt(guest.TemporaryPassword, token, pass, key)
	control := filepath.Dir(s.database)
	filename := "restriction-" + blocked.RequestID + ".json"
	checkControlPermissions(t, control, filename)
	raw, err := os.ReadFile(filepath.Join(control, filename))
	mustStore(t, err)
	var marker struct {
		Generation, RequestID, UserID, ActorID, Action, Source string
		BlockedAt                                              time.Time
	}
	if json.Unmarshal(raw, &marker) != nil || marker.Generation == "" || marker.RequestID != blocked.RequestID || marker.ActorID == "" || marker.UserID != guest.UserID || marker.Action != "disable_user" || marker.Source != "script" || marker.BlockedAt.IsZero() {
		t.Fatal("incomplete local restriction evidence")
	}
	for _, secret := range []string{pass, key, token, s.admin} {
		if bytes.Contains(raw, []byte(secret)) {
			t.Fatal("sensitive local evidence")
		}
	}
	s.start()
	s.call("me", token, "", nil, 401)
	s.call("login", "", "", map[string]string{"username": "lee", "password": pass}, 401)
	replay := s.call(path+"/disable", s.admin, key, map[string]string{}, 200)
	if !replay.Replayed || replay.RequestID != blocked.RequestID {
		t.Fatal("missing original restriction")
	}
	if _, err = os.Stat(filepath.Join(control, filename)); !os.IsNotExist(err) {
		t.Fatal("stale restriction evidence")
	}
	// Simulate a directory rollback that leaves the old local marker after
	// commit. It must not undo a subsequent re-enable or revoke a newer login.
	s.call(path+"/enable", s.admin, "restore", map[string]string{}, 200)
	fresh := s.login("lee", pass)
	s.interrupt(pass, token, key, fresh)
	mustStore(t, os.WriteFile(filepath.Join(control, filename), raw, 0600))
	s.start()
	s.call("me", fresh, "", nil, 200)
	s.interrupt(pass, token, key, fresh)
	db = openServer(t, s.database)
	if scalar(t, db, "SELECT generation FROM startup_audit WHERE action='recover_restriction' AND related="+sqlite3.Quote(blocked.RequestID)) != marker.Generation {
		t.Fatal("unmatched recovery record")
	}
	if scalar(t, db, "SELECT count(*) FROM user_audit WHERE action='disable_user' AND outcome='committed'") != "1" {
		t.Fatal("repeated committed restriction")
	}
	t.Logf("generation=%s restriction=%s target=%s recoveryAudit=%s", marker.Generation, blocked.RequestID, guest.UserID, scalar(t, db, "SELECT id FROM startup_audit WHERE action='recover_restriction' AND related="+sqlite3.Quote(blocked.RequestID)))
	t.Log("verified rollback of creation and reset, private local restriction, restart, audited disable and key replay")
}
