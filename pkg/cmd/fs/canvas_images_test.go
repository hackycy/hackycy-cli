package fs

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestCanvasImagesListsOnlyReadableImagesInTheRequestedSubtree(t *testing.T) {
	root := t.TempDir()
	const staging = "designs/.extract-550e8400-e29b-41d4-a716-446655440000.tmp/staged.png"
	want := []string{"designs/cover.PNG", "designs/v 1/深 #/same.png", "designs/v2/same.png", "designs/v2/vector.svg"}
	writeCanvasImageFiles(t, root, append(slices.Clone(want), "designs/notes.txt", "sibling/outside.png", staging)...)
	for _, path := range []string{"designs/empty", "designs/folder.png"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(path)), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	workspace := openReadOnlyWorkspace(t, root)
	handler := NewReadOnlyHandler(workspace, ReadOnlyServerOptions{})
	listing := requestCanvasImages(t, handler, "designs//")
	if listing.Version != 1 || listing.Path != "designs" || listing.SkippedDirectories != 0 {
		t.Fatalf("canvas listing = %+v", listing)
	}
	if paths := canvasImagePaths(listing); !slices.Equal(paths, want) {
		t.Fatalf("image paths = %v, want %v", paths, want)
	}
	for _, entry := range listing.Entries {
		if entry.Kind != EntryKindFile || entry.PreviewKind != PreviewImage || entry.Size == nil || entry.ModifiedAt == "" {
			t.Fatalf("image metadata = %+v", entry)
		}
	}
	entry := listing.Entries[1]
	if entry.Name != "same.png" || entry.FileURL != "/files/designs/v%201/%E6%B7%B1%20%23/same.png" || entry.ThumbnailURL != "/thumbnails/designs/v%201/%E6%B7%B1%20%23/same.png" {
		t.Fatalf("image URLs = %+v", entry)
	}
	if file := readOnlyResponse(handler, http.MethodGet, entry.FileURL, nil); file.Code != http.StatusOK {
		t.Fatalf("image URL response = %d %s", file.Code, file.Body.String())
	}
	if empty := requestCanvasImages(t, handler, "designs/empty"); empty.Entries == nil || len(empty.Entries) != 0 || empty.SkippedDirectories != 0 {
		t.Fatalf("empty canvas listing = %+v", empty)
	}
	shallow := readOnlyResponse(handler, http.MethodGet, "/api/directory?path=designs", nil)
	if shallow.Code != http.StatusOK || strings.Contains(shallow.Body.String(), "same.png") {
		t.Fatalf("ordinary directory response = %d %s", shallow.Code, shallow.Body.String())
	}
	for _, test := range []struct {
		method string
		query  string
		status int
		code   string
	}{
		{http.MethodPost, "", http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED"},
		{http.MethodGet, "?path=../outside", http.StatusBadRequest, "INVALID_PATH"},
		{http.MethodGet, "?path=%ZZ", http.StatusBadRequest, "INVALID_PATH"},
		{http.MethodGet, "?path=designs/cover.PNG", http.StatusConflict, "NOT_DIRECTORY"},
		{http.MethodGet, "?path=missing", http.StatusInternalServerError, "UNAVAILABLE"},
	} {
		response := readOnlyResponse(handler, test.method, "/api/canvas/images"+test.query, nil)
		if response.Code != test.status || !strings.Contains(response.Body.String(), `"code":"`+test.code+`"`) {
			t.Errorf("%s %s response = %d %s", test.method, test.query, response.Code, response.Body.String())
		}
	}
}

func TestCanvasImagesSkipsUnavailableDirectoriesAndCancelsTraversal(t *testing.T) {
	root := t.TempDir()
	writeCanvasImageFiles(t, root, "album/good/one.png", "album/blocked/hidden.png", "album/gone/hidden.png")
	workspace := openReadOnlyWorkspace(t, root)
	tracked := &canvasTestWorkspaceRoot{workspaceRoot: workspace.root}
	tracked.beforeOpen = func(path string) error {
		switch path {
		case "album/blocked":
			return fs.ErrPermission
		case "album/gone":
			return fs.ErrNotExist
		default:
			return nil
		}
	}
	workspace.root = tracked
	handler := NewReadOnlyHandler(workspace, ReadOnlyServerOptions{})
	listing := requestCanvasImages(t, handler, "album")
	if paths := canvasImagePaths(listing); !slices.Equal(paths, []string{"album/good/one.png"}) || listing.SkippedDirectories != 2 {
		t.Fatalf("partial canvas listing = %+v", listing)
	}
	response := readOnlyResponse(handler, http.MethodGet, "/api/canvas/images?path=album/blocked", nil)
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("unreadable starting directory = %d %s", response.Code, response.Body.String())
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tracked.beforeOpen = func(path string) error {
		if path != "album" {
			t.Fatalf("opened %s after cancellation", path)
		}
		cancel()
		return nil
	}
	if _, err := workspace.readCanvasImages(ctx, mustWorkspacePath(t, "album")); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled scan error = %v", err)
	}
}

