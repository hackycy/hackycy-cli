package server

import (
	"errors"
	"os"
	"path/filepath"
)

// Keep the lock file across restarts. The OS releases ownership on close or process exit.
func lockState(dir string) (*os.File, error) {
	if !prepareDirectory(dir) {
		return nil, errors.New("proxy state directory must be private and writable")
	}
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

func prepareDirectory(dir string) bool {
	info, err := os.Lstat(dir)
	if os.IsNotExist(err) {
		return os.MkdirAll(dir, 0700) == nil && secureDirectory(dir, true)
	}
	return err == nil && info.IsDir() && secureDirectory(dir, false)
}
