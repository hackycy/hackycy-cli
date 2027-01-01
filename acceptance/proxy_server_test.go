//go:build acceptance

package acceptance

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func proxyFixture(t *testing.T) (string, string, []string) {
	t.Helper()
	dir := t.TempDir()
	env := environmentWith(map[string]string{
		"HOME": dir, "USERPROFILE": dir, "XDG_STATE_HOME": dir, "LOCALAPPDATA": dir,
		"YCY_LOG_LEVEL": "info", "YCY_LOG_FORMAT": "text",
	})
	return buildDiffStandaloneBinary(t), dir, env
}

func TestProxyServerForeground(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("signal fixture uses Unix process delivery")
	}
	binary, dir, env := proxyFixture(t)
	args := []string{"proxy", "server", "--port", "0", "--log-format=json", "--state-dir", "secret-state",
		"--instance-dir", "secret-instances", "--caddy-admin", "http://127.0.0.1:1"}
	rejectProxyServer(t, binary, dir, env, "--caddy-admin", append(args, "--caddy-admin", "http://user:secret@127.0.0.1:2019")...)
	process := startDiffStandalone(t, binary, dir, env, args...)
	console, agent := proxyStartup(t, process)
	if console.Scheme != "http" || console.Hostname() != "127.0.0.1" || agent != "disabled" {
		t.Fatalf("unexpected endpoints %s, Agent %s", console, agent)
	}
	rejectProxyServer(t, binary, dir, env, "state directory", args...)
	checkProxyConsole(t, console.String())
	if err := process.command.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	if err := waitForDiffProcess(t, process); err != nil {
		t.Fatalf("interrupt: %v, stderr %s", err, process.stderr)
	}
	for line := range process.lines {
		if strings.Contains(line, "secret") {
			t.Fatal("sensitive value in command output")
		}
	}
	logs := process.stderr.String()
	if strings.Contains(logs, "secret") || !strings.Contains(logs, "Proxy server started") || !strings.Contains(logs, "Proxy server stopped") {
		t.Fatalf("unexpected logs %q", logs)
	}
	for line := range strings.Lines(logs) {
		if !json.Valid([]byte(line)) {
			t.Fatalf("expected JSON diagnostics, got %q", line)
		}
	}
	reopened, err := net.Listen("tcp", console.Host)
	if err != nil {
		t.Fatalf("rebind after interrupt: %v", err)
	}
	reopened.Close()

	// The management entry remains available while Caddy has no socket.
	socketDir := filepath.Join(dir, "caddy")
	if err := os.Mkdir(socketDir, 0700); err != nil {
		t.Fatal(err)
	}
	restartArgs := append(args, "--port", console.Port(), "--caddy-admin", "unix://"+filepath.Join(socketDir, "admin.sock"))
	restarted := startDiffStandalone(t, binary, dir, env, restartArgs...)
	second, _ := proxyStartup(t, restarted)
	checkProxyConsole(t, second.String())
	if err := restarted.command.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	if err := waitForDiffProcess(t, restarted); err != nil {
		t.Fatal(err)
	}
}

func proxyStartup(t *testing.T, process runningDiffStandalone) (*url.URL, string) {
	t.Helper()
	deadline := time.After(15 * time.Second)
	var bind string
	var console *url.URL
	for {
		select {
		case line, ok := <-process.lines:
			if !ok {
				err := process.command.Wait()
				t.Fatalf("exited before startup: %v, stderr %s", err, process.stderr)
			}
			if strings.Contains(line, "secret") {
				t.Fatalf("sensitive value in startup: %q", line)
			}
			switch {
			case strings.HasPrefix(line, "Bind: "):
				bind = strings.TrimPrefix(line, "Bind: ")
			case strings.HasPrefix(line, "Console: "):
				var err error
				console, err = url.Parse(strings.TrimPrefix(line, "Console: "))
				if err != nil {
					t.Fatal(err)
				}
			case strings.HasPrefix(line, "Agent: "):
				if console == nil || console.Port() == "" || console.Port() == "0" || !strings.HasSuffix(bind, ":"+console.Port()) {
					t.Fatalf("bind %q, console %v", bind, console)
				}
				return console, strings.TrimPrefix(line, "Agent: ")
			}
		case <-deadline:
			t.Fatal("timed out waiting for proxy server startup")
		}
	}
}

