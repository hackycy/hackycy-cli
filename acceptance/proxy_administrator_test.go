//go:build acceptance

package acceptance

import (
	"bufio"
	"bytes"
	"context"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hackycy/hackycy-cli/internal/proxystate"
	"github.com/hackycy/hackycy-cli/internal/ycycmd"
)

func TestProxyAdministratorBackground(t *testing.T) {
	binary, dir, env := proxyFixture(t)
	state := filepath.Join(dir, "secret-state")
	args := []string{"proxy", "server", "-p", "0", "--state-dir", state, "--log-format=json", "--verbose"}
	for attempt := range 2 {
		process := startDiffStandalone(t, binary, dir, env, args...)
		output := administratorStartup(t, process)
		password := readInitialPassword(t, state)
		if strings.Contains(output, "secret-state") || strings.Contains(output, password) ||
			strings.Contains(output, "initial-admin-password") != (attempt == 0) {
			t.Fatal("expected only a first-start path relative to the private state directory")
		}
		checkControlPermissions(t, state, "identity.json", "emergency.json", "initial-admin-password")
		checkControlPermissions(t, filepath.Join(state, "control"), "master.key", "server.db", "initialization.json", "run.json")
		mustStore(t, process.command.Process.Kill())
		if waitForDiffProcess(t, process) == nil || strings.Contains(process.stderr.String(), password) {
			t.Fatal("expected forced exit without password diagnostics")
		}
		db := openServer(t, filepath.Join(state, "control", "server.db"))
		if scalar(t, db, "SELECT count(*) FROM startup_audit WHERE action='create_admin' AND outcome='committed'") != "1" {
			t.Fatal("expected one audited initial administrator")
		}
		mustStore(t, db.Close())
		data, err := os.ReadFile(filepath.Join(state, "control", "server.db"))
		mustStore(t, err)
		if bytes.Contains(data, []byte(password)) {
			t.Fatal("password stored in database")
		}
	}
}

func administratorStartup(t *testing.T, process runningDiffStandalone) string {
	t.Helper()
	timeout := time.After(15 * time.Second)
	var output strings.Builder
	for {
		select {
		case line, ok := <-process.lines:
			if !ok {
				err := process.command.Wait()
				t.Fatalf("exited before startup: %v, stderr %s", err, process.stderr)
			}
			output.WriteString(line + "\n")
			if strings.HasPrefix(line, "Agent: ") {
				return output.String()
			}
		case <-timeout:
			t.Fatal("timed out waiting for proxy server")
		}
	}
}

func readInitialPassword(t *testing.T, state string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(state, "initial-admin-password"))
	mustStore(t, err)
	password := strings.TrimSpace(string(data))
	if len(password) < 20 {
		t.Fatal("missing initial credential")
	}
	return password
}

func interruptAdministrator(t *testing.T, dir, step string) {
	t.Helper()
	cmd := adminWorker(t, dir, step)
	in, err := cmd.StdinPipe()
	mustStore(t, err)
	defer in.Close()
	out, err := cmd.StdoutPipe()
	mustStore(t, err)
	mustStore(t, cmd.Start())
	scanner := bufio.NewScanner(out)
	for scanner.Scan() {
		if scanner.Text() == step {
			mustStore(t, cmd.Process.Kill())
			if cmd.Wait() == nil {
				t.Fatal("expected forced exit")
			}
			return
		}
		if strings.HasPrefix(scanner.Text(), "Agent: ") {
			break
		}
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	t.Fatalf("could not interrupt at %s", step)
}

func TestAdministratorWorker(t *testing.T) {
	if flag.NArg() != 1 {
		t.Skip("subprocess only")
	}
	proxystate.Checkpoint = func(step string) {
		if step == flag.Arg(0) {
			checkpoint(t, step)
		}
	}
	os.Args = []string{"ycy", "proxy", "server", "-p", "0", "--state-dir", "state"}
	if strings.HasPrefix(flag.Arg(0), "reset-") {
		os.Args = append(os.Args, "--reset-admin", "admin")
	}
	t.Fatalf("unexpected worker exit %d", ycycmd.Main("test"))
}

func adminWorker(t *testing.T, dir, step string) *exec.Cmd {
	t.Helper()
	exe, err := os.Executable()
	mustStore(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestAdministratorWorker$", "--", step)
	cmd.Dir = dir
	cmd.Env = environmentWith(map[string]string{"HOME": dir, "USERPROFILE": dir, "XDG_STATE_HOME": dir, "LOCALAPPDATA": dir, "TERM": "dumb", "NO_COLOR": "1", "CI": "false"})
	return cmd
}
