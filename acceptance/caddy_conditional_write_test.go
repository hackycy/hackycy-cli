//go:build acceptance

package acceptance

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

const caddyRoot = "http://localhost/config/"

func caddyBinary(t *testing.T) string {
	t.Helper()
	binary, ok := os.LookupEnv("YCY_CADDY_BIN")
	if !ok {
		t.Skip("set YCY_CADDY_BIN to the absolute path of a Caddy binary")
	}
	if !filepath.IsAbs(binary) {
		t.Fatal("YCY_CADDY_BIN must be an absolute path")
	}
	return binary
}

func TestCaddyConditionalRootWrite(t *testing.T) {
	binary := caddyBinary(t)
	dir := t.TempDir()
	t.Chdir(dir) // Keep the Unix socket name short even under a long TMPDIR.
	v10BackendAddr := caddyBackend(t, "V10")
	frontend := caddyFrontend(t)
	initial := caddyConfig("V10", frontend, v10BackendAddr)
	logCaddyBuild(t, binary, dir)
	if err := os.WriteFile("current.json", []byte(initial), 0600); err != nil {
		t.Fatal(err)
	}
	t.Logf("current.json=%s", initial)
	runManagedCaddy(t, binary, dir, frontend)

	// A lost admin endpoint must not mask the independent forwarding result.
	verify := func(client *http.Client, step, config, backend string) string {
		t.Helper()
		tag := readCaddyRoot(t, client, step, config)
		probeCaddy(t, frontend, step, backend)
		if t.Failed() {
			t.FailNow()
		}
		return tag
	}

	a := caddyClient("admin.sock")
	b := caddyClient("admin.sock")
	tagA := readCaddyRoot(t, a, "A", initial)
	tagB := verify(b, "B-initial", initial, "V10")
	if tagA != tagB {
		t.Fatal("writers did not observe the same root ETag")
	}

	// A replacement must remove the V10 server key as well as change the target.
	winner := caddyConfig("A", frontend, caddyBackend(t, "A"))
	postCaddyRoot(t, a, "A", tagA, winner, http.StatusOK)
	current := verify(a, "after-A", winner, "A")
	if current == tagA {
		t.Fatal("root ETag did not change after A")
	}

	bBackendAddr := caddyBackend(t, "B")
	postCaddyRoot(t, b, "B", tagB, caddyConfig("B", frontend, bBackendAddr), http.StatusPreconditionFailed)
	fresh := verify(b, "after-B", winner, "A")
	if fresh != current {
		t.Fatal("root ETag changed after B")
	}

	// V10 still owns this port. Force a load failure with valid native JSON.
	body := postCaddyRoot(t, a, "occupied", fresh, caddyConfig("B", v10BackendAddr, bBackendAddr), http.StatusInternalServerError)
	if !strings.Contains(body, v10BackendAddr) || !strings.Contains(body, "address already in use") {
		t.Errorf("no evidence that binding %s failed", v10BackendAddr)
	}
	retained := verify(a, "after-rejection", winner, "A")
	if retained != fresh {
		t.Fatal("root ETag changed after rejection")
	}

	// A misses both intervening writes. Observe whether its ETag also returns.
	external := caddyClient("admin.sock")
	before := readCaddyRoot(t, external, "external-start", winner)
	postCaddyRoot(t, external, "external-change", before, initial, http.StatusOK)
	intermediate := verify(external, "external-change", initial, "V10")
	postCaddyRoot(t, external, "external-restore", intermediate, winner, http.StatusOK)
	restored := verify(a, "external-restore", winner, "A")
	t.Logf("same ETag before and after A -> V10 -> A: %t", retained == restored)
}

func caddyFrontend(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	frontend := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return frontend
}

func caddyCommand(ctx context.Context, binary, dir string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir = dir
	cmd.Env = []string{"HOME=" + dir, "XDG_DATA_HOME=" + dir, "XDG_CONFIG_HOME=" + dir}
	return cmd
}

func logCaddyBuild(t *testing.T, binary, dir string) {
	t.Helper()
	executable, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%s %s/%s %s binary sha256=%x", time.Now().UTC().Format(time.RFC3339), runtime.GOOS, runtime.GOARCH, runtime.Version(), sha256.Sum256(executable))
	for _, arg := range []string{"version", "list-modules"} {
		out, err := caddyCommand(t.Context(), binary, dir, arg).Output()
		if err != nil {
			t.Fatalf("caddy %s: %v", arg, err)
		}
		t.Logf("caddy %s: %s", arg, strings.TrimSpace(string(out)))
	}
}

// Start with exactly the files left by the writer, including after a crash.
func runManagedCaddy(t *testing.T, binary, dir, frontend string) func() {
	t.Helper()
	cmd := caddyCommand(t.Context(), binary, dir, "run", "--config", "current.json")
	return startManagedCaddy(t, cmd, frontend, new(bytes.Buffer))
}

