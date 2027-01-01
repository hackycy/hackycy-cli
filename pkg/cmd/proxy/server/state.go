package server

import (
	"errors"
	"os"
	"path/filepath"
)

// Keep the lock file across restarts. The OS releases ownership on close or process exit.
func lockState(dir string) (*os.File, error) {
	file, err := os.OpenFile(filepath.Join(dir, ".writer.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, errors.New("could not open proxy state directory lock")
	}
	if err := lockFile(file); err != nil {
		file.Close()
		return nil, errors.New("proxy state directory already in use or cannot be locked")
	}
	return file, nil
}

func prepareDirectory(dir string) (string, bool) {
	info, err := os.Lstat(dir)
	created := os.IsNotExist(err)
	if created {
		if os.MkdirAll(dir, 0700) != nil {
			return "", false
		}
	} else if err != nil || !info.IsDir() {
		return "", false
	}
	// Resolve links before joining file names. A lexical clean of "link/.."
	// can otherwise put the lock in a different directory from the one checked.
	resolved, err := filepath.EvalSymlinks(dir)
	return resolved, err == nil && secureDirectory(resolved, created)
}

// Mode bits alone do not establish that the volume permits file creation.
func writableInstanceDirectory(dir string) bool {
	path, ok := prepareDirectory(dir)
	if !ok {
		return false
	}
	probe, err := os.CreateTemp(path, ".write-check-*")
	if err != nil {
		return false
	}
	closeErr := probe.Close()
	return os.Remove(probe.Name()) == nil && closeErr == nil
}
