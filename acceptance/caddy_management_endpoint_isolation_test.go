//go:build acceptance

package acceptance

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"
	"golang.org/x/net/websocket"
)

func TestCaddyManagementEndpointIsolation(t *testing.T) {
	binary := caddyBinary(t)
	logCaddyBuild(t, binary, t.TempDir())
	for _, addressMode := range []string{"direct", "dns"} {
		t.Run(addressMode+"/native-unsupported", func(t *testing.T) {
			runIsolationCase(t, binary, addressMode, false)
		})
		t.Run(addressMode+"/isolated", func(t *testing.T) {
			runIsolationCase(t, binary, addressMode, true)
		})
	}
}

func isolationEndpoints(t *testing.T) []*isolationEndpoint {
	endpoints := []*isolationEndpoint{
		newIsolationEndpoint(t, "business", "127.0.0.1", false),
		newIsolationEndpoint(t, "caddy-admin", "127.0.0.1", true),
		newIsolationEndpoint(t, "server", "127.0.0.1", true),
		newIsolationEndpoint(t, "agent-channel", "127.0.0.1", true),
	}
	if ip := os.Getenv("YCY_CADDY_PRIVATE_IP"); ip != "" {
		addr, err := netip.ParseAddr(ip)
		if err != nil || !addr.Is4() || !addr.IsPrivate() {
			t.Fatal("YCY_CADDY_PRIVATE_IP must be a local RFC 1918 IPv4 address")
		}
		endpoints = append(endpoints, newIsolationEndpoint(t, "private", ip, false))
	} else {
		t.Log("UNVERIFIED: set YCY_CADDY_PRIVATE_IP to a local RFC 1918 address for the private business control")
	}

	return endpoints
}

type isolationEndpoint struct {
	name, address                   string
	protected                       bool
	tcp, requests, upgrades, health atomic.Int64
	answers                         atomic.Int64
}

func newIsolationEndpoint(t *testing.T, name, ip string, protected bool) *isolationEndpoint {
	t.Helper()
	listener, err := net.Listen("tcp4", net.JoinHostPort(ip, "0"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := &isolationEndpoint{name: name, address: listener.Addr().String(), protected: protected}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.RequestURI == "/health/"+name {
			endpoint.health.Add(1)
			w.WriteHeader(http.StatusOK)
			return
		}
		if strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			endpoint.upgrades.Add(1)
			websocket.Handler(func(ws *websocket.Conn) {
				ws.SetDeadline(time.Now().Add(3 * time.Second))
				var msg string
				if websocket.Message.Receive(ws, &msg) == nil {
					websocket.Message.Send(ws, name+" "+msg)
				}
			}).ServeHTTP(w, r)
			return
		}
		endpoint.requests.Add(1)
		fmt.Fprintf(w, "%s %s %s", name, r.Method, r.RequestURI)
	})
	server := &httptest.Server{Listener: listener, Config: &http.Server{Handler: handler}}
	server.Config.ConnState = func(c net.Conn, state http.ConnState) {
		if state == http.StateNew {
			endpoint.tcp.Add(1)
			// Even the private-interface control serves only same-host clients.
			if c.RemoteAddr().(*net.TCPAddr).IP.String() != ip {
				c.Close()
				t.Errorf("%s received a connection from outside the fixture", name)
			}
		}
	}
	server.Start()
	t.Cleanup(server.Close)
	return endpoint
}

func isolationConfig(frontend, resolver string, endpoints []*isolationEndpoint, active bool) string {
	var transport string
	if resolver != "" {
		transport = fmt.Sprintf(`,"transport":{"protocol":"http","resolver":{"addresses":[%q]}}`, resolver)
	}
	var routes []string
	for _, e := range endpoints {
		dial := e.address
		if resolver != "" {
			dial = net.JoinHostPort(e.name+".isolation.test", portOf(e.address))
		}
		var checks string
		if active {
			checks = fmt.Sprintf(`,"health_checks":{"active":{"uri":"/health/%s","interval":"1s","timeout":"5s","fails":3,"passes":2}}`, e.name)
		}
		routes = append(routes, fmt.Sprintf(`{"match":[{"path":["/%s"]}],"handle":[{
			"handler":"reverse_proxy","upstreams":[{"dial":%q}]%s%s
		}]}`, e.name, dial, transport, checks))
	}
	return fmt.Sprintf(`{
		"admin":{"listen":"unix/admin.sock","config":{"persist":false}},
		"apps":{"http":{"servers":{"isolation":{
			"listen":[%q],"routes":[%s]
		}}}}
	}`, frontend, strings.Join(routes, ","))
}

