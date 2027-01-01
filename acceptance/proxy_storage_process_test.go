//go:build acceptance

package acceptance

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestProxyStorageInterruptedCommit(t *testing.T) {
	for _, tc := range []struct{ step, want string }{
		{"before-commit", "10:seed"},
		{"after-commit", "10:seed,11:alice"},
	} {
		t.Run(tc.step, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "server.db")
			seedServer(t, path)
			worker := startStorageWorker(t, dir, tc.step)
			worker.expect(t, tc.step)
			wal, err := os.Stat(path + "-wal")
			mustStore(t, err)
			if wal.Size() <= 32 {
				t.Fatal("no WAL frames before interruption")
			}
			t.Logf("WAL bytes before kill=%d", wal.Size())
			worker.kill(t)
			checkSnapshot(t, openServer(t, path), tc.want)
		})
	}
}

// The parent waits for a checkpoint on stdout before killing or resuming
// the process. No sleeps or process-local fault simulation.
type storageWorker struct {
	cmd *exec.Cmd
	in  io.WriteCloser
	out *bufio.Reader
}

func startStorageWorker(t *testing.T, dir, step string) *storageWorker {
	t.Helper()
	exe, err := os.Executable()
	mustStore(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestStorageProbeWorker$", "--", "storage-probe", step)
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	mustStore(t, err)
	out, err := cmd.StdoutPipe()
	mustStore(t, err)
	mustStore(t, cmd.Start())
	t.Cleanup(func() {
		cancel()
		if cmd.ProcessState == nil {
			_ = cmd.Wait()
		}
	})
	return &storageWorker{cmd, in, bufio.NewReader(out)}
}

func (w *storageWorker) expect(t *testing.T, step string) {
	t.Helper()
	line, err := w.out.ReadString('\n')
	if err != nil || line != step+"\n" {
		_ = w.in.Close()
		rest, _ := io.ReadAll(w.out)
		t.Fatalf("expected %s, got %q (%v)\n%s", step, line, err, rest)
	}
	t.Logf("pid=%d reached %s", w.cmd.Process.Pid, step)
}

func (w *storageWorker) kill(t *testing.T) {
	t.Helper()
	mustStore(t, w.cmd.Process.Kill())
	if err := w.cmd.Wait(); err == nil || w.cmd.ProcessState.Success() {
		t.Fatal("worker exited normally instead of being killed")
	}
	t.Logf("pid=%d killed (%s)", w.cmd.Process.Pid, w.cmd.ProcessState)
}

func checkpoint(t *testing.T, step string) {
	t.Helper()
	fmt.Println(step)
	var signal [1]byte
	_, err := io.ReadFull(os.Stdin, signal[:])
	mustStore(t, err)
	if signal[0] != 'g' {
		t.Fatal("invalid resume signal")
	}
}

func TestStorageProbeWorker(t *testing.T) {
	if flag.NArg() != 2 || flag.Arg(0) != "storage-probe" {
		t.Skip("subprocess only")
	}
	step := flag.Arg(1)
	switch step {
	case "before-replace", "after-replace", "after-record":
		replaceStorageFiles(t, step)
	case "private-files", "umask-022":
		setStorageMask(step)
		lock := lockStorageDirectory(t)
		defer lock.Close()
		seedServer(t, "server.db")
		db := openServer(t, "server.db")
		mustStore(t, stageChange(db, "alice"))
		mustStore(t, db.Exec("COMMIT"))
		mustStore(t, db.Backup("main", "backup.db"))
		checkpoint(t, "backup-ready")
	case "server", "instance":
		lock := lockStorageDirectory(t)
		defer lock.Close()
		checkpoint(t, "locked")
		request := fmt.Sprintf("pid-%d", os.Getpid())
		if step == "server" {
			db := openServer(t, "server.db")
			mustStore(t, stageChange(db, request))
			mustStore(t, db.Exec("COMMIT"))
			mustStore(t, db.Close())
		} else {
			mustStore(t, os.WriteFile(request+".json", []byte(`{"instance":"A"}`), 0o600))
		}
	case "before-commit", "after-commit":
		db := openServer(t, "server.db")
		// Force dirty pages to spill before COMMIT.
		mustStore(t, db.Exec("PRAGMA cache_size=2"))
		mustStore(t, stageChange(db, "alice"))
		if step == "before-commit" {
			checkpoint(t, "before-commit")
		}
		mustStore(t, db.Exec("COMMIT"))
		checkpoint(t, "after-commit")
	default:
		t.Fatalf("unknown storage probe %q", step)
	}
}

func TestProxyStorageDirectoryExclusion(t *testing.T) {
	for _, role := range []string{"server", "instance"} {
		t.Run(role, func(t *testing.T) {
			dir := t.TempDir()
			dbPath := filepath.Join(dir, "server.db")
			if role == "server" {
				seedServer(t, dbPath)
			}

			first := startStorageWorker(t, dir, role)
			first.expect(t, "locked")
			other := startStorageWorker(t, dir, role)
			other.expect(t, "writer-busy")
			other.finish(t, 1)

			want := "10:seed"
			for version := 11; version <= 12; version++ {
				owner := first
				if version == 12 {
					owner = startStorageWorker(t, dir, role)
					owner.expect(t, "locked")
				}
				owner.resumeAndFinish(t)
				request := fmt.Sprintf("pid-%d", owner.cmd.Process.Pid)
				if role == "server" {
					want += fmt.Sprintf(",%d:%s", version, request)
					db := openServer(t, dbPath)
					checkSnapshot(t, db, want)
					mustStore(t, db.Close())
				} else {
					got, err := os.ReadFile(filepath.Join(dir, request+".json"))
					mustStore(t, err)
					if string(got) != `{"instance":"A"}` {
						t.Fatalf("wrong instance data from %s", request)
					}
					t.Logf("%s prepared instance A material", request)
				}
			}
		})
	}
}

func (w *storageWorker) resumeAndFinish(t *testing.T) {
	t.Helper()
	_, err := w.in.Write([]byte{'g'})
	mustStore(t, err)
	w.finish(t, 0)
}

func (w *storageWorker) finish(t *testing.T, want int) {
	t.Helper()
	output, err := io.ReadAll(w.out)
	mustStore(t, err)
	err = w.cmd.Wait()
	if exitCode(err) != want {
		t.Fatalf("worker exit %v, want code %d: %s", err, want, output)
	}
	t.Logf("pid=%d exit=%d", w.cmd.Process.Pid, w.cmd.ProcessState.ExitCode())
}

// Keep the same lock file across restarts. The OS releases the lock on close.
func lockStorageDirectory(t *testing.T) *os.File {
	t.Helper()
	file, err := os.OpenFile(".writer.lock", os.O_CREATE|os.O_RDWR, 0o600)
	mustStore(t, err)
	acquired, err := tryLockStorageFile(file)
	mustStore(t, err)
	if !acquired {
		mustStore(t, file.Close())
		fmt.Println("writer-busy")
		t.FailNow()
	}
	return file
}
