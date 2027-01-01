//go:build acceptance && !windows

package acceptance

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hackycy/hackycy-cli/internal/terminaltest"
)

func adminTerminal(t *testing.T, binary, dir string, args ...string) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, append([]string{"proxy", "server", "--state-dir", "state", "-p", "0", "--log-format=json"}, args...)...)
	cmd.Dir = dir
	cmd.Env = environmentWith(map[string]string{"HOME": dir, "USERPROFILE": dir, "XDG_STATE_HOME": dir, "LOCALAPPDATA": dir, "TERM": "dumb", "CI": "false", "NO_COLOR": "1"})
	process, err := terminaltest.StartPTY(cmd)
	mustStore(t, err)
	defer process.Close()
	reader := bufio.NewScanner(process.Terminal())
	var output strings.Builder
	for reader.Scan() {
		line := reader.Text()
		output.WriteString(line + "\n")
		if strings.HasPrefix(line, "Agent: ") {
			mustStore(t, cmd.Process.Signal(os.Interrupt))
		}
	}
	err = process.Wait()
	mustStore(t, ctx.Err())
	return output.String(), err
}

func TestProxyAdministratorTerminal(t *testing.T) {
	binary, dir, _ := proxyFixture(t)
	first, err := adminTerminal(t, binary, dir)
	mustStore(t, err)
	state := filepath.Join(dir, "state")
	password := readInitialPassword(t, state)
	if strings.Count(first, password) != 1 || !strings.Contains(first, "Initial admin password: "+password) {
		t.Fatal("expected exactly one plaintext delivery on the terminal")
	}
	second, err := adminTerminal(t, binary, dir)
	mustStore(t, err)
	if strings.Contains(second, password) || readInitialPassword(t, state) != password {
		t.Fatal("restart replaced or reprinted the password")
	}
}

func TestProxyAdministratorRunEvidence(t *testing.T) {
	binary, dir, env := proxyFixture(t)
	args := []string{"proxy", "server", "--state-dir", "state", "-p", "0"}
	control := filepath.Join(dir, "state", "control")
	path := filepath.Join(control, "run.json")
	first := startDiffStandalone(t, binary, dir, env, args...)
	console, _ := proxyStartup(t, first)
	running, err := os.ReadFile(path)
	mustStore(t, err)
	var run struct{ Generation, Run, Status string }
	mustStore(t, json.Unmarshal(running, &run))
	if run.Generation == "" || run.Run == "" || run.Status != "running" {
		t.Fatal("missing durable run marker at startup")
	}
	checkProxyConsole(t, console.String())
	rejectProxyServer(t, binary, dir, env, "already in use", args...)
	mustStore(t, first.command.Process.Kill())
	if waitForDiffProcess(t, first) == nil {
		t.Fatal("expected forced exit")
	}
	_, err = adminTerminal(t, binary, dir)
	mustStore(t, err)
	stopped, err := os.ReadFile(path)
	mustStore(t, err)
	next := run
	mustStore(t, json.Unmarshal(stopped, &next))
	if next.Generation != run.Generation || next.Run == run.Run || next.Status != "stopped" {
		t.Fatal("restart did not close a new run in the same generation")
	}
	db := openServer(t, filepath.Join(control, "server.db"))
	if scalar(t, db, "SELECT count(*) FROM startup_audit WHERE action='start' AND reason='interrupted_run'") != "1" {
		t.Fatal("no evidence of the interrupted run")
	}
	mustStore(t, db.Close())
	mustStore(t, os.WriteFile(path, running, 0600))
	rejectProxyServer(t, binary, dir, env, "restricted recovery", args...)
	reason, err := os.ReadFile(filepath.Join(dir, "state", "restricted-recovery.json"))
	mustStore(t, err)
	if !strings.Contains(string(reason), "run marker") {
		t.Fatal("missing local recovery reason")
	}
}

