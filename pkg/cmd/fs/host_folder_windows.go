package fs

import (
	"context"
	"errors"
	"runtime"
	"syscall"

	"golang.org/x/sys/windows"
)

func openHostFolder(ctx context.Context, directory string) error {
	target, err := windows.UTF16PtrFromString(directory)
	if err != nil {
		return err
	}
	verb := windows.StringToUTF16Ptr("explore")
	result := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		const sFalse = syscall.Errno(1) // COM already initialized on this thread.
		if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED|windows.COINIT_DISABLE_OLE1DDE); err != nil && !errors.Is(err, sFalse) {
			result <- err
			return
		}
		defer windows.CoUninitialize()
		if err := ctx.Err(); err != nil {
			result <- err
			return
		}
		result <- windows.ShellExecute(0, verb, target, nil, nil, windows.SW_SHOWNORMAL)
	}()
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
