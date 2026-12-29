package appconfig

import (
	"fmt"
	"os"
	"runtime"

	"github.com/hackycy/hackycy-cli/internal/windowsacl"
)

// Only the CLI-owned leaf is private. Parent directories may belong to other tools.
func ensurePrivateDirectory(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s must be a directory, not a link", path)
	}
	if runtime.GOOS == "windows" {
		if err := windowsacl.RestrictPrivatePath(path); err != nil {
			return err
		}
		return windowsacl.VerifyPrivatePath(path)
	}
	if info.Mode().Perm() != 0o700 {
		return os.Chmod(path, 0o700)
	}
	return nil
}

// Restrict the candidate before writing any data, including on Windows where
// a private directory's DACL does not grant its children the same protection.
func writePrivateCandidate(directory, pattern string, contents []byte) (string, error) {
	file, err := os.CreateTemp(directory, pattern)
	if err != nil {
		return "", err
	}
	name := file.Name()
	if runtime.GOOS == "windows" {
		err = windowsacl.RestrictPrivatePath(name)
		if err == nil {
			err = windowsacl.VerifyPrivatePath(name)
		}
	} else {
		err = file.Chmod(0o600)
	}
	if err == nil {
		_, err = file.Write(contents)
	}
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(name)
		return "", err
	}
	return name, nil
}