func TestProxyAdministratorResume(t *testing.T) {
	binary := buildDiffStandaloneBinary(t)
	for _, tc := range []struct {
		step  string
		print bool
	}{
		{"staged", true}, {"identity-published", true}, {"registered", true}, {"file-published", true}, {"account-created", true},
		{"delivery-claimed", false}, {"presented", false}, {"marked", false},
		{"complete", false}, {"run-committed", false}, {"run-published", false},
	} {
		t.Run(tc.step, func(t *testing.T) {
			dir := t.TempDir()
			interruptAdministrator(t, dir, tc.step)
			state := filepath.Join(dir, "state")
			source := state
			if tc.step == "staged" || tc.step == "identity-published" {
				source = filepath.Join(state, "control.new")
			} else if tc.step == "registered" {
				source = filepath.Join(state, "control")
			}
			password := readInitialPassword(t, source)
			output, err := adminTerminal(t, binary, dir)
			mustStore(t, err)
			if strings.Contains(output, password) != tc.print || readInitialPassword(t, state) != password {
				t.Fatal("reissued, lost or repeated initial password")
			}
			db := openServer(t, filepath.Join(state, "control", "server.db"))
			if scalar(t, db, "SELECT group_concat(action ORDER BY action) FROM startup_audit WHERE action IN ('create_admin','deliver_initial','reset_admin','complete')") != "complete,create_admin,deliver_initial" {
				t.Fatal("initialization was not completed exactly once")
			}
			t.Logf("original credential retained, terminal delivery on resume=%t", tc.print)
		})
	}
}

func TestProxyAdministratorRefusesInconsistentState(t *testing.T) {
	binary := buildDiffStandaloneBinary(t)
	for _, fault := range []string{"identity.json", "control/initialization.json", "control/run.json", "control/master.key", "control/server.db", "control", "wrong-key", "incomplete", "no-admin", "no-identity", "untrusted-authorization", "lost-delivery", "wrong-delivery", "unknown-state", "emergency"} {
		t.Run(fault, func(t *testing.T) {
			dir := t.TempDir()
			root := filepath.Join(dir, "state")
			control := filepath.Join(root, "control")
			passwordFile := filepath.Join(root, "initial-admin-password")
			want := "restricted recovery"
			if fault != "unknown-state" {
				_, err := adminTerminal(t, binary, dir)
				mustStore(t, err)
			}
			switch fault {
			case "unknown-state":
				mustStore(t, os.Mkdir(root, 0700))
				mustStore(t, os.WriteFile(filepath.Join(root, "server.db"), []byte("secret"), 0600))
			case "emergency":
				mustStore(t, os.WriteFile(filepath.Join(root, "emergency.json"), []byte("secret"), 0600))
			case "no-admin", "no-identity", "untrusted-authorization":
				db := openServer(t, filepath.Join(control, "server.db"))
				mustStore(t, db.Exec(map[string]string{"no-admin": "DELETE FROM users", "no-identity": "DELETE FROM server", "untrusted-authorization": "UPDATE users SET administrator=0"}[fault]))
				mustStore(t, db.Close())
			case "wrong-key":
				mustStore(t, os.WriteFile(filepath.Join(control, "master.key"), make([]byte, 32), 0600))
			case "incomplete":
				path := filepath.Join(control, "initialization.json")
				data, err := os.ReadFile(path)
				mustStore(t, err)
				mustStore(t, os.WriteFile(path, []byte(strings.Replace(string(data), `"complete":true`, `"complete":false`, 1)), 0600))
			case "control":
				mustStore(t, os.Remove(passwordFile))
				mustStore(t, os.Rename(control, filepath.Join(dir, "saved")))
			case "lost-delivery":
				mustStore(t, os.Remove(passwordFile))
				want = "--reset-admin"
			case "wrong-delivery":
				mustStore(t, os.WriteFile(passwordFile, []byte("secret\n"), 0600))
				want = "--reset-admin"
			default:
				mustStore(t, os.Remove(filepath.Join(root, fault)))
			}
			out, err := adminTerminal(t, binary, dir)
			if exitCode(err) != 1 || !strings.Contains(out, want) || strings.Contains(out, "secret") || strings.Contains(out, "Console:") {
				t.Fatal("expected safe startup refusal")
			}
			reason, err := os.ReadFile(filepath.Join(root, "restricted-recovery.json"))
			mustStore(t, err)
			if !strings.Contains(string(reason), want) || strings.Contains(string(reason), "secret") {
				t.Fatal("missing safe recovery evidence")
			}
			if fault == "lost-delivery" || fault == "control" || fault == "unknown-state" {
				if _, err := os.Stat(passwordFile); !os.IsNotExist(err) {
					t.Fatal("recreated initial password")
				}
			}
		})
	}
}