func checkProxyHTTP(t *testing.T, client *http.Client, endpoint string, want int) {
	t.Helper()
	response, err := client.Get(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != want {
		t.Fatalf("GET %s returned %d, want %d", endpoint, response.StatusCode, want)
	}
}

func rejectProxyServer(t *testing.T, binary, dir string, env []string, want string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir, cmd.Env = dir, env
	out, err := cmd.CombinedOutput()
	if exitCode(err) != 1 || !strings.Contains(string(out), want) || strings.Contains(string(out), "secret") || strings.Contains(string(out), "Proxy server started") {
		t.Fatalf("expected refusal containing %q, got %v, %s", want, err, out)
	}
}

func TestProxyServerHTTPS(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("signal fixture uses Unix process delivery")
	}
	binary, dir, env := proxyFixture(t)
	args := []string{"proxy", "server", "-a", "0.0.0.0", "-p", "0", "--state-dir", "secret-state", "--quiet"}
	rejectProxyServer(t, binary, dir, env, "HTTPS", args...)
	certDir := filepath.Join(dir, "secret-state", "https")
	cert := caddyTestCertificate(t, certDir, nil, []net.IP{net.IPv4(127, 0, 0, 1)})
	process := startDiffStandalone(t, binary, dir, env, args...)
	console, agent := proxyStartup(t, process)
	if console.Scheme != "https" || console.Hostname() != "127.0.0.1" || agent != "disabled" {
		t.Fatalf("unexpected endpoints %s, Agent %s", console, agent)
	}
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	client := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}}
	defer client.CloseIdleConnections()
	checkProxyHTTP(t, client, console.String(), http.StatusOK)
	plain := &http.Client{Timeout: 3 * time.Second}
	if r, err := plain.Get("http://" + console.Host); err == nil {
		r.Body.Close()
		if r.StatusCode != http.StatusBadRequest {
			t.Fatalf("served plain HTTP on management TLS port: %d", r.StatusCode)
		}
	}
	if err := process.command.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	if err := waitForDiffProcess(t, process); err != nil || process.stderr.Len() != 0 {
		t.Fatalf("quiet exit = %v, stderr %q", err, process.stderr)
	}
	if err := os.WriteFile(filepath.Join(certDir, "key.pem"), []byte("secret invalid key"), 0600); err != nil {
		t.Fatal(err)
	}
	rejectProxyServer(t, binary, dir, env, "HTTPS", args...)
}

func TestProxyServerAgentMTLS(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("signal fixture uses Unix process delivery")
	}
	binary, dir, env := proxyFixture(t)
	args := []string{"proxy", "server", "--state-dir", "state", "-p", "0", "--agent-listen", "127.0.0.1:0"}
	rejectProxyServer(t, binary, dir, env, "Agent mTLS", args...)
	agent := filepath.Join(dir, "state", "agent")
	roots, identity := agentCertificates(t, agent)
	process := startDiffStandalone(t, binary, dir, env, args...)
	console, listener := proxyStartup(t, process)
	addr, ok := strings.CutPrefix(listener, "mTLS ")
	if !ok || addr == console.Host || !strings.HasPrefix(addr, "127.0.0.1:") {
		t.Fatalf("expected an independent Agent listener, got %q", listener)
	}
	checkProxyHTTP(t, &http.Client{Timeout: 3 * time.Second}, console.String(), http.StatusOK)
	_, other := agentCertificates(t, filepath.Join(dir, "untrusted"))
	for _, test := range []struct {
		certs   []tls.Certificate
		trusted bool
	}{
		{nil, false}, {[]tls.Certificate{other}, false}, {[]tls.Certificate{identity}, true},
	} {
		config := &tls.Config{RootCAs: roots, Certificates: test.certs}
		client := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{TLSClientConfig: config}}
		defer client.CloseIdleConnections()
		if test.trusted {
			// The Agent endpoint never serves the management page.
			checkProxyHTTP(t, client, "https://"+addr+"/", http.StatusNotFound)
		} else if response, err := client.Get("https://" + addr + "/"); err == nil {
			response.Body.Close()
			t.Fatalf("unauthenticated Agent request reached HTTP: %d", response.StatusCode)
		}
	}
	if err := process.command.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	if err := waitForDiffProcess(t, process); err != nil || strings.Contains(process.stderr.String(), "secret") {
		t.Fatalf("Agent shutdown: %v, stderr %s", err, process.stderr)
	}
	listenerAfter, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer listenerAfter.Close()
	rejectProxyServer(t, binary, dir, env, "Agent listener", append(args, "--agent-listen", addr)...)
}

