//go:build acceptance

package acceptance

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"testing"
	"time"
)

const recoveryHost = "recovery.test"

func TestCaddyRecoveryRestart(t *testing.T) {
	binary := caddyBinary(t)
	logCaddyBuild(t, binary, t.TempDir())

	for _, scenario := range []string{"restore", "lost-recorded", "lost-unknown"} {
		t.Run(scenario, func(t *testing.T) {
			instance := switchToV11(t, binary)
			runCaddyWriter(t, scenario, instance.tag, instance.v10)
			if scenario != "restore" {
				evidence, err := os.ReadFile("restore.executed")
				switch {
				case os.IsNotExist(err):
					t.Log("no local execution record, defer observation until restart")
					if scenario != "lost-unknown" {
						t.Fatal("missing record for the conditional restore")
					}
				case err != nil:
					t.Fatal(err)
				default:
					t.Logf("execution record: %s", evidence)
					want := fmt.Sprintf("POST /config/ If-Match=%s target=%x status=200", instance.tag, sha256.Sum256([]byte(instance.v10.config)))
					if scenario != "lost-recorded" || string(evidence) != want {
						t.Fatal("unexpected execution evidence")
					}
				}
			}
			if scenario != "lost-unknown" {
				instance.v10.verify(t, "restored")
			}
			instance.stop()
			instance.checkDisk(t, instance.v10, instance.v10.record)
			runManagedCaddy(t, binary, instance.dir, instance.v10.frontend)
			instance.v10.verify(t, "restarted")
			if scenario == "lost-unknown" {
				t.Log("V10 restart confirmed, restore execution unknown")
			}
		})
	}

	for _, scenario := range []string{"before-rename", "after-rename", "committed", "unwritable", "foreign-owner"} {
		t.Run(scenario, func(t *testing.T) {
			instance := switchToV11(t, binary)
			runCaddyWriter(t, scenario, instance.tag, instance.v11)
			instance.v11.verify(t, "writer-gone")
			instance.stop()
			want := instance.v11
			if scenario == "unwritable" {
				want = instance.v10
			}
			if scenario == "before-rename" {
				want = instance.v10
				pending, err := os.ReadFile("next.json")
				if err != nil || string(pending) != instance.v11.config {
					t.Fatal("expected staged V11 alongside V10")
				}
			}
			record := want.record
			switch scenario {
			case "after-rename":
				record = instance.v10.record
			case "foreign-owner":
				record = fmt.Appendf(nil, "instance=B revision=V11 config=%x leaf=%x",
					sha256.Sum256([]byte(want.config)), sha256.Sum256(want.cert.Raw))
			}
			instance.checkDisk(t, want, record)
			// For inconsistent records this is a bare Caddy control only.
			// Deployment must block it before exec.
			runManagedCaddy(t, binary, instance.dir, want.frontend)
			want.verify(t, "restarted")
		})
	}
	t.Run("substituted-pair", func(t *testing.T) {
		instance := switchToV11(t, binary)
		runCaddyWriter(t, "committed", instance.tag, instance.v11)
		instance.checkDisk(t, instance.v11, instance.v11.record)
		for _, name := range []string{"cert.pem", "key.pem"} {
			body, err := os.ReadFile("V10/" + name)
			if err != nil {
				t.Fatal(err)
			}
			writeRecoveryFile(t, "V11/"+name, body)
		}
		instance.v11.verify(t, "after-substitution")
		instance.stop()
		runManagedCaddy(t, binary, instance.dir, instance.v11.frontend)
		mixed := instance.v11
		mixed.cert = instance.v10.cert
		mixed.verify(t, "restarted-with-V10-pair")
	})
	for _, tc := range []struct {
		fault     string
		rejection string
	}{
		{"missing-key", "V11/key.pem: no such file or directory"},
		{"corrupt-cert", "failed to find any PEM data"},
		{"mismatched-key", "private key does not match public key"},
		{"missing-current", "current.json: no such file or directory"},
		{"corrupt-current", "unexpected end of JSON input"},
	} {
		t.Run(tc.fault, func(t *testing.T) {
			instance := switchToV11(t, binary)
			runCaddyWriter(t, "committed", instance.tag, instance.v11)
			instance.checkDisk(t, instance.v11, instance.v11.record)
			switch tc.fault {
			case "missing-current":
				if err := os.Remove("current.json"); err != nil {
					t.Fatal(err)
				}
			case "missing-key":
				if err := os.Remove("V11/key.pem"); err != nil {
					t.Fatal(err)
				}
			case "corrupt-current":
				writeRecoveryFile(t, "current.json", []byte(`{"apps":`))
			case "corrupt-cert":
				writeRecoveryFile(t, "V11/cert.pem", []byte("damaged certificate"))
			case "mismatched-key":
				key, err := os.ReadFile("V10/key.pem")
				if err != nil {
					t.Fatal(err)
				}
				writeRecoveryFile(t, "V11/key.pem", key)
			}
			instance.v11.verify(t, "after-damage")
			instance.stop()
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			cmd := caddyCommand(ctx, binary, instance.dir, "run", "--config", "current.json")
			out, err := cmd.CombinedOutput()
			t.Logf("bare caddy run --config current.json %v: %s", err, out)
			if ctx.Err() != nil || exitCode(err) <= 0 || !bytes.Contains(out, []byte(tc.rejection)) {
				t.Fatalf("expected Caddy startup rejection for %s", tc.fault)
			}
			conn, err := net.DialTimeout("tcp", instance.v11.frontend, time.Second)
			if err == nil {
				conn.Close()
				t.Fatal("unexpected listener after startup rejection")
			}
			t.Logf("client after rejection: %v", err)
		})
	}
}

