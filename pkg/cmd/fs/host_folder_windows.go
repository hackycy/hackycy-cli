package fs

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	fileManagerShell32         = windows.NewLazySystemDLL("shell32.dll")
	shParseDisplayName         = fileManagerShell32.NewProc("SHParseDisplayName")
	shOpenFolderAndSelectItems = fileManagerShell32.NewProc("SHOpenFolderAndSelectItems")
)

func revealHostFile(ctx context.Context, path string) error {
	result := make(chan error, 1)
	go func() { result <- selectWindowsFile(ctx, path) }()
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func selectWindowsFile(ctx context.Context, path string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	target, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const sFalse = syscall.Errno(1) // COM already initialized on this thread.
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED|windows.COINIT_DISABLE_OLE1DDE); err != nil && !errors.Is(err, sFalse) {
		return err
	}
	defer windows.CoUninitialize()

	var item unsafe.Pointer
	status, _, _ := shParseDisplayName.Call(uintptr(unsafe.Pointer(target)), 0, uintptr(unsafe.Pointer(&item)), 0, 0)
	if uint32(status) != 0 || item == nil {
		return fmt.Errorf("SHParseDisplayName failed with HRESULT %#08x", uint32(status))
	}
	defer windows.CoTaskMemFree(item)
	if err := ctx.Err(); err != nil {
		return err
	}
	// A full item ID list with zero child items selects the item itself.
	status, _, _ = shOpenFolderAndSelectItems.Call(uintptr(item), 0, 0, 0)
	if uint32(status) != 0 {
		return fmt.Errorf("SHOpenFolderAndSelectItems failed with HRESULT %#08x", uint32(status))
	}
	return nil
}
