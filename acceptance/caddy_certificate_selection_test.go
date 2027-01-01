//go:build acceptance

package acceptance

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"debug/buildinfo"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCaddyCertificateSelection(t *testing.T) {
	binary := caddyBinary(t)
	logCaddyBuild(t, binary, t.TempDir())
	t.Run("http-only", func(t *testing.T) {
		site := startSelectionSite(t, binary)
		site.https(t, "other.selection.test", site.wildcard, 200, "wildcard")
		site.http(t, "plain.selection.test", 200, "exact", "")
		site.https(t, "plain.selection.test", nil, noHTTPResponse, "")
	})
	t.Run("port", func(t *testing.T) {
		site := startSelectionSite(t, binary)
		const name = "other.selection.test"
		site.request(t, "http", site.clear, "plain.selection.test", "plain.selection.test:8443", selectionResult{status: 421})
		site.request(t, "https", site.secure, name, name+":8443", selectionResult{status: 421, cert: site.wildcard})
		site.http(t, name, 308, "", "https://"+name+":"+portOf(site.secure)+selectionURI)
		site.request(t, "http", site.clear, name, name+":8443", selectionResult{status: 421})
		site.request(t, "https", site.secure, name, "plain.selection.test:"+portOf(site.secure), selectionResult{status: 421, cert: site.wildcard})
	})
	t.Run("protocol", func(t *testing.T) {
		site := startSelectionSite(t, binary)
		const name = "other.selection.test"
		site.request(t, "http", site.secure, name, name+":"+portOf(site.secure), selectionResult{status: 400})
		site.request(t, "https", site.clear, name, name+":"+portOf(site.clear), selectionResult{status: noHTTPResponse})
		site.conflictingScheme(t, site.clear, "https", nil)
		site.conflictingScheme(t, site.secure, "http", site.wildcard)
	})
	// Negative controls. Passing reproduces the unsupported combination.
	// The requested name must remain isolated even if the wildcard is trusted.
	for _, policy := range []string{"default", "same-algorithm"} {
		t.Run(policy+"-borrows-wildcard", func(t *testing.T) {
			site := startSelectionSite(t, binary)
			ca := site.startPebble(t)
			site.apply(t, policy)
			release := ca.waitPending(t, time.Time{})
			site.http(t, autoName, 308, "", "https://"+autoName+":"+portOf(site.secure)+selectionURI)
			site.https(t, autoName, site.wildcard, 200, "exact")
			t.Log("UNSUPPORTED: pending exact SNI used wildcard certificate")
			release()
			issued := ca.waitCertificate(t, site, site.wildcard)
			site.https(t, autoName, issued, 200, "exact")
			if policy == "same-algorithm" && issued.PublicKeyAlgorithm != site.wildcard.PublicKeyAlgorithm {
				t.Fatal("expected two ECDSA certificates")
			}
		})
	}
	t.Run("automatic", func(t *testing.T) {
		site := startSelectionSite(t, binary)
		site.https(t, autoName, site.wildcard, 200, "wildcard")
		ca := site.startPebble(t)
		site.apply(t, "forced")
		release := ca.waitPending(t, time.Time{})
		site.http(t, autoName, 308, "", "https://"+autoName+":"+portOf(site.secure)+selectionURI)
		site.https(t, "other.selection.test", site.wildcard, 200, "wildcard")
		site.https(t, autoName, nil, noHTTPResponse, "")
		release()
		issued := ca.waitCertificate(t, site, nil)
		if issued.PublicKeyAlgorithm != x509.RSA || site.wildcard.PublicKeyAlgorithm != x509.ECDSA {
			t.Fatal("expected RSA exact and ECDSA wildcard certificates")
		}
		site.https(t, autoName, issued, 200, "exact")
		site.http(t, autoName, 308, "", "https://"+autoName+":"+portOf(site.secure)+selectionURI)
		site.apply(t, "dual")
		site.http(t, autoName, 200, "exact", "")
		site.https(t, autoName, issued, 200, "exact")
		site.https(t, "other.selection.test", site.wildcard, 200, "wildcard")
		site.apply(t, "disabled")
		disabled := time.Now()
		t.Logf("%s disabled", disabled.UTC())
		exact, wild := site.exactHits.Load(), site.wildHits.Load()
		site.http(t, autoName, 404, "", "")
		site.https(t, autoName, issued, 404, "")
		resume := ca.waitPending(t, disabled)
		site.http(t, autoName, 404, "", "")
		site.https(t, autoName, issued, 404, "")
		resume()
		renewed := ca.waitCertificate(t, site, issued)
		if !renewed.NotAfter.After(issued.NotAfter) {
			t.Fatal("expiry did not advance")
		}
		site.http(t, autoName, 404, "", "")
		site.https(t, autoName, renewed, 404, "")
		if exact != site.exactHits.Load() || wild != site.wildHits.Load() {
			t.Fatal("traffic reached backend during disabled renewal")
		}
		site.https(t, "other.selection.test", site.wildcard, 200, "wildcard")
	})
}

