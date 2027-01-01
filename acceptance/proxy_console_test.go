//go:build acceptance

package acceptance

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProxyServerRequiresEveryEmbeddedShell(t *testing.T) {
	root := repositoryRoot(t)
	for _, app := range []string{"diff", "fs", "proxy"} {
		t.Run(app, func(t *testing.T) {
			dir := t.TempDir()
			// Omit one file at compile time without touching the shared Vite build.
			shell := filepath.Join(root, "web", "dist", app, "index.html")
			overlay := filepath.Join(dir, "overlay.json")
			data, err := json.Marshal(map[string]map[string]string{"Replace": {shell: ""}})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(overlay, data, 0600); err != nil {
				t.Fatal(err)
			}
			binary := standaloneBinaryOutputPath(filepath.Join(dir, "ycy"))
			build := exec.Command("go", "build", "-trimpath", "-overlay", overlay, "-o", binary, "./cmd/ycy")
			build.Dir = root
			build.Env = environmentWith(map[string]string{"CGO_ENABLED": "0", "GOWORK": "off"})
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("build without %s: %v, %s", app, err, out)
			}
			env := environmentWith(map[string]string{"HOME": dir, "PATH": dir, "XDG_STATE_HOME": dir})
			rejectProxyServer(t, binary, dir, env, app+"/index.html", "proxy", "server", "--port", "0", "--state-dir", "state")
			if _, err := os.Stat(filepath.Join(dir, "state")); !os.IsNotExist(err) {
				t.Fatalf("expected rejection before opening state, stat returned %v", err)
			}
		})
	}
}

func checkProxyConsole(t *testing.T, base string) {
	t.Helper()
	client := &http.Client{Timeout: 3 * time.Second}
	defer client.CloseIdleConnections()
	for _, tc := range []struct {
		method, path, origin  string
		status                int
		contentType, contains string
	}{
		{"GET", "environments/env_A/hosts/h-42?token=secret", "", 200, "text/html", "代理管理台"},
		{"OPTIONS", "environments/env_A/hosts", "", 405, "application/json", "METHOD_NOT_ALLOWED"},
		{"GET", "assets/missing.js", "", 404, "application/json", "NOT_FOUND"},
		{"GET", "api/v1/me/events", "", 404, "application/json", "not_found"},
		{"GET", "api/v1/environments/env_A/events", "", 404, "application/json", "not_found"},
		{"POST", "api/v1/unknown", "https://other.example", 403, "application/json", "origin_forbidden"},
		{"POST", "api/v1/unknown", strings.TrimSuffix(base, "/"), 403, "application/json", "csrf_required"},
	} {
		req, err := http.NewRequest(tc.method, base+tc.path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		req.Header.Set("Cookie", "sid=secret")
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil || res.StatusCode != tc.status || !strings.HasPrefix(res.Header.Get("Content-Type"), tc.contentType) ||
			res.Header.Get("Cache-Control") != "no-store" || res.Header.Get("Referrer-Policy") != "no-referrer" ||
			res.Header.Get("X-Content-Type-Options") != "nosniff" || res.Header.Get("Content-Security-Policy") == "" ||
			!strings.Contains(string(body), tc.contains) || strings.Contains(string(body), "secret") {
			t.Fatalf("%s %s: unexpected status %d, type %s, read error %v", tc.method, req.URL.Path, res.StatusCode, res.Header.Get("Content-Type"), err)
		}
	}
}
