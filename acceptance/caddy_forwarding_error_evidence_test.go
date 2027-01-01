//go:build acceptance

package acceptance

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/net/websocket"
)

func TestCaddyForwardingErrorEvidence(t *testing.T) {
	binary := caddyBinary(t)
	logCaddyBuild(t, binary, t.TempDir())
	t.Run("websocket", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		backend := httptest.NewServer(websocket.Handler(func(ws *websocket.Conn) {
			ws.SetDeadline(time.Now().Add(10 * time.Second))
			for {
				var msg string
				if websocket.Message.Receive(ws, &msg) != nil || websocket.Message.Send(ws, "live "+msg) != nil {
					return
				}
			}
		}))
		t.Cleanup(backend.Close)
		addr := backend.Listener.Addr().String()
		route := func(position, address string) string {
			return forwardingRoute(position, "live", fmt.Sprintf(`"upstreams":[{"dial":%q}]`, address))
		}
		catalog := route("catalog", addr)
		site := startForwarding(t, binary, dir, route("orders", addr), catalog)
		old := site.openWS(t, "orders", false)
		defer old.Close()
		unavailable := caddyFrontend(t)
		site.reload(t, route("orders", unavailable), catalog)
		var msg string
		if err := websocket.Message.Receive(old, &msg); !errors.Is(err, io.EOF) {
			t.Fatalf("expected old WebSocket to close during reload, got %v", err)
		}
		site.verify(t, forwardingObservation{
			Position: "orders", Target: "live", Node: addr, Class: "websocket",
			Status: 101, Source: "backend", Stage: "upgrade",
		})
		t.Logf("%s host=shop position=orders target=live node=%s class=established-websocket stage=close-on-reload client=EOF", time.Now().UTC().Format(time.RFC3339Nano), addr)
		site.openWS(t, "orders", true)
		site.verify(t, forwardingObservation{
			Position: "orders", Target: "live", Node: unavailable, Class: "websocket",
			Status: 502, Source: "proxy", Stage: "connect",
		})
		site.openWS(t, "catalog", false).Close()
		site.verify(t, forwardingObservation{
			Position: "catalog", Target: "live", Node: addr, Class: "websocket",
			Status: 101, Source: "backend", Stage: "upgrade",
		})
		if n := site.consecutiveFailures("orders", "websocket", "connect"); n != 1 {
			t.Fatalf("found %d failed new upgrades, want one", n)
		}
		t.Log("host=shop position=orders class=websocket consecutive_connect_errors=1")
	})
	t.Run("shared-trust", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		one, two := startForwardingNode(t, "one"), startForwardingNode(t, "two")
		writeRecoveryFile(t, "V10.pem", append(one.ca, two.ca...))
		writeRecoveryFile(t, "V11.pem", two.ca)
		routes := func(version string) []string {
			settings := fmt.Sprintf(`"upstreams":[{"dial":%q},{"dial":%q}],
				"load_balancing":{"selection_policy":{"policy":"uri_hash"}},
				"transport":{"protocol":"http","versions":["1.1"],"keep_alive":{"enabled":false},
				"tls":{"server_name":%q,"ca":{"provider":"file","pem_files":[%q]}}}`,
				one.addr, two.addr, backendName, version+".pem")
			return []string{forwardingRoute("orders", "shared", settings), forwardingRoute("catalog", "shared", settings)}
		}
		v10, v11 := routes("V10"), routes("V11")
		for i := range v10 {
			if strings.Count(v10[i], "V10.pem") != 1 || strings.Replace(v10[i], "V10.pem", "V11.pem", 1) != v11[i] {
				t.Fatal("expected just one CA file change per route")
			}
		}
		site := startForwarding(t, binary, dir, v10...)
		orders := site.findPath(t, "orders", one, two)
		catalog := site.findPath(t, "catalog", two, one)
		site.events = nil
		t.Log("calibration complete, V10 controls begin")
		before := time.Now()
		site.checkHTTPS(t, orders, one, two, 200)
		site.checkHTTPS(t, catalog, two, one, 200)
		cutover := time.Now()
		site.reload(t, v11...)
		if len(site.before) != 2 || site.before[0].Position != "orders" || site.before[1].Position != "catalog" {
			t.Fatal("expected exactly one pre-change control per path")
		}
		if time.Since(before) > 5*time.Minute {
			t.Fatal("stale pre-change control")
		}
		site.checkHTTPS(t, catalog, two, one, 200)
		for range 2 {
			site.checkHTTPS(t, orders, one, two, 502)
		}
		if time.Since(cutover) > 60*time.Second {
			t.Fatal("outside observation window")
		}
		one.verifyTrust(t, "V10", true)
		one.verifyTrust(t, "V11", false)
		two.verifyTrust(t, "V10", true)
		two.verifyTrust(t, "V11", true)
		if n := site.consecutiveFailures("orders", "http", "tls-unknown-authority"); n != 2 {
			t.Fatalf("found %d TLS errors, want two", n)
		}
		// Keep catalog's successes but withhold the comparable orders control.
		last := site.events[len(site.events)-1]
		if !last.hasControl(site.before) || last.hasControl(site.before[1:]) {
			t.Fatal("only the same position can supply a comparable control")
		}
		t.Log("host=shop position=orders target=shared class=http consecutive_tls_errors=2 changed_field=transport.tls.ca.pem_files V10->V11 removed=CA-one")
		t.Log("withheld orders control: catalog only, orders attribution=unknown")
	})
	t.Run("sources", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		var slow atomic.Int32
		backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/slow" {
				slow.Add(1)
				<-r.Context().Done()
				return
			}
			for _, code := range []int{502, 503, 504} {
				if r.URL.Path == fmt.Sprintf("/%d", code) {
					w.WriteHeader(code)
					fmt.Fprintf(w, "business %d\n", code)
					return
				}
			}
			http.NotFound(w, r)
		}))
		t.Cleanup(backend.Close)
		addr := backend.Listener.Addr().String()
		site := startForwarding(t, binary, dir, forwardingRoute("orders", "single", fmt.Sprintf(`"upstreams":[{"dial":%q}],
			"transport":{"protocol":"http","response_header_timeout":"250ms"},
			"health_checks":{"passive":{"fail_duration":"30s","max_fails":3}}`, addr)))
		for _, code := range []int{502, 503, 504} {
			result := site.get(t, fmt.Sprintf("/orders/%d", code))
			if result.status != code || result.body != fmt.Sprintf("business %d\n", code) {
				t.Fatalf("business %d: status or content changed", code)
			}
			site.verify(t, forwardingObservation{
				Position: "orders", Target: "single", Node: addr, Class: "http",
				Status: code, Source: "backend", Stage: "response",
			})
		}
		t.Log("business 502/503/504: all payloads byte-identical")
		if site.get(t, "/orders/slow").status != 504 || slow.Load() != 1 {
			t.Fatal("expected timeout after reaching backend")
		}
		site.verify(t, forwardingObservation{
			Position: "orders", Target: "single", Node: addr, Class: "http",
			Status: 504, Source: "proxy", Stage: "response-timeout",
		})
		backend.Close()
		for range 2 {
			if site.get(t, "/orders/closed").status != 502 {
				t.Fatal("expected connection failure")
			}
			site.verify(t, forwardingObservation{
				Position: "orders", Target: "single", Node: addr, Class: "http",
				Status: 502, Source: "proxy", Stage: "connect",
			})
		}
		if site.get(t, "/orders/closed").status != 503 {
			t.Fatal("expected no available node after three transport failures")
		}
		site.verify(t, forwardingObservation{
			Position: "orders", Target: "single", Node: "", Class: "http",
			Status: 503, Source: "proxy", Stage: "selection",
		})
		for _, event := range site.events {
			event.Backend = 0
			source, stage := event.source(forwardingEvent{})
			if source != "unknown" || stage != "unknown" {
				t.Fatal("attributed without source evidence")
			}
			t.Logf("withheld backend status and error event: status=%d source=%s stage=%s", event.Status, source, stage)
		}
	})
}