const autoName = "app.selection.test"

type selectionSite struct {
	clear, secure       string
	exactAddr, wildAddr string
	exactHits, wildHits atomic.Int64
	wildcard            *x509.Certificate
	roots               *x509.CertPool
	tag, directory      string
}

func startSelectionSite(t *testing.T, binary string) *selectionSite {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	site := &selectionSite{clear: caddyFrontend(t), secure: caddyFrontend(t), roots: x509.NewCertPool()}
	backend := func(name string, hits *atomic.Int64) string {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			fmt.Fprintf(w, "%s %s %s", name, r.Method, r.RequestURI)
		}))
		t.Cleanup(server.Close)
		return server.Listener.Addr().String()
	}
	site.exactAddr = backend("exact", &site.exactHits)
	site.wildAddr = backend("wildcard", &site.wildHits)
	site.wildcard = caddyTestCertificate(t, "wildcard", []string{"*.selection.test"}, nil)
	site.roots.AddCert(site.wildcard)
	config := site.config("wildcard")
	writeRecoveryFile(t, "current.json", []byte(config))
	runManagedCaddy(t, binary, dir, site.clear)
	site.tag = readCaddyRoot(t, caddyClient("admin.sock"), "wildcard", config)
	return site
}

func (s *selectionSite) apply(t *testing.T, step string) {
	t.Helper()
	config := s.config(step)
	admin := caddyClient("admin.sock")
	postCaddyRoot(t, admin, step, s.tag, config, 200)
	s.tag = readCaddyRoot(t, admin, step, config)
}

