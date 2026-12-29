//go:build windows

package appconfig

import (
	"errors"
	"io"
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const moveFileReplaceExisting = 0x1

var (
	kernel32       = syscall.NewLazyDLL("kernel32.dll")
	moveFileExW    = kernel32.NewProc("MoveFileExW")
	errMoveFileExW = errors.New("MoveFileExW failed without a Windows error")
)

// A reader must not block another process from removing owner.json on lock
// release or replacing config.json on publication. os.Open omits SHARE_DELETE.
func readReplaceableFile(path string) ([]byte, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	file := os.NewFile(uintptr(handle), path)
	defer file.Close()
	return io.ReadAll(file)
}

func replaceConfigFile(candidate, target string) error {
	candidatePath, err := syscall.UTF16PtrFromString(candidate)
	if err != nil {
		return err
	}
	targetPath, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	result, _, callErr := moveFileExW.Call(
		uintptr(unsafe.Pointer(candidatePath)),
		uintptr(unsafe.Pointer(targetPath)),
		uintptr(moveFileReplaceExisting),
	)
	if result != 0 {
		return nil
	}
	if callErr != syscall.Errno(0) {
		return callErr
	}
	return errMoveFileExW
}
