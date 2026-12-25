package fs

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCanvasDimensionsReadDisplaySizeAndIsolateUnavailableImages(t *testing.T) {
	root := t.TempDir()
	writeThumbnailServicePNG(t, root, "透明.png")
	writeCanvasJPEG(t, root, 160, 96)
	if err := os.WriteFile(filepath.Join(root, "broken.png"), []byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "vector.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="320" viewBox="0 0 80 30"/>`), 0o600); err != nil {
		t.Fatal(err)
	}
	workspace := openReadOnlyWorkspace(t, root)
	handler := NewReadOnlyHandler(workspace, ReadOnlyServerOptions{})
	read := func() map[string][2]int {
		t.Helper()
		response := requestImageDimensions(handler, `{"paths":["透明.png","rotated.jpg","vector.svg","broken.png","../other.png","missing.png"]}`)
		var result struct {
			Images []struct {
				Path   string
				Width  int
				Height int
			}
		}
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || response.Code != http.StatusOK || len(result.Images) != 6 {
			t.Fatalf("dimensions response = %d %s (%v)", response.Code, response.Body.String(), err)
		}
		dimensions := make(map[string][2]int)
		for _, item := range result.Images {
			dimensions[item.Path] = [2]int{item.Width, item.Height}
		}
		return dimensions
	}
	first := read()
	if first["透明.png"] != [2]int{2, 2} || first["rotated.jpg"] != [2]int{96, 160} || first["vector.svg"] != [2]int{320, 120} {
		t.Fatalf("first dimensions = %v", first)
	}
	for _, name := range []string{"broken.png", "../other.png", "missing.png"} {
		if size, exists := first[name]; !exists || size != [2]int{} {
			t.Fatalf("unavailable image %q = %v, exists=%t", name, size, exists)
		}
	}
	writeCanvasJPEG(t, root, 80, 48)
	changed := time.Now().Add(time.Minute)
	if err := os.Chtimes(filepath.Join(root, "rotated.jpg"), changed, changed); err != nil {
		t.Fatal(err)
	}
	if size := read()["rotated.jpg"]; size != [2]int{48, 80} {
		t.Fatalf("revised dimensions = %v", size)
	}

	protected := NewReadOnlyHandler(workspace, ReadOnlyServerOptions{Authentication: newTestAuthentication(t)})
	if response := requestImageDimensions(protected, `{"paths":["rotated.jpg"]}`); response.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated dimensions response = %d %s", response.Code, response.Body.String())
	}
}

func TestCanvasDimensionsRejectOversizedRequests(t *testing.T) {
	handler := NewReadOnlyHandler(openReadOnlyWorkspace(t, t.TempDir()), ReadOnlyServerOptions{})
	for _, body := range []string{
		`{"paths":["` + strings.Repeat("x", 1<<20) + `"]}`,
		`{"paths":[` + strings.Repeat(`"photo.png",`, 8192) + `"photo.png"]}`,
	} {
		if response := requestImageDimensions(handler, body); response.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("oversized dimensions request = %d %s", response.Code, response.Body.String())
		}
	}
}

func requestImageDimensions(handler http.Handler, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/api/image-dimensions", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func writeCanvasJPEG(t *testing.T, root string, width, height int) {
	t.Helper()
	var jpegBytes bytes.Buffer
	if err := jpeg.Encode(&jpegBytes, image.NewGray(image.Rect(0, 0, width, height)), nil); err != nil {
		t.Fatal(err)
	}
	exif := []byte{
		0xff, 0xe1, 0, 34, 'E', 'x', 'i', 'f', 0, 0,
		'I', 'I', 42, 0, 8, 0, 0, 0, 1, 0, 0x12, 0x01, 3, 0, 1, 0, 0, 0, 6, 0, 0, 0, 0, 0, 0, 0,
	}
	encoded := append([]byte{0xff, 0xd8}, exif...)
	encoded = append(encoded, jpegBytes.Bytes()[2:]...)
	if err := os.WriteFile(filepath.Join(root, "rotated.jpg"), encoded, 0o600); err != nil {
		t.Fatal(err)
	}
}