func (s *selectionSite) config(step string) string {
	var automation, automate, secureRoute, clearRoute, selection string
	if step != "wildcard" {
		keyType := "rsa2048"
		switch step {
		case "same-algorithm":
			keyType = "p256"
			selection = `{"match":{"sni":["app.selection.test"]},"certificate_selection":{"public_key_algorithm":"ecdsa"}},`
		case "forced", "dual", "disabled":
			selection = `{"match":{"sni":["app.selection.test"]},"certificate_selection":{"public_key_algorithm":"rsa"}},`
		case "default":
		default:
			panic("unknown selection scenario " + step)
		}
		automate = `"automate":["app.selection.test"],`
		automation = fmt.Sprintf(`,"policies":[{"renewal_window_ratio":0.75,"key_type":%[3]q,"issuers":[{
            "module":"acme","ca":%[1]q,"test_ca":%[1]q,"trusted_roots_pem_files":["pebble/cert.pem"],
            "challenges":{"bind_host":"127.0.0.1","http":{"alternate_port":%[2]s},"tls-alpn":{"disabled":true}}
        }]}]`, s.directory, portOf(s.clear), keyType)
		secureRoute = fmt.Sprintf(`{"match":[{"host":["app.selection.test"]}],"handle":[{"handler":"reverse_proxy","upstreams":[{"dial":%q}]}]},`, s.exactAddr)
		clearRoute = fmt.Sprintf(`{"match":[{"host":["app.selection.test"]}],"handle":[{"handler":"static_response","status_code":308,
            "headers":{"Location":["https://app.selection.test:%s{http.request.uri}"],"X-T03-Owner":["exact"]}}]},`, portOf(s.secure))
		if step == "dual" {
			clearRoute = secureRoute
		}
		if step == "disabled" {
			clearRoute = `{"match":[{"host":["app.selection.test"]}],"handle":[{"handler":"static_response","status_code":404}]},`
			secureRoute = clearRoute
		}
	}
	const guard = `{"match":[{"vars_regexp":{"{http.request.orig_uri}":{"pattern":"(?i)^%s://"}}},{"not":[{"vars":{"{http.request.port}":["{http.request.local.port}"]}}]}],"handle":[{"handler":"static_response","status_code":421}]}`
	clear := fmt.Sprintf(`{"listen":[%q],"automatic_https":{"disable":true},"routes":[%s,%s
        {"match":[{"host":["plain.selection.test"]}],"handle":[{"handler":"reverse_proxy","upstreams":[{"dial":%q}]}]},
        {"match":[{"host":["*.selection.test"]}],"handle":[{"handler":"static_response","status_code":308,
            "headers":{"Location":["https://{http.request.host}:%s{http.request.uri}"]}}]}
    ]}`, s.clear, fmt.Sprintf(guard, "https"), clearRoute, s.exactAddr, portOf(s.secure))
	secure := fmt.Sprintf(`{"listen":[%q],"automatic_https":{"disable":true},"protocols":["h1"],
        "strict_sni_host":true,"tls_connection_policies":[{"match":{"sni":["plain.selection.test"]},"drop":true},%s{}],
        "routes":[%s,%s
            {"match":[{"host":["*.selection.test"]}],"handle":[{"handler":"reverse_proxy","upstreams":[{"dial":%q}]}]}
        ]
    }`, s.secure, selection, fmt.Sprintf(guard, "http"), secureRoute, s.wildAddr)
	return fmt.Sprintf(`{
        "admin":{"listen":"unix/admin.sock","config":{"persist":false}},
        "apps":{
            "tls":{"automation":{"renew_interval":"1s"%s},"certificates":{%s"load_files":[{"certificate":"wildcard/cert.pem","key":"wildcard/key.pem"}]}},
            "http":{"servers":{"clear":%s,"secure":%s}}
        }
    }`, automation, automate, clear, secure)
}

type selectionResult struct {
	cert     *x509.Certificate
	status   int
	backend  string
	location string
}

const noHTTPResponse = 0
const selectionURI = "/Docs/a%2Fb?x=2&x=1"

func (s *selectionSite) http(t *testing.T, host string, status int, backend, location string) {
	t.Helper()
	s.request(t, "http", s.clear, host, host+":"+portOf(s.clear), selectionResult{status: status, backend: backend, location: location})
}

func portOf(addr string) string {
	_, port, _ := net.SplitHostPort(addr)
	return port
}

func (s *selectionSite) https(t *testing.T, host string, cert *x509.Certificate, status int, backend string) {
	t.Helper()
	s.request(t, "https", s.secure, host, host+":"+portOf(s.secure), selectionResult{cert: cert, status: status, backend: backend})
}

func (s *selectionSite) handshake(addr, host string) (*x509.Certificate, error) {
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 3 * time.Second}, "tcp", addr, &tls.Config{RootCAs: s.roots, ServerName: host})
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	state := conn.ConnectionState()
	if state.DidResume {
		return nil, fmt.Errorf("resumed TLS session")
	}
	return state.PeerCertificates[0], nil
}

func (s *selectionSite) verifyLocal(t *testing.T, addr, host string, cert *x509.Certificate) {
	t.Helper()
	leaf, err := s.handshake(addr, host)
	if err != nil {
		t.Logf("local %s SNI=%s error=%v", addr, host, err)
		var header tls.RecordHeaderError
		if addr == s.clear {
			if !errors.As(err, &header) || string(header.RecordHeader[:]) != "HTTP/" {
				t.Fatal(err)
			}
		} else if cert != nil || !strings.Contains(err.Error(), "remote error: tls: internal error") {
			t.Fatalf("unexpected local handshake: %v", err)
		}
	} else {
		t.Logf("local %s SNI=%s leaf=%x SAN=%s key=%s issuer=%q validity=%s to %s", addr, host, sha256.Sum256(leaf.Raw), leaf.DNSNames, leaf.PublicKeyAlgorithm, leaf.Issuer, leaf.NotBefore, leaf.NotAfter)
		if cert == nil || !leaf.Equal(cert) {
			t.Fatal("unexpected local certificate")
		}
	}
}

