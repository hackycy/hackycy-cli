package fs

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

func openContainingFolderOrigin(request *http.Request) string {
	peer, err := netip.ParseAddrPort(request.RemoteAddr)
	if err != nil || !peer.Addr().IsLoopback() {
		return ""
	}
	origin := fsRequestOrigin(request)
	address, err := url.Parse(origin)
	if err != nil || address.Host != request.Host || !isFSLoopbackAddress(address.Hostname()) {
		return ""
	}
	return origin
}

func (handler *readOnlyHandler) serveOpenInFolder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writeFSError(writer, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Use POST")
		return
	}
	origin := openContainingFolderOrigin(request)
	if origin == "" {
		writeFSError(writer, http.StatusForbidden, "LOCAL_ACCESS_REQUIRED", "Open in folder is available only from a local address")
		return
	}
	if request.Header.Get("Origin") != origin {
		writeFSError(writer, http.StatusForbidden, "ORIGIN_FORBIDDEN", "Open in folder requires a same-origin request")
		return
	}
	if mediaType(request.Header.Get("Content-Type")) != "application/json" {
		writeFSError(writer, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Open in folder requests must use JSON")
		return
	}
	var input struct {
		Path string `json:"path"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(writer, request.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || decoder.Decode(&struct{}{}) != io.EOF {
		writeFSError(writer, http.StatusBadRequest, "INVALID_REQUEST", "Open in folder request is invalid")
		return
	}
	path, err := ParseWorkspacePath(input.Path)
	if err != nil || path.String() == "" {
		writeWorkspaceError(writer, ErrInvalidWorkspacePath)
		return
	}
	filePath, err := handler.workspace.imageRevealPath(path)
	if err != nil {
		writeWorkspaceError(writer, err)
		return
	}
	ctx, cancel := context.WithTimeout(request.Context(), 5*time.Second)
	defer cancel()
	if err := handler.revealFile(ctx, filePath); err != nil {
		writeFSError(writer, http.StatusServiceUnavailable, "FOLDER_OPEN_FAILED", "Could not select the image in the file manager")
		return
	}
	writeFSNoContent(writer)
}

func (workspace *Workspace) imageRevealPath(path WorkspacePath) (string, error) {
	if workspacePreviewKind(workspaceMIMEType(path.baseName()), "") != PreviewImage {
		return "", &ServiceError{Code: "INVALID_IMAGE", Message: "Path must refer to an image"}
	}
	entry, err := workspace.root.Lstat(path.rootName())
	if err != nil {
		return "", workspaceUnavailable("inspect image", err)
	}
	file := entry
	if entry.Mode()&os.ModeSymlink != 0 {
		file, err = workspace.root.Stat(path.rootName())
		if err != nil {
			return "", workspaceUnavailable("inspect image link", err)
		}
	}
	if !file.Mode().IsRegular() {
		return "", ErrWorkspacePathNotFile
	}
	parent := parentWorkspacePath(path)
	directory, identity, err := workspace.openDirectory(parent)
	if err != nil {
		return "", err
	}
	defer directory.Close()

	// The file manager needs a real path. Verify that it names the directory
	// opened through the workspace handle, even if the workspace has moved.
	resolved, err := filepath.EvalSymlinks(workspace.absolutePath(parent))
	if err != nil {
		return "", workspaceUnavailable("resolve containing folder", err)
	}
	relative, err := filepath.Rel(workspace.rootDirectory, resolved)
	if err != nil || !filepath.IsLocal(relative) {
		return "", ErrWorkspaceUnavailable
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", workspaceUnavailable("inspect containing folder", err)
	}
	if !os.SameFile(identity, info) {
		return "", ErrWorkspaceUnavailable
	}

	// Keep the final name so a listed symlink is selected in its own folder.
	filePath := filepath.Join(resolved, path.baseName())
	actual, err := os.Lstat(filePath)
	if err != nil {
		return "", workspaceUnavailable("inspect image", err)
	}
	if !os.SameFile(entry, actual) {
		return "", ErrWorkspaceUnavailable
	}
	return filePath, nil
}