type recoveryInstance struct {
	dir, tag string
	v10, v11 recoveryRevision
	stop     func()
}

func switchToV11(t *testing.T, binary string) recoveryInstance {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	t.Logf("%s instance=A", time.Now().UTC().Format(time.RFC3339Nano))
	frontend := caddyFrontend(t)
	v10 := prepareRevision(t, "V10", frontend)
	v11 := prepareRevision(t, "V11", frontend)
	writeRecoveryFile(t, "current.json", []byte(v10.config))
	writeRecoveryFile(t, "committed", v10.record)
	stop := runManagedCaddy(t, binary, dir, frontend)
	tag := v10.verify(t, "baseline")
	runCaddyWriter(t, "switch", tag, v11)
	fresh := v11.verify(t, "switched")
	return recoveryInstance{dir, fresh, v10, v11, stop}
}

// A fixture record, not a production persistence protocol. Compare with
// independent, known-good bytes retained by the test before any fault.
func (i recoveryInstance) checkDisk(t *testing.T, want recoveryRevision, expectedRecord []byte) {
	t.Helper()
	current, err := os.ReadFile("current.json")
	if err != nil || string(current) != want.config {
		t.Fatalf("expected current.json=%s, read error=%v", want.name, err)
	}
	record, err := os.ReadFile("committed")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("current.json=%s SHA256=%x committed=%s", want.name, sha256.Sum256(current), record)
	if !bytes.Equal(record, expectedRecord) {
		t.Fatal("unexpected commit record")
	}
	if !bytes.Equal(record, want.record) {
		t.Log("deployment must reject inconsistent commit, testing bare Caddy separately")
	}
	for _, r := range []recoveryRevision{i.v10, i.v11} {
		manifest, err := os.ReadFile(r.name + "/manifest")
		if err != nil || !bytes.Equal(manifest, r.record) {
			t.Fatalf("changed %s manifest: %v", r.name, err)
		}
		config, err := os.ReadFile(r.name + "/config.json")
		if err != nil || string(config) != r.config {
			t.Fatalf("changed %s config", r.name)
		}
		pair, err := tls.LoadX509KeyPair(r.name+"/cert.pem", r.name+"/key.pem")
		if err != nil || !bytes.Equal(pair.Certificate[0], r.cert.Raw) {
			t.Fatalf("changed %s dependencies: %v", r.name, err)
		}
	}
}

