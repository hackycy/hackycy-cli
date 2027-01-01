package server

import (
	"os"

	"github.com/hackycy/hackycy-cli/internal/windowsacl"
	"golang.org/x/sys/windows"
)

// POSIX socket ownership and mode checks aren't available here.
func protectedSocket(string) bool { return false }

func secureDirectory(path string, created bool) bool {
	if created {
		return windowsacl.EnsurePrivateDirectory(path) == nil
	}
	return windowsacl.VerifyPrivateDirectory(path) == nil
}

func lockFile(file *os.File) error {
	return windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
}

func privateKey(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular() && windowsacl.VerifyPrivatePath(path) == nil
}
