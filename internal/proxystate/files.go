package proxystate

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/hackycy/hackycy-cli/internal/windowsacl"
)

func privatePath(path string, directory bool) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir() == directory && private(info, path)
}

func absent(path string) bool {
	_, err := os.Lstat(path)
	return os.IsNotExist(err)
}

func create(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer file.Close()
	if err := windowsacl.RestrictPrivatePath(path); err != nil {
		return err
	}
	if !privatePath(path, false) {
		return errFiles
	}
	if _, err := file.Write(data); err != nil {
		return err
	}
	return errors.Join(file.Sync(), file.Close())
}

func writeMarker(path string, marker any) error {
	data, err := json.Marshal(marker)
	if err != nil {
		return err
	}
	next := path + ".next"
	if !absent(next) {
		if !privatePath(next, false) || os.Remove(next) != nil {
			return errFiles
		}
	}
	if err := create(next, data); err != nil {
		return err
	}
	if err := move(next, path); err != nil {
		return err
	}
	return syncDir(filepath.Dir(path))
}

func readPrivate(path string) ([]byte, error) {
	if !privatePath(path, false) {
		return nil, errFiles
	}
	info, err := os.Stat(path)
	if err != nil || info.Size() > 4096 {
		return nil, errFiles
	}
	return os.ReadFile(path)
}
