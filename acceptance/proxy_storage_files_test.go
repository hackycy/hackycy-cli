//go:build acceptance

package acceptance

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hackycy/hackycy-cli/internal/windowsacl"
)

func privateStorageDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "state")
	mustStore(t, os.Mkdir(dir, 0o700))
	mustStore(t, windowsacl.EnsurePrivateDirectory(dir))
	return dir
}

func TestProxyStoragePrivateFiles(t *testing.T) {
	dir := privateStorageDir(t)
	writer := startStorageWorker(t, dir, "private-files")
	writer.expect(t, "backup-ready")
	checkStoragePermissions(t, dir, ".writer.lock", "server.db", "server.db-wal", "server.db-shm", "backup.db")
	_, err := writer.in.Write([]byte{'g'})
	mustStore(t, err)
	writer.finish(t, 0)
}

func TestProxyStorageInterruptedReplacement(t *testing.T) {
	for _, tc := range []struct{ step, current, committed string }{
		{"before-replace", "V10", "V10"},
		{"after-replace", "V11", "V10"},
		{"after-record", "V11", "V11"},
	} {
		t.Run(tc.step, func(t *testing.T) {
			dir := privateStorageDir(t)
			writeStorageFile(t, filepath.Join(dir, "V10.dep"), "old material")
			writeStorageFile(t, filepath.Join(dir, "V10.json"), oldConfig)
			writeStorageFile(t, filepath.Join(dir, "current.json"), oldConfig)
			writeStorageFile(t, filepath.Join(dir, "committed"), "instance=A binding=1 V10")
			syncStorageDir(t, dir)

			writer := startStorageWorker(t, dir, tc.step)
			writer.expect(t, tc.step)
			writer.kill(t)

			configs := map[string]string{"V10": oldConfig, "V11": newConfig}
			files := map[string]string{
				"V10.dep": "old material", "V10.json": oldConfig,
				"V11.dep": "new material", "V11.json": newConfig,
				"current.json": configs[tc.current],
				"committed":    "instance=A binding=1 " + tc.committed,
			}
			if tc.step == "before-replace" {
				files["next.json"] = newConfig
			} else if _, err := os.Lstat(filepath.Join(dir, "next.json")); !os.IsNotExist(err) {
				t.Fatalf("expected candidate to have moved, got %v", err)
			}
			names := []string{".writer.lock"}
			for name, want := range files {
				data, err := os.ReadFile(filepath.Join(dir, name))
				mustStore(t, err)
				if string(data) != want {
					t.Fatalf("%s bytes differ after %s", name, tc.step)
				}
				names = append(names, name)
			}
			checkStoragePermissions(t, dir, names...)
			t.Logf("instance=A binding=1 current=%s committed=%s both dependencies intact, record matches=%t",
				tc.current, tc.committed, tc.current == tc.committed)
		})
	}
}

const (
	oldConfig = `{"instance":"A","binding":1,"revision":10,"dependency":"V10.dep"}`
	newConfig = `{"instance":"A","binding":1,"revision":11,"dependency":"V11.dep"}`
)

func replaceStorageFiles(t *testing.T, step string) {
	lock := lockStorageDirectory(t)
	defer lock.Close()
	writeStorageFile(t, "V11.dep", "new material")
	writeStorageFile(t, "V11.json", newConfig)
	writeStorageFile(t, "next.json", newConfig)
	syncStorageDir(t, ".")
	if step == "before-replace" {
		checkpoint(t, "before-replace")
	}
	replaceStorageFile(t, "next.json", "current.json")
	if step == "after-replace" {
		checkpoint(t, "after-replace")
	}
	syncStorageDir(t, ".")
	writeStorageFile(t, "next.record", "instance=A binding=1 V11")
	replaceStorageFile(t, "next.record", "committed")
	syncStorageDir(t, ".")
	checkpoint(t, "after-record")
}

func writeStorageFile(t *testing.T, path, data string) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	mustStore(t, err)
	defer file.Close()
	_, err = file.WriteString(data)
	mustStore(t, err)
	mustStore(t, file.Sync())
	mustStore(t, file.Close())
}