func TestProxyAdministratorLocalReset(t *testing.T) {
	binary := buildDiffStandaloneBinary(t)
	for _, step := range []string{"account-created", "complete"} {
		t.Run(step, func(t *testing.T) {
			dir := t.TempDir()
			interruptAdministrator(t, dir, step)
			root := filepath.Join(dir, "state")
			password := readInitialPassword(t, root)
			mustStore(t, os.Remove(filepath.Join(root, "initial-admin-password")))
			if out, err := adminTerminal(t, binary, dir); exitCode(err) != 1 || !strings.Contains(out, "--reset-admin") {
				t.Fatal("missing initial password did not require reset")
			}
			out, err := adminTerminal(t, binary, dir, "--reset-admin", "admin")
			mustStore(t, err)
			_, value, ok := strings.Cut(out, "Temporary admin password: ")
			temporary, _, _ := strings.Cut(value, "\n")
			if !ok || len(temporary) < 20 || strings.Contains(out, password) || strings.Count(out, temporary) != 1 || strings.Contains(out, "Bind:") {
				t.Fatal("expected one temporary password and no listener")
			}
			restarted, err := adminTerminal(t, binary, dir)
			mustStore(t, err)
			if strings.Contains(restarted, temporary) || strings.Contains(restarted, password) || !strings.Contains(restarted, "Agent: disabled") {
				t.Fatal("unsafe restart after reset")
			}
			if _, err := os.Stat(filepath.Join(root, "initial-admin-password")); !os.IsNotExist(err) {
				t.Fatal("recreated initial delivery file")
			}
			db := openServer(t, filepath.Join(root, "control", "server.db"))
			if scalar(t, db, `SELECT count(*) FROM startup_audit reset JOIN startup_audit original ON reset.subject=original.subject
				JOIN startup_audit receipt ON receipt.related=reset.id AND receipt.action='presentation' AND receipt.outcome='written'
 WHERE original.action='create_admin' AND reset.action='reset_admin' AND reset.outcome='committed'`) != "1" {
				t.Fatal("reset was not audited against the original account")
			}
			mustStore(t, db.Close())
			data, err := os.ReadFile(filepath.Join(root, "control", "server.db"))
			mustStore(t, err)
			if strings.Contains(string(data), temporary) {
				t.Fatal("temporary password in database")
			}
		})
	}
}

func TestProxyAdministratorResetRefusals(t *testing.T) {
	binary, dir, env := proxyFixture(t)
	state := filepath.Join(dir, "state")
	args := []string{"proxy", "server", "--state-dir", "state", "--reset-admin", "admin"}
	out, err := adminTerminal(t, binary, dir, "--reset-admin", "admin")
	if exitCode(err) != 1 || !strings.Contains(out, "existing administrator") {
		t.Fatal("reset accepted empty state")
	}
	if _, err := os.Stat(filepath.Join(state, "control")); !os.IsNotExist(err) {
		t.Fatal("reset created a control plane")
	}
	first := startDiffStandalone(t, binary, dir, env, "proxy", "server", "--state-dir", "state", "-p", "0")
	console, _ := proxyStartup(t, first)
	rejectProxyServer(t, binary, dir, env, "already in use", args...)
	checkProxyConsole(t, console.String())
	mustStore(t, first.command.Process.Signal(os.Interrupt))
	mustStore(t, waitForDiffProcess(t, first))
	password := readInitialPassword(t, state)
	rejectProxyServer(t, binary, dir, env, "interactive terminal", args...)
	out, err = adminTerminal(t, binary, dir, "--reset-admin", "secret-name")
	if exitCode(err) != 1 || !strings.Contains(out, "active administrator") || strings.Contains(out, "secret-name") {
		t.Fatal("unverified administrator accepted or echoed")
	}
	path := filepath.Join(state, "control", "server.db")
	db := openServer(t, path)
	if scalar(t, db, "SELECT count(*) FROM startup_audit WHERE action='reset_admin' AND outcome='refused'") != "2" {
		t.Fatal("missing reset refusal evidence")
	}
	mustStore(t, db.Exec(`CREATE TRIGGER reject_reset BEFORE INSERT ON global_audit WHEN NEW.action='reset_admin'
		BEGIN SELECT RAISE(ABORT,'secret audit failure'); END;`))
	mustStore(t, db.Close())
	out, err = adminTerminal(t, binary, dir, "--reset-admin", "admin")
	if exitCode(err) != 1 || !strings.Contains(out, "audit") || strings.Contains(out, "secret") || strings.Contains(out, "password:") {
		t.Fatal("unsafe result during audit failure")
	}
	_, err = adminTerminal(t, binary, dir)
	mustStore(t, err)
	if readInitialPassword(t, state) != password {
		t.Fatal("failed reset invalidated original credential")
	}
	db = openServer(t, path)
	mustStore(t, db.Exec("DROP TRIGGER reject_reset; UPDATE users SET enabled=0"))
	mustStore(t, db.Close())
	out, err = adminTerminal(t, binary, dir, "--reset-admin", "admin")
	if exitCode(err) != 1 || strings.Contains(out, "password:") {
		t.Fatal("reset granted a disabled account access")
	}
}

