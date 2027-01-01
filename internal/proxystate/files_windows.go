package proxystate

import (
	"os"

	"github.com/hackycy/hackycy-cli/internal/windowsacl"
	"golang.org/x/sys/windows"
)

func private(info os.FileInfo, path string) bool {
	if info.IsDir() {
		return windowsacl.VerifyPrivateDirectory(path) == nil
	}
	return info.Mode().IsRegular() && windowsacl.VerifyPrivatePath(path) == nil
}

func move(from, to string) error {
	src, err := windows.UTF16PtrFromString(from)
	if err != nil {
		return err
	}
	dst, err := windows.UTF16PtrFromString(to)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(src, dst, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH)
}

func syncDir(string) error { return nil } // MoveFileEx requests write-through.