const forwardingHost = "shop.forwarding.test"

func forwardingRoute(position, target, settings string) string {
	return fmt.Sprintf(`{"match":[{"host":[%[1]q],"path":["/%[2]s/*"]}],"terminal":true,"handle":[
 {"handler":"map","source":"{http.request.header.Upgrade}","destinations":["{request_class}"],
  "mappings":[{"input":"websocket","outputs":["websocket"]}],"defaults":["http"]},
 {"handler":"log_append","key":"class","value":"{request_class}","early":true},
 {"handler":"log_append","key":"position","value":%[2]q},
 {"handler":"log_append","key":"target","value":%[3]q},
 {"handler":"log_append","key":"node","value":"{http.reverse_proxy.upstream.hostport}"},
 {"handler":"log_append","key":"backend","value":"{http.reverse_proxy.status_code}"},
 {"handler":"rewrite","strip_path_prefix":"/%[2]s"},
 {"handler":"reverse_proxy",%[4]s} ]}`, forwardingHost, position, target, settings)
}

func forwardingConfig(frontend string, routes ...string) string {
	return fmt.Sprintf(`{
 "admin":{"listen":"unix/admin.sock","config":{"persist":false}},
 "logging":{"logs":{
  "default":{"exclude":["http.log"]},
  "events":{"include":["http.log"],"writer":{"output":"stdout"},
   "encoder":{"format":"filter","wrap":{"format":"json"},"fields":{"request":{"filter":"delete"},"resp_headers":{"filter":"delete"}}}}
 }},
 "apps":{"http":{"servers":{"shop":{"listen":[%q],"automatic_https":{"disable":true},"logs":{},"routes":[%s]}}}}
 }`, frontend, strings.Join(routes, ","))
}