func checkControlPermissions(t *testing.T, dir string, files ...string) {
	t.Helper()
	checkStoragePermissions(t, dir, files...)
}

func TestProxyAdministratorRejectsRepeatedDelivery(t *testing.T) {
	binary, dir, _ := proxyFixture(t)
	interruptAdministrator(t, dir, "presented")
	state := filepath.Join(dir, "state")
	password := readInitialPassword(t, state)
	db := openServer(t, filepath.Join(state, "control", "server.db"))
	mustStore(t, db.Exec("UPDATE server SET phase='account'"))
	mustStore(t, db.Close())
	out, err := adminTerminal(t, binary, dir)
	if exitCode(err) != 1 || !strings.Contains(out, "restricted recovery") || strings.Contains(out, password) {
		t.Fatal("replayed a previously claimed delivery")
	}
}

func TestProxyAdministratorResumeAfterFileError(t *testing.T) {
	binary, dir, _ := proxyFixture(t)
	interruptAdministrator(t, dir, "staged")
	state := filepath.Join(dir, "state")
	password := readInitialPassword(t, filepath.Join(state, "control.new"))
	occupied := filepath.Join(state, "identity.json.next")
	mustStore(t, os.Mkdir(occupied, 0700))
	if out, err := adminTerminal(t, binary, dir); exitCode(err) != 1 || !strings.Contains(out, "restricted recovery") {
		t.Fatal("expected file error")
	}
	mustStore(t, os.Remove(occupied))
	out, err := adminTerminal(t, binary, dir)
	mustStore(t, err)
	if !strings.Contains(out, password) {
		t.Fatal("did not resume original registration")
	}
}

func TestProxyAdministratorUnsafePasswordFile(t *testing.T) {
	binary, dir, _ := proxyFixture(t)
	_, err := adminTerminal(t, binary, dir)
	mustStore(t, err)
	root := filepath.Join(dir, "state")
	file := filepath.Join(root, "initial-admin-password")
	password := readInitialPassword(t, root)
	mustStore(t, os.Chmod(file, 0644))
	if out, err := adminTerminal(t, binary, dir); exitCode(err) != 1 || strings.Contains(out, password) {
		t.Fatal("unsafe credential file allowed startup")
	}
	if _, err := os.Stat(filepath.Join(root, "restricted-recovery.json")); err != nil {
		t.Fatal("missing recovery record")
	}
	out, err := adminTerminal(t, binary, dir, "--reset-admin", "admin")
	if exitCode(err) != 1 || !strings.Contains(out, "secure or remove") || strings.Contains(out, password) {
		t.Fatal("expected actionable refusal before changing credentials")
	}
	mustStore(t, os.Chmod(file, 0600))
	_, err = adminTerminal(t, binary, dir)
	mustStore(t, err)
	db := openServer(t, filepath.Join(root, "control", "server.db"))
	if scalar(t, db, "SELECT count(*) FROM startup_audit WHERE action='reset_admin' AND outcome='committed'") != "0" {
		t.Fatal("reset committed without a safe delivery path")
	}
	mustStore(t, db.Close())
	out, err = adminTerminal(t, binary, dir, "--reset-admin", "admin")
	mustStore(t, err)
	if !strings.Contains(out, "Temporary admin password: ") || strings.Contains(out, password) {
		t.Fatal("did not deliver replacement after correcting permissions")
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("obsolete initial password file remains")
	}
}