func agentCertificates(t *testing.T, dir string) (*x509.CertPool, tls.Certificate) {
	t.Helper()
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	issue := func(parent *tls.Certificate, usage x509.ExtKeyUsage) (tls.Certificate, []byte, []byte) {
		t.Helper()
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		template := &x509.Certificate{
			Subject: pkix.Name{CommonName: "secret"}, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour),
			KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{usage},
			IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)},
		}
		if parent == nil {
			template.IsCA, template.BasicConstraintsValid = true, true
			template.KeyUsage, template.ExtKeyUsage = x509.KeyUsageCertSign, nil
			parent = &tls.Certificate{Leaf: template, PrivateKey: key}
		}
		der, err := x509.CreateCertificate(rand.Reader, template, parent.Leaf, &key.PublicKey, parent.PrivateKey)
		if err != nil {
			t.Fatal(err)
		}
		cert, err := x509.ParseCertificate(der)
		if err != nil {
			t.Fatal(err)
		}
		rawKey, err := x509.MarshalECPrivateKey(key)
		if err != nil {
			t.Fatal(err)
		}
		return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: cert},
			pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
			pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: rawKey})
	}
	ca, root, _ := issue(nil, x509.ExtKeyUsageAny)
	_, cert, key := issue(&ca, x509.ExtKeyUsageServerAuth)
	client, _, _ := issue(&ca, x509.ExtKeyUsageClientAuth)
	writeRecoveryFile(t, filepath.Join(dir, "ca.pem"), root)
	writeRecoveryFile(t, filepath.Join(dir, "cert.pem"), cert)
	writeRecoveryFile(t, filepath.Join(dir, "key.pem"), key)
	roots := x509.NewCertPool()
	roots.AddCert(ca.Leaf)
	return roots, client
}

func TestProxyServerExitPreservesCaddy(t *testing.T) {
	caddy := caddyBinary(t)
	if runtime.GOOS == "windows" {
		t.Skip("requires Unix socket permissions and SIGTERM")
	}
	binary, dir, env := proxyFixture(t)
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	frontend := caddyFrontend(t)
	config := caddyConfig("local", frontend, caddyBackend(t, "V10"))
	writeRecoveryFile(t, "current.json", []byte(config))
	runManagedCaddy(t, caddy, dir, frontend)
	if err := os.Chmod("admin.sock", 0600); err != nil {
		t.Fatal(err)
	}
	admin := caddyClient("admin.sock")
	before := readCaddyRoot(t, admin, "before", config)
	process := startDiffStandalone(t, binary, dir, env, "proxy", "server", "-p", "0",
		"--caddy-admin", "unix://"+filepath.Join(dir, "admin.sock"))
	console, _ := proxyStartup(t, process)
	checkProxyHTTP(t, &http.Client{Timeout: 3 * time.Second}, console.String(), http.StatusOK)
	probeCaddy(t, frontend, "running", "V10")
	if err := process.command.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err := waitForDiffProcess(t, process); err != nil {
		t.Fatalf("SIGTERM: %v, stderr %s", err, process.stderr)
	}
	probeCaddy(t, frontend, "after", "V10")
	if after := readCaddyRoot(t, admin, "after", config); before != after {
		t.Fatalf("Caddy root changed: %s -> %s", before, after)
	}
}