func TestCanvasImagesDoesNotDescendIntoDirectoryLinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating directory symlinks may require elevated privileges on Windows")
	}
	root := t.TempDir()
	external := t.TempDir()
	writeCanvasImageFiles(t, root, "album/cover.png", "album/sub/local.png", "sibling/other.png")
	writeCanvasImageFiles(t, external, "private.png")
	for name, target := range map[string]string{
		"directory-alias": "sub",
		"loop":            ".",
		"sibling-alias":   "../sibling",
		"external":        external,
		"external.png":    filepath.Join(external, "private.png"),
		"file-alias.png":  "cover.png",
	} {
		if err := os.Symlink(target, filepath.Join(root, "album", name)); err != nil {
			t.Fatal(err)
		}
	}
	handler := NewReadOnlyHandler(openReadOnlyWorkspace(t, root), ReadOnlyServerOptions{})
	listing := requestCanvasImages(t, handler, "album")
	if paths := canvasImagePaths(listing); !slices.Equal(paths, []string{"album/cover.png", "album/file-alias.png", "album/sub/local.png"}) || listing.SkippedDirectories != 0 || !listing.Entries[1].IsSymlink {
		t.Fatalf("canvas listing with links = %+v", listing)
	}
	alias := requestCanvasImages(t, handler, "album/directory-alias")
	if paths := canvasImagePaths(alias); !slices.Equal(paths, []string{"album/directory-alias/local.png"}) {
		t.Fatalf("explicit directory alias = %v", paths)
	}
	response := readOnlyResponse(handler, http.MethodGet, "/api/canvas/images?path=album/external", nil)
	if response.Code != http.StatusInternalServerError || strings.Contains(response.Body.String(), "private.png") {
		t.Fatalf("external starting directory = %d %s", response.Code, response.Body.String())
	}
}

func TestCanvasImagesRequiresConfiguredAuthentication(t *testing.T) {
	root := t.TempDir()
	writeCanvasImageFiles(t, root, "image.png")
	authentication := newTestAuthentication(t)
	handler := NewReadOnlyHandler(openReadOnlyWorkspace(t, root), ReadOnlyServerOptions{Authentication: authentication})
	response := readOnlyResponse(handler, http.MethodGet, "/api/canvas/images", nil)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated scan = %d %s", response.Code, response.Body.String())
	}
	grant, err := authentication.SignIn("Alice", "password:with-colon")
	if err != nil || grant == nil {
		t.Fatalf("sign in = %v, %v", grant, err)
	}
	request := httptest.NewRequest(http.MethodGet, "/api/canvas/images?path=", nil)
	request.AddCookie(&http.Cookie{Name: "ycy_fs_session", Value: grant.Token})
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"path":"image.png"`) {
		t.Fatalf("authenticated scan = %d %s", response.Code, response.Body.String())
	}
}

type canvasTestWorkspaceRoot struct {
	workspaceRoot
	beforeOpen func(string) error
}

func (root *canvasTestWorkspaceRoot) Open(path string) (*os.File, error) {
	if err := root.beforeOpen(path); err != nil {
		return nil, err
	}
	return root.workspaceRoot.Open(path)
}

func writeCanvasImageFiles(t *testing.T, root string, paths ...string) {
	t.Helper()
	for _, path := range paths {
		filename := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(filename), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filename, []byte("fixture"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func requestCanvasImages(t *testing.T, handler http.Handler, path string) canvasImageListing {
	t.Helper()
	response := readOnlyResponse(handler, http.MethodGet, "/api/canvas/images?path="+url.QueryEscape(path), nil)
	if response.Code != http.StatusOK || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("canvas image response = %d %s", response.Code, response.Body.String())
	}
	var listing canvasImageListing
	if err := json.NewDecoder(response.Body).Decode(&listing); err != nil {
		t.Fatal(err)
	}
	return listing
}

func canvasImagePaths(listing canvasImageListing) []string {
	paths := make([]string, 0, len(listing.Entries))
	for _, entry := range listing.Entries {
		paths = append(paths, entry.Path)
	}
	return paths
}