type forwardingSite struct {
	frontend       string
	tag            string
	pipe           *os.File
	logs           *json.Decoder
	before, events []forwardingEvent
}

func startForwarding(t *testing.T, binary, dir string, routes ...string) *forwardingSite {
	t.Helper()
	frontend := caddyFrontend(t)
	config := forwardingConfig(frontend, routes...)
	writeRecoveryFile(t, "current.json", []byte(config))
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { reader.Close() })
	defer writer.Close()
	cmd := caddyCommand(t.Context(), binary, dir, "run", "--config", "current.json")
	cmd.Stdout = writer
	startManagedCaddy(t, cmd, frontend, new(bytes.Buffer))
	tag := readCaddyRoot(t, caddyClient("admin.sock"), "initial", config)
	return &forwardingSite{frontend: frontend, tag: tag, pipe: reader, logs: json.NewDecoder(reader)}
}

func (s *forwardingSite) reload(t *testing.T, routes ...string) {
	t.Helper()
	s.before, s.events = s.events, nil
	config := forwardingConfig(s.frontend, routes...)
	client := caddyClient("admin.sock")
	t.Logf("reload start=%s", time.Now().UTC().Format(time.RFC3339Nano))
	postCaddyRoot(t, client, "V11", s.tag, config, 200)
	t.Logf("reload completed=%s", time.Now().UTC().Format(time.RFC3339Nano))
	s.tag = readCaddyRoot(t, client, "V11", config)
	if t.Failed() {
		t.FailNow()
	}
}

type forwardingResult struct {
	status int
	body   string
}

func (s *forwardingSite) get(t *testing.T, path string) forwardingResult {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, "http://"+s.frontend+path, nil)
	if err != nil {
		t.Fatal("invalid test request")
	}
	req.Host = forwardingHost
	resp, err := caddyClient("").Do(req)
	if err != nil {
		t.Fatal("no HTTP response")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal("incomplete response")
	}
	return forwardingResult{resp.StatusCode, string(body)}
}

type forwardingEvent struct {
	stage                          string
	Class                          string
	Msg                            string
	ErrID                          string `json:"err_id"`
	Duration                       float64
	TS                             float64
	Logger, Position, Target, Node string
	Backend, Status                int
	Request                        json.RawMessage
	Headers                        json.RawMessage `json:"resp_headers"`
}

func (s *forwardingSite) next(t *testing.T) forwardingEvent {
	t.Helper()
	if err := s.pipe.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	for {
		var e forwardingEvent
		if err := s.logs.Decode(&e); err != nil {
			t.Fatal("no complete Caddy event", err)
		}
		if e.Request != nil || e.Headers != nil {
			t.Fatal("Caddy emitted request or response headers")
		}
		if e.Logger == "http.log.access" || e.Logger == "http.log.error" {
			return e
		}
	}
}

type forwardingObservation struct {
	Position, Target, Node, Class string
	Status                        int
	Source, Stage                 string
}