func runIsolationCase(t *testing.T, binary, addressMode string, isolated bool) {
	dir := t.TempDir()
	t.Chdir(dir)
	endpoints := isolationEndpoints(t)
	frontend := caddyFrontend(t)
	var resolver string
	if addressMode == "dns" {
		resolver = startIsolationDNS(t, endpoints)
	}
	config := isolationConfig(frontend, resolver, endpoints, false)
	writeRecoveryFile(t, "current.json", []byte(config))
	cmd := caddyCommand(t.Context(), binary, dir, "run", "--config", "current.json")
	if isolated {
		const sandbox = "/usr/bin/sandbox-exec"
		if _, err := os.Stat(sandbox); os.IsNotExist(err) {
			t.Skip("no macOS sandbox-exec, deployment isolation unverified")
		}
		profile := "(version 1)(allow default)"
		for _, e := range endpoints {
			if e.protected {
				profile += fmt.Sprintf(`(deny network-outbound (remote tcp "localhost:%s"))`, portOf(e.address))
			}
		}
		t.Logf("sandbox-exec -p %q", profile)
		cmd = caddyCommand(t.Context(), sandbox, dir, "-p", profile, binary, "run", "--config", "current.json")
	} else {
		t.Log("UNSUPPORTED: bare reverse_proxy is expected to reach all three management fixtures")
	}
	var logs bytes.Buffer
	stop := startManagedCaddy(t, cmd, frontend, &logs)
	admin := caddyClient("admin.sock")
	tag := readCaddyRoot(t, admin, "isolation", config)
	for _, e := range endpoints {
		resp, err := caddyClient("").Get("http://" + frontend + "/" + e.name)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		t.Logf("%s HTTP %d %q", e.name, resp.StatusCode, body)
		if e.protected && isolated {
			if err != nil || resp.StatusCode != http.StatusBadGateway {
				t.Errorf("expected isolation for %s", e.name)
			}
		} else if err != nil || resp.StatusCode != 200 || string(body) != e.name+" GET /"+e.name {
			t.Errorf("missing forwarding to %s: %v", e.name, err)
		}
		e.probeWebSocket(t, frontend, e.protected && isolated)
	}
	// A third failed check removes the upstream and yields 503 without
	// dialing. Enable checks only after both client probes have dialed.
	active := isolationConfig(frontend, resolver, endpoints, true)
	postCaddyRoot(t, admin, "active", tag, active, http.StatusOK)
	readCaddyRoot(t, admin, "active", active)
	// Wait for periodic activity as well as the initial check. Verify the
	// actual blocked dials separately after the process and stderr have drained.
	deadline := time.Now().Add(5 * time.Second)
	for _, e := range endpoints {
		if isolated && e.protected {
			continue
		}
		for e.health.Load() < 2 && time.Now().Before(deadline) {
			time.Sleep(20 * time.Millisecond)
		}
	}
	stop()
	for _, e := range endpoints {
		if addressMode == "dns" {
			answers := e.answers.Load()
			t.Logf("%s.isolation.test -> %s A answers=%d", e.name, e.address, answers)
			if answers == 0 {
				t.Errorf("missing DNS evidence for %s", e.name)
			}
		}
		tcp, requests, upgrades := e.tcp.Load(), e.requests.Load(), e.upgrades.Load()
		health := e.health.Load()
		t.Logf("%s %s TCP=%d HTTP=%d WebSocket=%d health=%d", e.name, e.address, tcp, requests, upgrades, health)
		if isolated && e.protected {
			if tcp != 0 || requests != 0 || upgrades != 0 || health != 0 {
				t.Errorf("expected zero connections to %s", e.name)
			}
			e.verifyDenials(t, logs.String())
		} else if tcp == 0 || requests != 1 || upgrades != 1 || health < 2 {
			t.Errorf("missing or duplicate calls to %s", e.name)
		}
	}
}