func startManagedCaddy(t *testing.T, cmd *exec.Cmd, frontend string, logs *bytes.Buffer) func() {
	t.Helper()
	cmd.Stderr = logs
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	stop := func() {
		if cmd.ProcessState != nil {
			return
		}
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		t.Logf("Caddy pid=%d stopped: %s", cmd.Process.Pid, cmd.ProcessState)
		if t.Failed() {
			t.Logf("caddy stderr: %s", logs)
		}
	}
	t.Cleanup(stop)
	t.Logf("pid=%d cwd=%s admin=unix/admin.sock caddy run --config current.json", cmd.Process.Pid, cmd.Dir)
	deadline := time.Now().Add(5 * time.Second)
	for {
		conn, err := net.DialTimeout("tcp", frontend, 100*time.Millisecond)
		if err == nil {
			conn.Close()
			return stop
		}
		if time.Now().After(deadline) {
			t.Fatalf("Caddy did not start listening: %v", err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func caddyBackend(t *testing.T, name string) string {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s %s %s", name, r.Method, r.RequestURI)
	}))
	t.Cleanup(server.Close)
	return server.Listener.Addr().String()
}

func caddyConfig(name, frontend, backend string) string {
	return fmt.Sprintf(`{
		"admin":{"listen":"unix/admin.sock","config":{"persist":false}},
		"apps":{"http":{"servers":{%q:{
			"listen":[%q],
			"routes":[{"handle":[{"handler":"reverse_proxy","upstreams":[{"dial":%q}]}]}]
		}}}}
	}`, name, frontend, backend)
}

func caddyClient(socket string) *http.Client {
	transport := &http.Transport{DisableKeepAlives: true}
	if socket != "" {
		transport.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", socket)
		}
	}
	return &http.Client{
		Transport:     transport,
		Timeout:       5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func readCaddyRoot(t *testing.T, client *http.Client, step, want string) string {
	t.Helper()
	resp, err := client.Get(caddyRoot)
	if err != nil {
		t.Errorf("%s: admin unreachable: %v", step, err)
		return ""
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	tag := resp.Header.Get("ETag")
	t.Logf("%s GET /config/ -> %d ETag=%s %s", step, resp.StatusCode, tag, body)
	if err != nil {
		t.Errorf("%s: incomplete root response: %v", step, err)
		return ""
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("%s: root unavailable, HTTP %d", step, resp.StatusCode)
		return ""
	}
	if len(resp.Header.Values("ETag")) != 1 || !rootETag.MatchString(tag) {
		t.Errorf("%s: missing or invalid root ETag", step)
	}
	var actual, expected any
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(body, &actual); err != nil {
		t.Errorf("%s: cannot decode root: %v", step, err)
	} else if !reflect.DeepEqual(actual, expected) {
		t.Errorf("%s: full root mismatch, want %s", step, want)
	}
	return tag
}

// Only the original, quoted condition from the root is usable.
var rootETag = regexp.MustCompile(`^"/config/ [^"[:space:]]+"$`)

func caddyRootRequest(t *testing.T, tag, config string) *http.Request {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, caddyRoot, strings.NewReader(config))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("If-Match", tag)
	return req
}

func postCaddyRoot(t *testing.T, client *http.Client, step, tag, config string, want int) string {
	t.Helper()
	if t.Failed() {
		t.FailNow() // Still collect both observations after a failure, but never write again.
	}
	req := caddyRootRequest(t, tag, config)
	t.Logf("%s POST /config/ If-Match=%s %s", step, tag, config)
	resp, err := client.Do(req)
	if err != nil {
		t.Errorf("%s: write outcome unknown: %v", step, err)
		return ""
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	t.Logf("%s POST -> %d %s", step, resp.StatusCode, body)
	if err != nil {
		t.Errorf("%s: incomplete write response, outcome unknown: %v", step, err)
	} else if resp.StatusCode != want {
		t.Errorf("%s: expected HTTP %d, got %d", step, want, resp.StatusCode)
	}
	return string(body)
}

func probeCaddy(t *testing.T, frontend, step, want string) {
	t.Helper()
	path := "/probe?step=" + step
	resp, err := caddyClient("").Get("http://" + frontend + path)
	if err != nil {
		t.Errorf("%s: forwarding unverified: %v", step, err)
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	t.Logf("%s client -> %s -> %d %s", step, frontend, resp.StatusCode, body)
	if err != nil {
		t.Errorf("%s: incomplete forwarding response: %v", step, err)
	} else if resp.StatusCode != http.StatusOK || string(body) != want+" GET "+path {
		t.Errorf("%s: expected forwarding to %s", step, want)
	}
}
