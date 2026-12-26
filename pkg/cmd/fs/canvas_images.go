package fs

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
)

type canvasImageListing struct {
	Version            int              `json:"version"`
	Path               string           `json:"path"`
	Entries            []DirectoryEntry `json:"entries"`
	SkippedDirectories int              `json:"skippedDirectories"`
}

func (handler *readOnlyHandler) serveCanvasImages(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writeFSError(writer, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Use GET")
		return
	}
	path, err := queryWorkspacePath(request, "path")
	if err != nil {
		writeWorkspaceError(writer, err)
		return
	}
	listing, err := handler.workspace.readCanvasImages(request.Context(), path)
	if request.Context().Err() != nil {
		return
	}
	if err != nil {
		writeWorkspaceError(writer, err)
		return
	}
	writeFSJSON(writer, http.StatusOK, struct {
		OpenContainingFolderOrigin string `json:"openContainingFolderOrigin,omitempty"`
		canvasImageListing
	}{
		OpenContainingFolderOrigin: openContainingFolderOrigin(request),
		canvasImageListing:         listing,
	})
}

func (workspace *Workspace) readCanvasImages(ctx context.Context, path WorkspacePath) (canvasImageListing, error) {
	listing := canvasImageListing{Version: 1, Path: path.String(), Entries: []DirectoryEntry{}}
	pending := []WorkspacePath{path}
	for len(pending) > 0 {
		if err := ctx.Err(); err != nil {
			return canvasImageListing{}, err
		}
		current := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if err := workspace.scanCanvasDirectory(ctx, current, current == path, &listing, &pending); err != nil {
			if current == path || ctx.Err() != nil {
				return canvasImageListing{}, err
			}
			listing.SkippedDirectories++
		}
	}
	// ReadDir returns entries in filesystem order. Stable paths also break ties
	// when the Canvas sorts images by name.
	slices.SortFunc(listing.Entries, func(left, right DirectoryEntry) int {
		return strings.Compare(left.Path, right.Path)
	})
	return listing, ctx.Err()
}

func (workspace *Workspace) scanCanvasDirectory(ctx context.Context, path WorkspacePath, start bool, listing *canvasImageListing, pending *[]WorkspacePath) error {
	var expected os.FileInfo
	if !start {
		// Recheck queued directories because entries can change during a scan.
		info, err := workspace.root.Lstat(path.rootName())
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil
		}
		if !info.IsDir() {
			return ErrWorkspacePathNotDir
		}
		expected = info
	}
	directory, actual, err := workspace.openDirectory(path)
	if err != nil {
		return err
	}
	defer directory.Close()
	if expected != nil && !os.SameFile(expected, actual) {
		return ErrWorkspaceUnavailable
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		children, readErr := directory.ReadDir(256)
		for _, child := range children {
			if err := ctx.Err(); err != nil {
				return err
			}
			name := child.Name()
			isDirectory := child.IsDir() && child.Type()&os.ModeSymlink == 0
			if !isDirectory && workspacePreviewKind(workspaceMIMEType(name), "") != PreviewImage {
				continue
			}
			if isTemporaryWorkspaceName(name) {
				continue
			}
			childPath, err := ParseWorkspacePath(path.child(name).String())
			if err != nil {
				if isDirectory {
					listing.SkippedDirectories++
				}
				continue
			}
			if isDirectory {
				*pending = append(*pending, childPath)
				continue
			}
			entry := workspace.listEntry(childPath)
			if entry.Kind == EntryKindFile {
				listing.Entries = append(listing.Entries, makeDirectoryEntry(entry))
			}
		}
		if errors.Is(readErr, io.EOF) {
			return nil
		}
		if readErr != nil {
			return fmt.Errorf("%w: list %s: %v", ErrWorkspaceUnavailable, path.String(), readErr)
		}
	}
}
