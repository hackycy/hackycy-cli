//go:build !windows

package server

import (
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/unix"
)

func privatePath(path string, kind os.FileMode) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().Type() == kind && info.Mode().Perm()&0077 == 0 &&
		(kind != os.ModeDir || info.Mode().Perm() == 0700) &&
		info.Sys().(*syscall.Stat_t).Uid == uint32(os.Geteuid())
}

func protectedSocket(path string) bool {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || !privatePath(filepath.Dir(path), os.ModeDir) {
		return false
	}
	// A missing socket is an offline Caddy. Any future dial must recheck the
	// socket itself, since it may have been replaced since startup.
	_, err := os.Lstat(path)
	return os.IsNotExist(err) || privatePath(path, os.ModeSocket)
}

func secureDirectory(path string, _ bool) bool {
	return privatePath(path, os.ModeDir)
}

func lockFile(file *os.File) error {
	return unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB)
}

func privateKey(path string) bool {
	return privatePath(path, 0)
}