func TestProxyAdministratorInterruptedTerminal(t *testing.T) {
	binary := buildDiffStandaloneBinary(t)
	for _, step := range []string{"account-created", "delivery-claimed", "presented", "marked", "reset-claimed", "reset-presented"} {
		t.Run(step, func(t *testing.T) {
			dir := t.TempDir()
			reset := strings.HasPrefix(step, "reset-")
			if reset {
				_, err := adminTerminal(t, binary, dir)
				mustStore(t, err)
			}
			root := filepath.Join(dir, "state")
			cmd := adminWorker(t, dir, step)
			proc, err := terminaltest.StartPTY(cmd)
			mustStore(t, err)
			defer proc.Close()
			reader := bufio.NewScanner(proc.Terminal())
			var output strings.Builder
			for reader.Scan() && reader.Text() != step {
				output.WriteString(reader.Text() + "\n")
				if strings.HasPrefix(reader.Text(), "Agent: ") {
					break
				}
			}
			_ = cmd.Process.Kill()
			if proc.Wait() == nil || reader.Text() != step {
				t.Fatal("did not interrupt selected terminal write")
			}
			restart, err := adminTerminal(t, binary, dir)
			mustStore(t, err)
			if reset {
				if _, err := os.Stat(filepath.Join(root, "initial-admin-password")); !os.IsNotExist(err) {
					t.Fatal("stale initial password survived interrupted reset")
				}
				if strings.Contains(restart, "password: ") || strings.Contains(output.String(), "Temporary admin password: ") != (step == "reset-presented") {
					t.Fatal("unexpected reset delivery")
				}
			} else {
				password := readInitialPassword(t, root)
				if strings.Contains(restart, password) != (step == "account-created") || strings.Contains(output.String(), password) != (step == "presented" || step == "marked") || strings.Count(output.String()+restart, password) > 1 {
					t.Fatal("unexpected initial delivery")
				}
			}
			db := openServer(t, filepath.Join(root, "control", "server.db"))
			action := "deliver_initial"
			if reset {
				action = "reset_admin"
			}
			actual := scalar(t, db, `SELECT coalesce(receipt.outcome,'unknown') FROM startup_audit issued
				LEFT JOIN startup_audit receipt ON receipt.related=issued.id AND receipt.action='presentation'
				WHERE issued.action='`+action+`'`)
			want := "unknown"
			if step == "account-created" || step == "marked" {
				want = "written"
			}
			if actual != want {
				t.Fatalf("terminal receipt %s, want %s", actual, want)
			}
			t.Logf("presentation evidence=%s", actual)
		})
	}
}

func TestProxyAdministratorResetChecksOriginalIdentity(t *testing.T) {
	binary, dir, _ := proxyFixture(t)
	_, err := adminTerminal(t, binary, dir)
	mustStore(t, err)
	db := openServer(t, filepath.Join(dir, "state", "control", "server.db"))
	mustStore(t, db.Exec("UPDATE users SET id='unrelated' WHERE username='admin'"))
	mustStore(t, db.Close())
	out, err := adminTerminal(t, binary, dir, "--reset-admin", "admin")
	if exitCode(err) != 1 || !strings.Contains(out, "restricted recovery") || strings.Contains(out, "password: ") {
		t.Fatal("reset accepted replacement identity")
	}
}

func TestProxyAdministratorRefusesUnrecordedCredentialChange(t *testing.T) {
	binary, dir, _ := proxyFixture(t)
	_, err := adminTerminal(t, binary, dir)
	mustStore(t, err)
	root := filepath.Join(dir, "state")
	mustStore(t, os.Remove(filepath.Join(root, "initial-admin-password")))
	db := openServer(t, filepath.Join(root, "control", "server.db"))
	mustStore(t, db.Exec("PRAGMA foreign_keys=OFF; UPDATE users SET credential_version='missing'"))
	mustStore(t, db.Close())
	out, err := adminTerminal(t, binary, dir)
	if exitCode(err) != 1 || !strings.Contains(out, "restricted recovery") {
		t.Fatal("unrecorded change bypassed initial delivery checks")
	}
}
