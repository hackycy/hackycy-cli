package fs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

const openFolderRoute = "/api/open-containing-folder"
const localFolderOrigin = "http://localhost:1204"

func TestOpenContainingFolderRequiresLoopbackHostAndPeer(t *testing.T) {
	root := t.TempDir()
	writeCanvasImageFiles(t, root, "photo.png")
	for _, test := range []struct {
		name    string
		origin  string
		peer    string
		allowed bool
	}{
		{"localhost", localFolderOrigin, "127.0.0.1:42000", true},
		{"IPv4 loopback", "http://127.0.0.2:1204", "127.0.0.1:42000", true},
		{"IPv6 loopback", "http://[::1]:1204", "[::1]:42000", true},
		{"mapped IPv4 loopback", "http://[::ffff:7f00:1]:1204", "[::ffff:127.0.0.1]:42000", true},
		{"LAN address", "http://192.0.2.10:1204", "127.0.0.1:42000", false},
		{"nonlocal hostname", "http://fs.example.test:1204", "127.0.0.1:42000", false},
		{"nonlocal peer", localFolderOrigin, "192.0.2.10:42000", false},
		{"unspecified host", "http://0.0.0.0:1204", "127.0.0.1:42000", false},
		{"unknown peer", localFolderOrigin, "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			var opened bool
			handler := openFolderTestHandler(t, root, ReadOnlyServerOptions{}, func(context.Context, string) error {
				opened = true
				return nil
			})
			for _, route := range []string{"/api/directory", "/api/canvas/images"} {
				request := httptest.NewRequest(http.MethodGet, test.origin+route, nil)
				request.RemoteAddr = test.peer
				request.Header.Set("X-Forwarded-For", "127.0.0.1")
				request.Header.Set("X-Forwarded-Host", "localhost:1204")
				response := httptest.NewRecorder()
				handler.ServeHTTP(response, request)
				var listing map[string]json.RawMessage
				if err := json.NewDecoder(response.Body).Decode(&listing); response.Code != http.StatusOK || err != nil {
					t.Fatalf("%s listing status = %d, decode error = %v", route, response.Code, err)
				}
				if got, present := listing["openContainingFolderOrigin"]; present != test.allowed || (present && string(got) != fmt.Sprintf("%q", test.origin)) {
					t.Fatalf("%s openContainingFolderOrigin = %s, allowed = %t", route, got, test.allowed)
				}
			}
			request := httptest.NewRequest(http.MethodPost, test.origin+openFolderRoute, strings.NewReader(`{"path":"photo.png"}`))
			request.RemoteAddr = test.peer
			request.Header.Set("Origin", test.origin)
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("X-Forwarded-For", "127.0.0.1")
			request.Header.Set("X-Forwarded-Host", "localhost:1204")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			want := http.StatusForbidden
			if test.allowed {
				want = http.StatusNoContent
			}
			if response.Code != want || opened != test.allowed {
				t.Fatalf("open response = %d %s, opener called = %t, want status %d", response.Code, response.Body.String(), opened, want)
			}
		})
	}
}

func TestOpenContainingFolderOpensSelectedImageParent(t *testing.T) {
	root := t.TempDir()
	paths := []string{"photo.PNG", "designs/version-a/same.png", "designs/v 2/图 #/same.png"}
	writeCanvasImageFiles(t, root, paths...)
	var opened []string
	handler := openFolderTestHandler(t, root, ReadOnlyServerOptions{BindingAddress: "0.0.0.0"}, func(_ context.Context, path string) error {
		opened = append(opened, path)
		return nil
	})
	var want []string
	for _, path := range paths {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, localOpenFolderRequest(fmt.Sprintf(`{"path":%q}`, path)))
		if response.Code != http.StatusNoContent || response.Body.Len() != 0 || response.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s response = %d %s", path, response.Code, response.Body.String())
		}
		directory, err := filepath.EvalSymlinks(filepath.Dir(filepath.Join(root, filepath.FromSlash(path))))
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, directory)
	}
	if !slices.Equal(opened, want) {
		t.Fatalf("opened = %q, want %q", opened, want)
	}
}