// Only the child writes to Caddy. The parent stays alive as a read-only
// observer and backend, so it can probe the service after the writer exits.
func runCaddyWriter(t *testing.T, step, tag string, target recoveryRevision) {
	t.Helper()
	if t.Failed() {
		t.FailNow()
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestCaddyRecoveryWriter$", "-test.v")
	cmd.Env = []string{"YCY_TEST_CADDY_WRITE=" + step, "IF_MATCH=" + tag, "TARGET=" + target.name}
	out, err := cmd.CombinedOutput()
	if cmd.ProcessState == nil {
		t.Fatal(err)
	}
	t.Logf("%s writer pid=%d exited: %s", step, cmd.ProcessState.Pid(), out)
	if step == "unwritable" && !bytes.Contains(out, []byte("cannot update startup file")) {
		t.Fatal("no evidence of write failure")
	}
	if err != nil || !bytes.Contains(out, []byte("--- PASS: TestCaddyRecoveryWriter")) {
		t.Fatalf("%s writer failed: %v", step, err)
	}
}

func TestCaddyRecoveryWriter(t *testing.T) {
	step := os.Getenv("YCY_TEST_CADDY_WRITE")
	if step == "" {
		t.Skip("only run as the isolated recovery test subprocess")
	}
	tag := os.Getenv("IF_MATCH")
	target := os.Getenv("TARGET")
	config, err := os.ReadFile(target + "/config.json")
	if err != nil {
		t.Fatal(err)
	}
	switch step {
	case "unwritable":
		if err := os.Chmod(".", 0500); err != nil {
			t.Fatal(err)
		}
		err := os.WriteFile("next.json", config, 0600)
		if reset := os.Chmod(".", 0700); reset != nil {
			t.Fatal(reset)
		}
		if !os.IsPermission(err) {
			t.Fatalf("expected permission denied, got %v (run as an unprivileged user)", err)
		}
		t.Logf("cannot update startup file: %v", err)
		return
	case "before-rename", "after-rename", "committed", "foreign-owner":
		writeRecoveryFile(t, "next.json", config)
		if step == "before-rename" {
			return
		}
		if err := os.Rename("next.json", "current.json"); err != nil {
			t.Fatal(err)
		}
		if step == "after-rename" {
			return
		}
		record, err := os.ReadFile(target + "/manifest")
		if err != nil {
			t.Fatal(err)
		}
		if step == "foreign-owner" {
			record = bytes.Replace(record, []byte("instance=A"), []byte("instance=B"), 1)
		}
		writeRecoveryFile(t, "committed", record)
	case "switch", "restore":
		postCaddyRoot(t, caddyClient("admin.sock"), step, tag, string(config), http.StatusOK)
	case "lost-recorded", "lost-unknown":
		admin := caddyClient("admin.sock")
		// The witness drains Caddy's complete response, but the writer
		// only receives EOF. Only one case preserves local execution proof.
		witness := admin.Transport
		completed := false
		admin.Transport = recoveryTransport(func(req *http.Request) (*http.Response, error) {
			resp, err := witness.RoundTrip(req)
			if err != nil {
				return nil, err
			}
			defer resp.Body.Close()
			if _, err := io.Copy(io.Discard, resp.Body); err != nil || resp.StatusCode != http.StatusOK {
				t.Fatalf("restore incomplete: status=%d err=%v", resp.StatusCode, err)
			}
			t.Logf("witness: POST /config/ If-Match=%s -> 200, dropping response", tag)
			if step == "lost-recorded" {
				record := fmt.Appendf(nil, "%s %s If-Match=%s target=%x status=%d", req.Method, req.URL.Path, req.Header.Get("If-Match"), sha256.Sum256(config), resp.StatusCode)
				writeRecoveryFile(t, "restore.executed", record)
			}
			completed = true
			return nil, io.EOF
		})
		_, err := admin.Do(caddyRootRequest(t, tag, string(config)))
		if !completed || !errors.Is(err, io.EOF) {
			t.Fatalf("expected receipt loss after completed POST, got %v", err)
		}
		t.Logf("writer: %v, result unknown", err)
	default:
		t.Fatalf("unknown recovery writer step %q", step)
	}
}

type recoveryTransport func(*http.Request) (*http.Response, error)

func (f recoveryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type recoveryRevision struct {
	name, config, frontend string
	cert                   *x509.Certificate
	record                 []byte
}

func prepareRevision(t *testing.T, name, frontend string) recoveryRevision {
	t.Helper()
	cert := caddyTestCertificate(t, name, []string{recoveryHost}, nil)
	backend := caddyBackend(t, name)

	config := fmt.Sprintf(`{
		"admin":{"listen":"unix/admin.sock","config":{"persist":false}},
		"apps":{
			"tls":{"certificates":{"load_files":[{"certificate":"%[1]s/cert.pem","key":"%[1]s/key.pem"}]}},
			"http":{"servers":{"%[1]s":{
				"listen":[%[2]q],"automatic_https":{"disable":true},"tls_connection_policies":[{}],
				"routes":[{"match":[{"host":[%[3]q]}],"handle":[{"handler":"reverse_proxy","upstreams":[{"dial":%[4]q}]}]}]
			}}}
		}
	}`, name, frontend, recoveryHost, backend)
	writeRecoveryFile(t, name+"/config.json", []byte(config))
	record := fmt.Appendf(nil, "instance=A revision=%s config=%x leaf=%x", name, sha256.Sum256([]byte(config)), sha256.Sum256(cert.Raw))
	writeRecoveryFile(t, name+"/manifest", record)
	t.Logf("%s backend=%s %s", name, backend, record)
	return recoveryRevision{name, config, frontend, cert, record}
}

func caddyTestCertificate(t *testing.T, name string, names []string, ips []net.IP) *x509.Certificate {
	t.Helper()
	if err := os.Mkdir(name, 0700); err != nil {
		t.Fatal(err)
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		DNSNames:    names,
		IPAddresses: ips,
		NotBefore:   time.Now().Add(-time.Minute),
		NotAfter:    time.Now().Add(time.Hour),
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	writeRecoveryFile(t, name+"/cert.pem", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	writeRecoveryFile(t, name+"/key.pem", pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}))
	return cert
}

func writeRecoveryFile(t *testing.T, path string, body []byte) {
	t.Helper()
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
}

func (r recoveryRevision) verify(t *testing.T, step string) string {
	t.Helper()
	frontend := r.frontend
	admin := caddyClient("admin.sock")
	tag := readCaddyRoot(t, admin, step, r.config)
	client := caddyClient("")
	roots := x509.NewCertPool()
	roots.AddCert(r.cert)
	client.Transport.(*http.Transport).TLSClientConfig = &tls.Config{ServerName: recoveryHost, RootCAs: roots}
	path := "/probe?step=" + step
	req, err := http.NewRequest(http.MethodGet, "https://"+frontend+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = recoveryHost
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	leaf := resp.TLS.PeerCertificates[0]
	t.Logf("%s client -> %s SNI=%s leaf SHA256=%x -> %d %s", step, frontend, recoveryHost, sha256.Sum256(leaf.Raw), resp.StatusCode, body)
	if !leaf.Equal(r.cert) || resp.TLS.DidResume || resp.StatusCode != http.StatusOK || string(body) != r.name+" GET "+path {
		t.Fatalf("%s: expected a fresh handshake and forwarding for %s", step, r.name)
	}
	return tag
}
