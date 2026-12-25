package fs

import (
	"container/list"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"

	"github.com/hackycy/hackycy-cli/internal/fsthumbnail"
)

const (
	maxImageDimensionsRequest = 1 << 20
	maxImageDimensionsPaths   = 8192
	imageDimensionsCacheSize  = 16384
)

type imageDimensions struct {
	Path   string `json:"path"`
	Width  int    `json:"width,omitempty"`
	Height int    `json:"height,omitempty"`
}

type cachedImageDimensions struct {
	identity FileIdentity
	value    imageDimensions
}

type imageDimensionsCache struct {
	mu      sync.Mutex
	entries map[WorkspacePath]*list.Element
	lru     list.List
}

func (handler *readOnlyHandler) serveImageDimensions(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writeFSError(writer, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Use POST")
		return
	}
	if mediaType(request.Header.Get("Content-Type")) != "application/json" {
		writeFSError(writer, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Image dimension requests must use JSON")
		return
	}
	var input struct {
		Paths []string `json:"paths"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(writer, request.Body, maxImageDimensionsRequest))
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&input)
	if err == nil {
		if trailing := decoder.Decode(&struct{}{}); trailing != io.EOF {
			err = trailing
			if err == nil {
				err = errors.New("unexpected trailing JSON")
			}
		}
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) || len(input.Paths) > maxImageDimensionsPaths {
		writeFSError(writer, http.StatusRequestEntityTooLarge, "TOO_LARGE", "Image dimension request exceeds the batch limit")
		return
	}
	if err != nil || input.Paths == nil {
		writeFSError(writer, http.StatusBadRequest, "INVALID_REQUEST", "Image dimension request is invalid")
		return
	}
	images := make([]imageDimensions, 0, len(input.Paths))
	for _, path := range input.Paths {
		if request.Context().Err() != nil {
			return
		}
		width, height := handler.readImageDimensions(path)
		images = append(images, imageDimensions{Path: path, Width: width, Height: height})
	}
	writeFSJSON(writer, http.StatusOK, struct {
		Version int               `json:"version"`
		Images  []imageDimensions `json:"images"`
	}{Version: 1, Images: images})
}

func (handler *readOnlyHandler) readImageDimensions(rawPath string) (int, int) {
	path, err := ParseWorkspacePath(rawPath)
	if err != nil {
		return 0, 0
	}
	mimeType := workspaceMIMEType(path.baseName())
	if workspacePreviewKind(mimeType, "") != PreviewImage {
		return 0, 0
	}
	file, err := handler.workspace.OpenFile(path)
	if err != nil {
		return 0, 0
	}
	defer file.Close()
	identity := file.Identity()
	if cached, ok := handler.dimensions.get(identity); ok {
		return cached.Width, cached.Height
	}
	width, height, err := fsthumbnail.ImageDimensions(mimeType, file)
	if err != nil {
		return 0, 0
	}
	handler.dimensions.store(identity, imageDimensions{Width: width, Height: height})
	return width, height
}

func (cache *imageDimensionsCache) get(identity FileIdentity) (imageDimensions, bool) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	element := cache.entries[identity.Path]
	if element == nil {
		return imageDimensions{}, false
	}
	entry := element.Value.(cachedImageDimensions)
	if entry.identity.Size != identity.Size || !entry.identity.ModifiedAt.Equal(identity.ModifiedAt) {
		return imageDimensions{}, false
	}
	cache.lru.MoveToBack(element)
	return entry.value, true
}

func (cache *imageDimensionsCache) store(identity FileIdentity, dimensions imageDimensions) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.entries == nil {
		cache.entries = make(map[WorkspacePath]*list.Element)
	}
	if existing := cache.entries[identity.Path]; existing != nil {
		cache.lru.Remove(existing)
	}
	cache.entries[identity.Path] = cache.lru.PushBack(cachedImageDimensions{identity: identity, value: dimensions})
	if cache.lru.Len() > imageDimensionsCacheSize {
		oldest := cache.lru.Front()
		delete(cache.entries, oldest.Value.(cachedImageDimensions).identity.Path)
		cache.lru.Remove(oldest)
	}
}
