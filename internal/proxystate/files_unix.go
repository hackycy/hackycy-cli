//go:build !windows

package proxystate

import (
	"os"
	"syscall"
)

func private(info os.FileInfo, _ string) bool {
	stat := info.Sys().(*syscall.Stat_t)
	return stat.Uid == uint32(os.Geteuid()) &&
		(info.IsDir() && info.Mode().Perm() == 0700 ||
			info.Mode().IsRegular() && info.Mode().Perm() == 0600 && stat.Nlink == 1)
}

func move(from, to string) error { return os.Rename(from, to) }

func syncDir(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}
