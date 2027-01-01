//go:build acceptance && !windows

package acceptance

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

func storageLockBusy(file *os.File) (bool, error) {
	err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB)
	if errors.Is(err, unix.EWOULDBLOCK) {
		return true, nil
	}
	return false, err
}

func checkStoragePermissions(t *testing.T, dir string, files ...string) {
	t.Helper()
	for _, name := range append([]string{"."}, files...) {
		info, err := os.Lstat(filepath.Join(dir, name))
		mustStore(t, err)
		want := os.FileMode(0o600)
		if name == "." {
			want = os.ModeDir | 0o700
		}
		if info.Mode() != want || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
			t.Errorf("%s: want current owner and %s, got %s", name, want, info.Mode())
		}
		t.Logf("%s mode=%04o", name, info.Mode().Perm())
	}
}

// Only change the process-wide mask inside the isolated worker.
func setStorageMask(step string) {
	if step == "umask-022" {
		unix.Umask(0o022)
	} else {
		unix.Umask(0o077)
	}
}

func TestProxyStorageUmaskControl(t *testing.T) {
	dir := privateStorageDir(t)
	checkStoragePermissions(t, dir)
	worker := startStorageWorker(t, dir, "umask-022")
	worker.expect(t, "backup-ready")
	for _, name := range []string{"server.db", "server.db-wal", "server.db-shm", "backup.db"} {
		info, err := os.Stat(filepath.Join(dir, name))
		mustStore(t, err)
		t.Logf("umask=0022 %s mode=%04o", name, info.Mode().Perm())
	}
	_, err := worker.in.Write([]byte{'g'})
	mustStore(t, err)
	worker.finish(t, 0)
}

func replaceStorageFile(t *testing.T, from, to string) {
	t.Helper()
	mustStore(t, os.Rename(from, to))
}

func syncStorageDir(t *testing.T, path string) {
	t.Helper()
	dir, err := os.Open(path)
	mustStore(t, err)
	defer dir.Close()
	mustStore(t, dir.Sync())
}