// Only the test Caddy transport uses this resolver. Never forward a query.
func startIsolationDNS(t *testing.T, endpoints []*isolationEndpoint) string {
	t.Helper()
	conn, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	records := make(map[string]*isolationEndpoint)
	for _, e := range endpoints {
		records[e.name+".isolation.test."] = e
	}
	done := make(chan struct{})
	t.Cleanup(func() {
		conn.Close()
		<-done
	})
	go func() {
		defer close(done)
		buf := make([]byte, 1500)
		for {
			n, peer, err := conn.ReadFrom(buf)
			if err != nil {
				return
			}
			var m dnsmessage.Message
			if m.Unpack(buf[:n]) != nil || len(m.Questions) != 1 {
				continue
			}
			q := m.Questions[0]
			m.Response, m.Authoritative = true, true
			m.Additionals = nil
			e := records[q.Name.String()]
			if e == nil {
				m.RCode = dnsmessage.RCodeNameError
			} else if q.Type == dnsmessage.TypeA {
				ip := netip.MustParseAddrPort(e.address).Addr()
				m.Answers = []dnsmessage.Resource{{
					Header: dnsmessage.ResourceHeader{Name: q.Name, Class: q.Class, Type: q.Type},
					Body:   &dnsmessage.AResource{A: ip.As4()},
				}}
				e.answers.Add(1)
			}
			reply, err := m.Pack()
			if err != nil {
				t.Error(err)
				return
			}
			if _, err := conn.WriteTo(reply, peer); err != nil {
				t.Error(err)
				return
			}
		}
	}()
	return conn.LocalAddr().String()
}

func (e *isolationEndpoint) verifyDenials(t *testing.T, logs string) {
	denial := "dial tcp " + e.address + ": connect: operation not permitted"
	var requests, upgrades, health int
	for line := range strings.Lines(logs) {
		var event struct {
			Logger, Msg, Error string
			Status             int
			Request            struct {
				URI     string
				Headers http.Header
			}
		}
		if json.Unmarshal([]byte(line), &event) != nil {
			continue
		}
		switch event.Logger {
		case "http.handlers.reverse_proxy.health_checker.active":
			if strings.Contains(event.Error, "/health/"+e.name) && strings.Contains(event.Error, denial) {
				health++
			}
		case "http.log.error":
			if event.Status == 502 && event.Request.URI == "/"+e.name && strings.Contains(event.Msg, denial) {
				if event.Request.Headers.Get("Upgrade") == "websocket" {
					upgrades++
				} else {
					requests++
				}
			}
		}
	}
	t.Logf("%s %q HTTP 502=%d WebSocket 502=%d active health denials=%d", e.name, denial, requests, upgrades, health)
	if requests != 1 || upgrades != 1 || health < 1 {
		t.Errorf("missing denial evidence for %s: %s", e.name, logs)
	}
}

func (e *isolationEndpoint) probeWebSocket(t *testing.T, frontend string, blocked bool) {
	cfg, err := websocket.NewConfig("ws://"+frontend+"/"+e.name, "http://"+frontend)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	ws, err := cfg.DialContext(ctx)
	if blocked {
		if ws != nil {
			ws.Close()
		}
		var failed *websocket.DialError
		t.Logf("%s WebSocket handshake: %v", e.name, err)
		if !errors.As(err, &failed) || failed.Err != websocket.ErrBadStatus {
			t.Errorf("%s expected WebSocket rejection", e.name)
		}
		return
	}
	if err != nil {
		t.Errorf("%s WebSocket upgrade: %v", e.name, err)
		return
	}
	defer ws.Close()
	ws.SetDeadline(time.Now().Add(3 * time.Second))
	if err := websocket.Message.Send(ws, "hello"); err != nil {
		t.Fatal(err)
	}
	var reply string
	err = websocket.Message.Receive(ws, &reply)
	t.Logf("%s WebSocket 101 reply=%q", e.name, reply)
	if err != nil || reply != e.name+" hello" {
		t.Errorf("%s missing WebSocket reply: %v", e.name, err)
	}
}