func verifySelectionEntry(t *testing.T, state *tls.ConnectionState, host string, cert *x509.Certificate) {
	t.Helper()
	if state == nil || len(state.PeerCertificates) == 0 {
		t.Fatal("missing entry certificate")
	}
	leaf := state.PeerCertificates[0]
	t.Logf("entry SNI=%s leaf=%x verified=%t resumed=%t", state.ServerName, sha256.Sum256(leaf.Raw), len(state.VerifiedChains) > 0, state.DidResume)
	if state.ServerName != host || state.DidResume || len(state.VerifiedChains) == 0 || cert == nil || !leaf.Equal(cert) {
		t.Fatal("unexpected entry certificate")
	}
}

func (s *selectionSite) request(t *testing.T, scheme, addr, host, authority string, want selectionResult) {
	t.Helper()
	beforeExact, beforeWild := s.exactHits.Load(), s.wildHits.Load()
	if scheme == "https" {
		s.verifyLocal(t, addr, host, want.cert)
	}
	client := caddyClient("")
	tr := client.Transport.(*http.Transport)
	tr.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, addr)
	}
	tr.TLSClientConfig = &tls.Config{RootCAs: s.roots}
	req, err := http.NewRequest("GET", scheme+"://"+host+":"+portOf(addr)+selectionURI, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = authority
	resp, err := client.Do(req)
	if err == nil {
		defer resp.Body.Close()
	}
	exact, wild := s.exactHits.Load()-beforeExact, s.wildHits.Load()-beforeWild
	t.Logf("%s entry %s -> %s Host=%s backend delta exact=%d wildcard=%d", time.Now().UTC(), req.URL, addr, authority, exact, wild)
	var wantExact, wantWild int64
	switch want.backend {
	case "exact":
		wantExact = 1
	case "wildcard":
		wantWild = 1
	case "":
	default:
		t.Fatalf("unknown backend %q", want.backend)
	}
	if exact != wantExact || wild != wantWild {
		t.Fatalf("expected backend %q", want.backend)
	}
	if err != nil {
		t.Logf("entry TLS: %v", err)
		if addr == s.clear && scheme == "https" && errors.Is(err, http.ErrSchemeMismatch) {
			return
		}
		if want.status != noHTTPResponse || !strings.Contains(err.Error(), "remote error: tls: internal error") {
			t.Fatal(err)
		}
		return
	}
	if scheme == "https" {
		verifySelectionEntry(t, resp.TLS, host, want.cert)
	}
	if host == autoName && want.status == 308 && resp.Header.Get("X-T03-Owner") != "exact" {
		t.Fatal("missing exact redirect")
	}
	body, err := io.ReadAll(resp.Body)
	t.Logf("response=%d Location=%q redirect-owner=%q body=%q", resp.StatusCode, resp.Header.Values("Location"), resp.Header.Get("X-T03-Owner"), body)
	locations := resp.Header.Values("Location")
	if (want.location == "" && len(locations) != 0) || (want.location != "" && (len(locations) != 1 || locations[0] != want.location)) {
		t.Fatalf("want Location %q", want.location)
	}
	if err != nil || resp.StatusCode != want.status || want.backend != "" && string(body) != want.backend+" GET "+selectionURI {
		t.Fatalf("want status=%d backend=%q, read error=%v", want.status, want.backend, err)
	}
}

type selectionCA struct {
	admin   string
	client  *http.Client
	pending chan *selectionChallenge
}

type selectionChallenge struct {
	requested time.Time
	hash      [32]byte
	release   chan struct{}
}