func TestOpenContainingFolderRejectsInvalidRequests(t *testing.T) {
	root := t.TempDir()
	writeCanvasImageFiles(t, root, "photo.png", "notes.txt")
	if err := os.Mkdir(filepath.Join(root, "folder.png"), 0o700); err != nil {
		t.Fatal(err)
	}
	handler := openFolderTestHandler(t, root, ReadOnlyServerOptions{}, func(context.Context, string) error {
		t.Error("invalid request called the folder opener")
		return nil
	})
	for _, test := range []struct {
		name   string
		body   string
		change func(*http.Request)
		status int
		code   string
	}{
		{name: "wrong method", change: func(request *http.Request) { request.Method = http.MethodGet }, status: 405, code: "METHOD_NOT_ALLOWED"},
		{name: "missing origin", change: func(request *http.Request) { request.Header.Del("Origin") }, status: 403, code: "ORIGIN_FORBIDDEN"},
		{name: "cross origin", change: func(request *http.Request) { request.Header.Set("Origin", "http://localhost:42000") }, status: 403, code: "ORIGIN_FORBIDDEN"},
		{name: "wrong media type", change: func(request *http.Request) { request.Header.Set("Content-Type", "text/plain") }, status: 415, code: "UNSUPPORTED_MEDIA_TYPE"},
		{name: "unknown field", body: `{"path":"photo.png","directory":"other"}`, status: 400, code: "INVALID_REQUEST"},
		{name: "trailing json", body: `{"path":"photo.png"}{}`, status: 400, code: "INVALID_REQUEST"},
		{name: "empty path", body: `{"path":""}`, status: 400, code: "INVALID_PATH"},
		{name: "absolute path", body: `{"path":"/photo.png"}`, status: 400, code: "INVALID_PATH"},
		{name: "parent path", body: `{"path":"../photo.png"}`, status: 400, code: "INVALID_PATH"},
		{name: "drive path", body: `{"path":"C:/photo.png"}`, status: 400, code: "INVALID_PATH"},
		{name: "nonimage", body: `{"path":"notes.txt"}`, status: 400, code: "INVALID_IMAGE"},
		{name: "directory", body: `{"path":"folder.png"}`, status: 409, code: "NOT_FILE"},
		{name: "removed file", body: `{"path":"gone.png"}`, status: 404, code: "NOT_FOUND"},
	} {
		t.Run(test.name, func(t *testing.T) {
			body := test.body
			if body == "" {
				body = `{"path":"photo.png"}`
			}
			request := localOpenFolderRequest(body)
			if test.change != nil {
				test.change(request)
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != test.status || !strings.Contains(response.Body.String(), `"code":"`+test.code+`"`) {
				t.Fatalf("response = %d %s, want %d %s", response.Code, response.Body.String(), test.status, test.code)
			}
		})
	}
}

func TestOpenContainingFolderUsesFSAuthenticationAndReportsLaunchFailure(t *testing.T) {
	root := t.TempDir()
	writeCanvasImageFiles(t, root, "photo.png")
	authentication := newTestAuthentication(t)
	calls := 0
	handler := openFolderTestHandler(t, root, ReadOnlyServerOptions{Authentication: authentication}, func(context.Context, string) error {
		calls++
		return errors.New("desktop unavailable")
	})
	request := localOpenFolderRequest(`{"path":"photo.png"}`)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized || calls != 0 {
		t.Fatalf("unauthenticated response = %d %s, opener calls = %d", response.Code, response.Body.String(), calls)
	}
	grant, err := authentication.SignIn("Alice", "password:with-colon")
	if err != nil || grant == nil {
		t.Fatalf("sign in: %v", err)
	}
	request = localOpenFolderRequest(`{"path":"photo.png"}`)
	request.AddCookie(&http.Cookie{Name: "ycy_fs_session", Value: grant.Token})
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusServiceUnavailable || calls != 1 ||
		!strings.Contains(response.Body.String(), `"code":"FOLDER_OPEN_FAILED"`) || strings.Contains(response.Body.String(), "desktop unavailable") {
		t.Fatalf("launch failure response = %d %s, opener calls = %d", response.Code, response.Body.String(), calls)
	}
}

func TestImageContainingFolderChecksSymbolicLinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating symbolic links may require elevated privileges on Windows")
	}
	root, external := t.TempDir(), t.TempDir()
	writeCanvasImageFiles(t, root, "gallery/photo.png", "aliases/other.png")
	writeCanvasImageFiles(t, external, "private.png")
	for name, target := range map[string]string{
		"aliases/photo.png": "../gallery/photo.png",
		"album":             "gallery",
		"outside":           external,
		"outside.png":       filepath.Join(external, "private.png"),
	} {
		if err := os.Symlink(target, filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}
	workspace := openReadOnlyWorkspace(t, root)
	for name, want := range map[string]string{"aliases/photo.png": "aliases", "album/photo.png": "gallery"} {
		actual, err := workspace.imageContainingFolder(mustWorkspacePath(t, name))
		if err != nil || actual != filepath.Join(workspace.rootDirectory, want) {
			t.Errorf("containing folder of %s = %q, %v", name, actual, err)
		}
	}
	for _, name := range []string{"outside/private.png", "outside.png"} {
		if actual, err := workspace.imageContainingFolder(mustWorkspacePath(t, name)); actual != "" || err == nil {
			t.Errorf("containing folder of %s = %q, %v", name, actual, err)
		}
	}
}

func TestImageContainingFolderRejectsReplacedRoot(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "browse")
	writeCanvasImageFiles(t, root, "gallery/photo.png")
	workspace := openReadOnlyWorkspace(t, root)
	if err := os.Rename(root, filepath.Join(parent, "moved")); err != nil {
		t.Fatal(err)
	}
	writeCanvasImageFiles(t, root, "gallery/photo.png")
	if actual, err := workspace.imageContainingFolder(mustWorkspacePath(t, "gallery/photo.png")); actual != "" || !errors.Is(err, ErrWorkspaceUnavailable) {
		t.Fatalf("containing folder after replacing the root = %q, %v", actual, err)
	}
}

func openFolderTestHandler(t *testing.T, root string, options ReadOnlyServerOptions, openFolder func(context.Context, string) error) http.Handler {
	t.Helper()
	handler := NewReadOnlyHandler(openReadOnlyWorkspace(t, root), options).(*readOnlyHandler)
	handler.openFolder = openFolder
	return handler
}

func localOpenFolderRequest(body string) *http.Request {
	request := httptest.NewRequest(http.MethodPost, localFolderOrigin+openFolderRoute, strings.NewReader(body))
	request.RemoteAddr = "127.0.0.1:42000"
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", localFolderOrigin)
	return request
}