func (s *forwardingSite) verify(t *testing.T, want forwardingObservation) {
	t.Helper()
	// One outstanding request at a time. Caddy writes the error before the
	// corresponding access event, which carries the matched route and node.
	e := s.next(t)
	var failure forwardingEvent
	if e.Logger == "http.log.error" {
		failure, e = e, s.next(t)
	}
	got := forwardingObservation{
		Position: e.Position, Target: e.Target, Node: e.Node, Class: e.Class, Status: e.Status,
	}
	got.Source, got.Stage = e.source(failure)
	t.Logf("ts=%.6f host=shop position=%s target=%s node=%q class=%s status=%d upstream_status=%d source=%s stage=%s err_id=%q elapsed=%.6fs",
		e.TS, e.Position, e.Target, e.Node, e.Class, e.Status, e.Backend, got.Source, got.Stage, failure.ErrID, e.Duration)
	if e.Logger != "http.log.access" || e.TS <= 0 {
		t.Fatal("missing timestamped access event")
	}
	if got != want {
		t.Fatalf("forwarding evidence: got %+v, want %+v", got, want)
	}
	e.stage = got.Stage
	s.events = append(s.events, e)
}

func (e forwardingEvent) source(failure forwardingEvent) (string, string) {
	gotSource, gotStage := "unknown", "unknown"
	if failure.Logger == "" && e.Backend == e.Status && e.Node != "" {
		gotSource, gotStage = "backend", "response"
		if e.Class == "websocket" && e.Backend == 101 {
			gotStage = "upgrade"
		}
	}
	if failure.ErrID != "" && failure.Status == e.Status && failure.TS <= e.TS && e.Backend == 0 {
		switch {
		case failure.Msg == "no upstreams available" && e.Node == "":
			gotSource, gotStage = "proxy", "selection"
		case strings.Contains(failure.Msg, "x509: certificate signed by unknown authority") && e.Node != "":
			gotSource, gotStage = "proxy", "tls-unknown-authority"
		case strings.Contains(failure.Msg, "dial tcp "+e.Node+": connect: connection refused") && e.Node != "":
			gotSource, gotStage = "proxy", "connect"
		case strings.Contains(failure.Msg, "timeout awaiting response headers") && e.Node != "" && e.Duration >= 0.25:
			gotSource, gotStage = "proxy", "response-timeout"
		}
	}
	return gotSource, gotStage
}

func (e forwardingEvent) hasControl(before []forwardingEvent) bool {
	for _, candidate := range before {
		if candidate.Position == e.Position && candidate.Class == e.Class && candidate.Node == e.Node && candidate.Target == e.Target && candidate.Backend == 200 && candidate.stage == "response" {
			return true
		}
	}
	return false
}

func (s *forwardingSite) consecutiveFailures(position, class, stage string) int {
	var count int
	var last forwardingEvent
	for _, e := range s.events {
		if e.Position != position || e.Class != class {
			continue
		}
		if e.stage != stage || e.Node != last.Node || e.Target != last.Target {
			count = 0
		}
		if e.stage == stage {
			count++
		}
		last = e
	}
	return count
}

const backendName = "service.forwarding.test"

type forwardingNode struct {
	name, addr   string
	ca           []byte
	leaf         []byte
	hellos, hits atomic.Int32
}

func startForwardingNode(t *testing.T, name string) *forwardingNode {
	t.Helper()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	root := &x509.Certificate{
		Subject: pkix.Name{CommonName: "Test CA " + name}, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, root, root, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	leaf := &x509.Certificate{
		DNSNames: []string{backendName}, NotBefore: root.NotBefore, NotAfter: root.NotAfter,
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	cert, err := x509.CreateCertificate(rand.Reader, leaf, root, &leafKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	n := &forwardingNode{name: name, leaf: cert, ca: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.hits.Add(1)
		fmt.Fprint(w, name+r.RequestURI)
	}))
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.TLS = &tls.Config{SessionTicketsDisabled: true, GetCertificate: func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
		if hello.ServerName != backendName {
			return nil, fmt.Errorf("unexpected SNI")
		}
		n.hellos.Add(1)
		return &tls.Certificate{Certificate: [][]byte{cert}, PrivateKey: leafKey}, nil
	}}
	server.StartTLS()
	t.Cleanup(server.Close)
	n.addr = server.Listener.Addr().String()
	t.Logf("node=%s addr=%s CA_SHA256=%x leaf_SHA256=%x", name, n.addr, sha256.Sum256(der), sha256.Sum256(cert))
	return n
}

type forwardingPath struct {
	position, suffix string
}

