//go:build !windows

package appconfig

import "os"

func readReplaceableFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func replaceConfigFile(candidate, target string) error {
	return os.Rename(candidate, target)
}
