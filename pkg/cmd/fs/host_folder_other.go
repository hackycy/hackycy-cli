//go:build !windows

package fs

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"runtime"
)

func revealHostFile(ctx context.Context, path string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.CommandContext(ctx, "open", "-R", path).Run()
	case "linux":
		uri := url.URL{Scheme: "file", Path: path}
		return exec.CommandContext(ctx, "gdbus", "call", "--session",
			"--dest", "org.freedesktop.FileManager1",
			"--object-path", "/org/freedesktop/FileManager1",
			"--method", "org.freedesktop.FileManager1.ShowItems",
			fmt.Sprintf("[%q]", uri.String()), "",
		).Run()
	default:
		return errors.New("selecting a file in the file manager is not supported on this platform")
	}
}