// Discover using real responses. Random node ports change the hash assignment.
func (s *forwardingSite) findPath(t *testing.T, position string, want, other *forwardingNode) forwardingPath {
	t.Helper()
	for i := range 64 {
		path := forwardingPath{position, fmt.Sprintf("/sample-%d?probe=synthetic", i)}
		result := s.get(t, "/"+position+path.suffix)
		selected := other
		if result.body == want.name+path.suffix {
			selected = want
		}
		if result.status != 200 || result.body != selected.name+path.suffix {
			t.Fatal("unexpected node or rewrite during calibration")
		}
		s.verify(t, forwardingObservation{
			Position: position, Target: "shared", Node: selected.addr, Class: "http",
			Status: 200, Source: "backend", Stage: "response",
		})
		if selected == want {
			return path
		}
	}
	t.Fatalf("no URI reached node %s", want.name)
	return forwardingPath{}
}

func (s *forwardingSite) checkHTTPS(t *testing.T, path forwardingPath, node, other *forwardingNode, status int) {
	t.Helper()
	hellos, hits, otherHellos := node.hellos.Load(), node.hits.Load(), other.hellos.Load()
	result := s.get(t, "/"+path.position+path.suffix)
	if result.status != status || node.hellos.Load() != hellos+1 || other.hellos.Load() != otherHellos {
		t.Fatalf("%s: status=%d, expected %d and a single fresh handshake with %s", path.position, result.status, status, node.name)
	}
	if status == 200 {
		if result.body != node.name+path.suffix || node.hits.Load() != hits+1 {
			t.Fatal("unexpected node or rewritten URI")
		}
		s.verify(t, forwardingObservation{
			Position: path.position, Target: "shared", Node: node.addr, Class: "http",
			Status: 200, Source: "backend", Stage: "response",
		})
	} else {
		if node.hits.Load() != hits {
			t.Fatal("TLS failure reached business handler")
		}
		s.verify(t, forwardingObservation{
			Position: path.position, Target: "shared", Node: node.addr, Class: "http",
			Status: 502, Source: "proxy", Stage: "tls-unknown-authority",
		})
	}
	t.Logf("node=%s fresh_SNI=1 other_SNI=0 backend_requests=%d", node.name, node.hits.Load()-hits)
}

// Verify the same leaf against both on-disk bundles without issuing HTTP requests.
func (n *forwardingNode) verifyTrust(t *testing.T, version string, trusted bool) {
	t.Helper()
	bundle, err := os.ReadFile(version + ".pem")
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(bundle) {
		t.Fatal("invalid CA bundle")
	}
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 3 * time.Second}, "tcp", n.addr, &tls.Config{RootCAs: roots, ServerName: backendName})
	var peer *x509.Certificate
	if err == nil {
		defer conn.Close()
		peer = conn.ConnectionState().PeerCertificates[0]
	} else {
		var failure *tls.CertificateVerificationError
		var unknown x509.UnknownAuthorityError
		if !errors.As(err, &failure) || !errors.As(err, &unknown) || len(failure.UnverifiedCertificates) == 0 {
			t.Fatalf("unexpected handshake failure: %v", err)
		}
		peer = failure.UnverifiedCertificates[0]
	}
	if (err == nil) != trusted || !bytes.Equal(peer.Raw, n.leaf) {
		t.Fatal("unexpected backend chain or trust result")
	}
	t.Logf("direct TLS node=%s leaf_SHA256=%x bundle=%s bundle_SHA256=%x trusted=%t", n.name, sha256.Sum256(peer.Raw), version, sha256.Sum256(bundle), err == nil)
}

func (s *forwardingSite) openWS(t *testing.T, position string, expectFailure bool) *websocket.Conn {
	t.Helper()
	cfg, err := websocket.NewConfig("ws://"+forwardingHost+"/"+position+"/stream", "http://"+forwardingHost)
	if err != nil {
		t.Fatal("invalid WebSocket configuration")
	}
	conn, err := net.DialTimeout("tcp", s.frontend, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	ws, err := websocket.NewClient(cfg, conn)
	if expectFailure {
		if !errors.Is(err, websocket.ErrBadStatus) {
			t.Fatal("expected rejection of new WebSocket handshake")
		}
		return nil
	}
	if err != nil {
		t.Fatalf("upgrade: %v", err)
	}
	if err := websocket.Message.Send(ws, "ping"); err != nil {
		t.Fatal(err)
	}
	var msg string
	if err := websocket.Message.Receive(ws, &msg); err != nil || msg != "live ping" {
		t.Fatal("missing WebSocket echo")
	}
	t.Logf("%s client position=%s WebSocket 101 echo=verified", time.Now().UTC().Format(time.RFC3339Nano), position)
	return ws
}