func (s *selectionSite) startPebble(t *testing.T) *selectionCA {
	t.Helper()
	binary := os.Getenv("YCY_PEBBLE_BIN")
	if binary == "" {
		t.Skip("set YCY_PEBBLE_BIN to the absolute path of pebble beside pebble-challtestsrv")
	}
	if !filepath.IsAbs(binary) {
		t.Fatal("YCY_PEBBLE_BIN must be absolute")
	}
	ca := &selectionCA{client: caddyClient(""), admin: "https://" + caddyFrontend(t), pending: make(chan *selectionChallenge)}
	// Pebble validates from multiple perspectives. Hold all requests for
	// the same challenge until the client has probed this phase.
	var gates sync.Map
	ctx := t.Context()
	relay := httputil.NewSingleHostReverseProxy(&url.URL{Scheme: "http", Host: s.clear})
	relay.Transport = &http.Transport{DisableKeepAlives: true}
	challenge := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Hostname() != "" || !strings.HasPrefix(r.URL.Path, "/.well-known/acme-challenge/") || !strings.HasPrefix(r.Host, autoName+":") {
			http.Error(w, "unexpected challenge", 400)
			return
		}
		key := sha256.Sum256([]byte(r.URL.Path))
		gate := &selectionChallenge{requested: time.Now(), hash: key, release: make(chan struct{})}
		if stored, loaded := gates.LoadOrStore(key, gate); loaded {
			gate = stored.(*selectionChallenge)
		} else {
			select {
			case ca.pending <- gate:
			case <-ctx.Done():
				return
			}
		}
		select {
		case <-gate.release:
		case <-ctx.Done():
			return
		case <-r.Context().Done():
			return
		}
		r.Host = autoName + ":" + portOf(s.clear)
		relay.ServeHTTP(w, r)
	}))
	t.Cleanup(challenge.Close)
	root := caddyTestCertificate(t, "pebble", nil, []net.IP{net.ParseIP("127.0.0.1")})
	trust := x509.NewCertPool()
	trust.AddCert(root)
	ca.client.Transport.(*http.Transport).TLSClientConfig = &tls.Config{RootCAs: trust}
	dns, acme := caddyFrontend(t), caddyFrontend(t)
	s.directory = "https://" + acme + "/dir"
	config := fmt.Sprintf(`{"pebble":{
        "listenAddress":%q,"managementListenAddress":%q,"certificate":"pebble/cert.pem","privateKey":"pebble/key.pem",
        "httpPort":%d,"keyAlgorithm":"ecdsa","profiles":{"default":{"description":"T03","validityPeriod":30}}
    }}`, acme, strings.TrimPrefix(ca.admin, "https://"), challenge.Listener.Addr().(*net.TCPAddr).Port)
	writeRecoveryFile(t, "pebble.json", []byte(config))
	t.Logf("Pebble DNS=%s HTTP-01 relay=%s -> %s config=%s", dns, challenge.URL, s.clear, config)
	start := func(path string, args ...string) {
		info, err := buildinfo.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var logs bytes.Buffer
		cmd := exec.CommandContext(t.Context(), path, args...)
		cmd.Stdout = &logs
		cmd.Stderr = &logs
		cmd.Env = []string{"PEBBLE_VA_NOSLEEP=1", "PEBBLE_AUTHZREUSE=0", "PEBBLE_WFE_NONCEREJECT=0"}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s %s %s pid=%d", info.Path, info.Main.Version, info.Main.Sum, cmd.Process.Pid)
		t.Cleanup(func() {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			if t.Failed() {
				t.Logf("%s: %s", info.Path, &logs)
			}
		})
	}
	start(filepath.Join(filepath.Dir(binary), "pebble-challtestsrv"), "-dnsserver", dns, "-management", caddyFrontend(t), "-defaultIPv6=", "-http01=", "-https01=", "-tlsalpn01=", "-doh=")
	start(binary, "-config", "pebble.json", "-dnsserver", dns)
	deadline := time.Now().Add(5 * time.Second)
	for {
		resp, err := ca.client.Get(ca.admin + "/roots/0")
		if err == nil {
			defer resp.Body.Close()
			data, err := io.ReadAll(resp.Body)
			if err != nil || resp.StatusCode != 200 || !s.roots.AppendCertsFromPEM(data) {
				t.Fatalf("Pebble root unavailable: %v", err)
			}
			return ca
		}
		if time.Now().After(deadline) {
			t.Fatal(err)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func (ca *selectionCA) waitPending(t *testing.T, after time.Time) func() {
	t.Helper()
	select {
	case gate := <-ca.pending:
		t.Logf("%s HTTP-01 pending for %s path sha256=%x", gate.requested.UTC(), autoName, gate.hash)
		if gate.requested.Before(after) {
			t.Fatal("challenge started before disable was confirmed")
		}
		return func() {
			t.Logf("%s releasing HTTP-01 for %s", time.Now().UTC(), autoName)
			close(gate.release)
		}
	case <-time.After(35 * time.Second):
		t.Fatal("no new HTTP-01 validation request")
		return nil
	}
}

func (ca *selectionCA) waitCertificate(t *testing.T, s *selectionSite, previous *x509.Certificate) *x509.Certificate {
	t.Helper()
	deadline := time.Now().Add(40 * time.Second)
	for {
		leaf, err := s.handshake(s.secure, autoName)
		// Until issuance only the explicitly observed previous leaf is allowed.
		// With no previous leaf, the isolated name must keep rejecting TLS.
		if err != nil && (previous != nil || !strings.Contains(err.Error(), "remote error: tls: internal error")) {
			t.Fatalf("unexpected handshake while waiting for %s: %v", autoName, err)
		}
		if err == nil && (previous == nil || !previous.Equal(leaf)) {
			if len(leaf.DNSNames) != 1 || leaf.DNSNames[0] != autoName {
				t.Fatalf("unexpected certificate while waiting for %s: SAN=%s leaf=%x", autoName, leaf.DNSNames, sha256.Sum256(leaf.Raw))
			}
			resp, err := ca.client.Get(ca.admin + "/cert-status-by-serial/" + leaf.SerialNumber.Text(16))
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			var record struct{ Status, Certificate string }
			if err := json.NewDecoder(resp.Body).Decode(&record); err != nil {
				t.Fatal(err)
			}
			block, _ := pem.Decode([]byte(record.Certificate))
			if resp.StatusCode != 200 || record.Status != "Valid" || block == nil || !bytes.Equal(block.Bytes, leaf.Raw) {
				t.Fatal("leaf not confirmed by Pebble")
			}
			t.Logf("%s Pebble serial=%x status=%s leaf=%x", time.Now().UTC(), leaf.SerialNumber, record.Status, sha256.Sum256(leaf.Raw))
			return leaf
		}
		if time.Now().After(deadline) {
			t.Fatalf("no new certificate for %s: %v", autoName, err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// Use absolute-form targets so that the declared scheme disagrees with
// the transport while Host and port still agree with the listener.
func (s *selectionSite) conflictingScheme(t *testing.T, addr, declared string, cert *x509.Certificate) {
	t.Helper()
	const name = "other.selection.test"
	var conn net.Conn
	var err error
	if cert == nil {
		conn, err = net.DialTimeout("tcp", addr, 3*time.Second)
	} else {
		s.verifyLocal(t, addr, name, cert)
		entry, err := tls.DialWithDialer(&net.Dialer{Timeout: 3 * time.Second}, "tcp", addr, &tls.Config{ServerName: name, RootCAs: s.roots})
		if err != nil {
			t.Fatal(err)
		}
		conn = entry
		state := entry.ConnectionState()
		verifySelectionEntry(t, &state, name, cert)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	url := declared + "://" + name + ":" + portOf(addr) + selectionURI
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := req.WriteProxy(conn); err != nil {
		t.Fatal(err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(conn), req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	t.Logf("GET %s -> %s status=%d Location=%q exact=%d wildcard=%d", url, addr, resp.StatusCode, resp.Header.Values("Location"), s.exactHits.Load(), s.wildHits.Load())
	if resp.StatusCode != 421 || len(resp.Header.Values("Location")) != 0 || s.exactHits.Load() != 0 || s.wildHits.Load() != 0 {
		t.Fatal("conflicting scheme was not rejected")
	}
}
