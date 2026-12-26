//go:build !windows

package fs

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
	"time"
)

func openHostFolder(ctx context.Context, directory string) error {
	switch runtime.GOOS {
	case "darwin":
		// Open with Finder even when the directory is an application bundle.
		return exec.CommandContext(ctx, "open", "-b", "com.apple.finder", directory).Run()
	case "linux":
		if err := ctx.Err(); err != nil {
			return err
		}
		command := exec.Command("xdg-open", directory)
		if err := command.Start(); err != nil {
			return err
		}
		// Some file managers stay attached to xdg-open until their window closes.
		exited := make(chan error, 1)
		go func() { exited <- command.Wait() }()
		startup := time.NewTimer(500 * time.Millisecond)
		defer startup.Stop()
		select {
		case err := <-exited:
			return err
		case <-startup.C:
			return ctx.Err()
		case <-ctx.Done():
			return ctx.Err()
		}
	default:
		return errors.New("opening a containing folder is not supported on this platform")
	}
}
