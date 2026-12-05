//go:build acceptance

package acceptance

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hackycy/hackycy-cli/internal/terminaltest"
)

func TestStandaloneNPMPackageSettings(t *testing.T) {
	root := t.TempDir()
	binary := standaloneBinaryOutputPath(filepath.Join(root, "ycy"))
	build := exec.Command("go", "build", "-trimpath", "-o", binary, "./cmd/ycy")
	build.Dir = repositoryRoot(t)
	build.Env = environmentWith(map[string]string{"CGO_ENABLED": "0", "GOTOOLCHAIN": "go1.26.7", "GOWORK": "off"})
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build ycy: %v\n%s", err, output)
	}
	workspace := filepath.Join(root, "workspace")
	writeStandaloneZIPFile(t, workspace, "package.json", `{"private":true,"workspaces":["packages/*"]}`)
	writeStandaloneZIPFile(t, workspace, "packages/a/package.json", `{"name":"@example/a"}`)
	writeStandaloneZIPFile(t, workspace, "packages/b/package.json", `{"name":"example-beta"}`)
	writeStandaloneZIPFile(t, workspace, "packages/c/package.json", `{"name":"example-gamma"}`)
	invocationDirectory := filepath.Join(workspace, "packages", "c", "src")
	if err := os.Mkdir(invocationDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(root, "bin")
	launcher := map[string]string{"darwin": "open", "linux": "gio"}[runtime.GOOS]
	if launcher != "" {
		writeStandaloneZIPFile(t, bin, launcher, `#!/bin/sh
if [ "$1" = 'open' ]; then shift; fi
printf '%s\n' "$1" >> "$YCY_NPM_TEST_LOG"
if [ "$YCY_NPM_TEST_FAIL" = slow ]; then exec /bin/sleep 30; fi
case "$YCY_NPM_TEST_FAIL" in delay|delay-fail) /bin/sleep 0.2;; esac
case "$1:$YCY_NPM_TEST_FAIL" in */example-beta/access:1|*/example-beta/access:delay-fail) exit 4;; esac
`)
		if err := os.Chmod(filepath.Join(bin, launcher), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	const (
		first = "https://www.npmjs.com/package/@example/a/access\n"
		beta  = "https://www.npmjs.com/package/example-beta/access\n"
		gamma = "https://www.npmjs.com/package/example-gamma/access\n"
		list  = "Found 3 npm packages:\n  @example/a\n  example-beta\n  example-gamma\n"
	)
	newCommand := func(ctx context.Context, log, term, fail string, args ...string) *exec.Cmd {
		command := exec.CommandContext(ctx, binary, append([]string{"npm", "open", "package-settings"}, args...)...)
		command.Dir = invocationDirectory
		command.Env = environmentWith(map[string]string{
			"PATH": bin, "CI": "", "NO_COLOR": "1", "TERM": term, "HOME": root, "USERPROFILE": root,
			"YCY_NPM_TEST_LOG": log, "YCY_NPM_TEST_FAIL": fail,
		})
		return command
	}
	t.Run("requires terminal unless batch", func(t *testing.T) {
		log := filepath.Join(t.TempDir(), "open.log")
		command := newCommand(t.Context(), log, "dumb", "")
		got, err := command.CombinedOutput()
		if exitCode(err) != 1 || !strings.Contains(string(got), "use --batch") {
			t.Fatalf("noninteractive command = %q, %v", got, err)
		}
		if _, err := os.Stat(log); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("noninteractive command touched browser log: %v", err)
		}
	})
	if launcher == "" {
		return // The native Windows browser opens through ShellExecute, which PATH cannot stub.
	}
	t.Run("batch opens full workspace and reports failures", func(t *testing.T) {
		log := filepath.Join(t.TempDir(), "open.log")
		command := newCommand(t.Context(), log, "dumb", "1", "--batch")
		var diagnostics bytes.Buffer
		command.Stderr = &diagnostics
		output, err := command.Output()
		if exitCode(err) != 1 || string(output) != list {
			t.Fatalf("batch command = %q, %v, stderr %q", output, err, diagnostics.String())
		}
		if !strings.Contains(diagnostics.String(), "https://www.npmjs.com/package/example-beta/access") ||
			!strings.Contains(diagnostics.String(), "failed to open 1") {
			t.Fatalf("batch diagnostics = %q", diagnostics.String())
		}
		assertNPMOpenLog(t, log, first+beta+gamma)
	})
	for _, test := range []struct {
		name, term, fail string
		steps            []npmInputStep
		wantLog          string
		wantSummary      string
		wantCode         int
	}{
		{name: "plain stops on q and Enter", term: "dumb",
			steps: []npmInputStep{{keys: "q\r"}}, wantSummary: "Opened 0 · Pending 3 · Failed 0"},
		{name: "rich stops on Esc alone", term: "xterm-256color",
			steps: []npmInputStep{{keys: "\x1b"}}, wantSummary: "Opened 0 · Pending 3 · Failed 0"},
		{name: "rich stops on Esc while filtering", term: "xterm-256color",
			steps: []npmInputStep{{keys: "/", waitFor: "type filter"}, {keys: "\x1b"}}, wantSummary: "Opened 0 · Pending 3 · Failed 0"},
		{name: "plain selects by number and reopens", term: "dumb",
			steps: []npmInputStep{
				{keys: "x3\r", waitFor: "enter a number between 1 and 3"},
				{keys: "3\r", waitFor: "3) example-gamma - Opened"},
				{keys: "1\r", waitFor: "1) @example/a - Opened"},
				{keys: "3\r", waitFor: "3) example-gamma - Opened"},
				{keys: "q\r"},
			}, wantLog: gamma + first + gamma, wantSummary: "Opened 2 · Pending 1 · Failed 0"},
		{name: "rich selects in chosen order and keeps focus", term: "xterm-256color", fail: "delay",
			steps: []npmInputStep{
				{keys: "\x1b[B\x1b[B\r", waitFor: "enter open · esc stop"},
				{keys: "\r", waitFor: "enter open · esc stop"},
				{keys: "\x1b[A\r", waitFor: "enter open · esc stop"},
				{keys: "\x1b[A\r", waitFor: "enter open · esc stop"},
				{keys: "\r", waitFor: "enter open · esc stop"},
				{keys: "\x1b"},
			}, wantLog: gamma + gamma + beta + first + first, wantSummary: "Opened 3 · Pending 0 · Failed 0"},
		{name: "rich continues after failure", term: "xterm-256color", fail: "delay-fail",
			steps: []npmInputStep{
				{keys: "\x1b[B\r", waitFor: "enter open · esc stop"},
				{keys: "\x1b[B\r", waitFor: "enter open · esc stop"},
				{keys: "\x1b"},
			}, wantLog: beta + gamma, wantSummary: "Opened 1 · Pending 1 · Failed 1", wantCode: 1},
		{name: "rich cancels a slow launch", term: "xterm-256color", fail: "slow",
			steps:   []npmInputStep{{keys: "\x1b[B\r", waitFor: "- Opening"}, {keys: "\r\r\x1b"}},
			wantLog: beta, wantSummary: "Opened 0 · Pending 3 · Failed 0"},
		{name: "plain interrupt", term: "dumb", steps: []npmInputStep{{interrupt: true}},
			wantSummary: "Opened 0 · Pending 3 · Failed 0", wantCode: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			log := filepath.Join(t.TempDir(), "open.log")
			command := newCommand(ctx, log, test.term, test.fail)
			process, screen, stdout := startNPMPTY(t, command, 100, 22)
			rich := test.term != "dumb"
			prompt := "Enter a number to open or q to quit"
			if rich {
				prompt = "enter open · esc stop"
			}
			waitForNPMPrompt(t, ctx, process, screen, prompt, rich)
			assertNPMOpenLog(t, log, "")
			for _, step := range test.steps {
				offset := len(screen.String())
				if step.interrupt {
					if err := command.Process.Signal(os.Interrupt); err != nil {
						t.Fatal(err)
					}
				} else {
					sendNPMInput(t, process, step.keys)
				}
				if step.waitFor != "" {
					waitForNPMOutputAfter(t, ctx, process, screen, step.waitFor, offset)
				}
				if test.fail == "slow" && step.waitFor != "" {
					waitForNPMOpenCount(t, ctx, log, 1)
				}
			}
			err := process.Wait()
			if ctx.Err() != nil || exitCode(err) != test.wantCode {
				t.Fatalf("interactive exit = %v, context %v, stdout %q, terminal %q", err, ctx.Err(), stdout.String(), screen.String())
			}
			lines := strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
			if len(lines) != 4 || lines[0] != test.wantSummary || terminaltest.ContainsTerminalControl(stdout.Bytes()) {
				t.Errorf("stdout = %q; want the summary %q and 3 package rows", stdout.String(), test.wantSummary)
			}
			assertNPMOpenLog(t, log, test.wantLog)
			if test.fail == "delay" && !strings.Contains(screen.String(), "Opened") {
				t.Errorf("terminal did not mark an opened package: %q", screen.String())
			}
			if test.fail == "delay-fail" && !strings.Contains(screen.String(), "Failed") {
				t.Errorf("terminal did not mark a failed package: %q", screen.String())
			}
			if rich {
				waitForNPMPrompt(t, ctx, process, screen, "\x1b[?1049l", false)
				waitForNPMPrompt(t, ctx, process, screen, "\x1b[?1002l", false)
			}
		})
	}
	t.Run("rich long list scrolls to and opens its last package", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		workspace := t.TempDir()
		writeStandaloneZIPFile(t, workspace, "package.json", `{"private":true,"workspaces":["packages/*"]}`)
		for index := 0; index < 72; index++ {
			name := fmt.Sprintf("scroll-package-%02d", index)
			if index == 71 {
				name = "workspace-last-package"
			}
			writeStandaloneZIPFile(t, workspace, filepath.Join("packages", name, "package.json"), fmt.Sprintf(`{"name":%q}`, name))
		}
		log := filepath.Join(t.TempDir(), "open.log")
		command := newCommand(ctx, log, "xterm-256color", "delay")
		command.Dir = workspace
		process, screen, stdout := startNPMPTY(t, command, 60, 13)
		waitForNPMPrompt(t, ctx, process, screen, "scroll-package-00", true)
		if strings.Contains(screen.String(), "workspace-last-package") {
			t.Fatal("last row was shown before scrolling")
		}
		sendNPMInput(t, process, "\x1b[F")
		waitForNPMPrompt(t, ctx, process, screen, "workspace-last-package", false)
		assertNPMOpenLog(t, log, "")
		offset := len(screen.String())
		sendNPMInput(t, process, "\r")
		waitForNPMOutputAfter(t, ctx, process, screen, "enter open · esc stop", offset)
		sendNPMInput(t, process, "\x1b")
		if err := process.Wait(); err != nil {
			t.Fatalf("stop = %v; terminal %q", err, screen.String())
		}
		assertNPMOpenLog(t, log, "https://www.npmjs.com/package/workspace-last-package/access\n")
		result := strings.Split(strings.TrimSpace(stdout.String()), "\n")
		if len(result) != 73 || !strings.Contains(result[1], "Pending       scroll-package-00") || !strings.Contains(result[72], "Opened        workspace-last-package") {
			t.Fatalf("final result did not retain all 72 package statuses: %q", stdout.String())
		}
		waitForNPMPrompt(t, ctx, process, screen, "\x1b[?1049l", false)
	})
}

type npmInputStep struct {
	keys, waitFor string
	interrupt     bool
}

func startNPMPTY(t *testing.T, command *exec.Cmd, width, height uint16) (*terminaltest.PTYProcess, *npmPTYBuffer, *bytes.Buffer) {
	t.Helper()
	var stdout bytes.Buffer
	command.Stdout = &stdout
	process, err := terminaltest.StartPTYWithSize(command, width, height)
	if err != nil {
		if errors.Is(err, terminaltest.ErrPTYUnsupported) {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	var screen npmPTYBuffer
	readDone := make(chan struct{})
	go func() {
		_, _ = io.Copy(&screen, process.Terminal())
		close(readDone)
	}()
	t.Cleanup(func() { _ = process.Close(); <-readDone })
	return process, &screen, &stdout
}

func sendNPMInput(t *testing.T, process *terminaltest.PTYProcess, keys string) {
	t.Helper()
	if _, err := io.WriteString(process.Terminal(), keys); err != nil {
		t.Fatal(err)
	}
}

func waitForNPMOpenCount(t *testing.T, ctx context.Context, log string, count int) {
	t.Helper()
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for {
		data, _ := os.ReadFile(log)
		if strings.Count(string(data), "\n") >= count {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("waiting for %d browser launches: %v, log %q", count, ctx.Err(), data)
		case <-tick.C:
		}
	}
}

func assertNPMOpenLog(t *testing.T, file, want string) {
	t.Helper()
	if got, err := os.ReadFile(file); (err != nil && !(want == "" && errors.Is(err, os.ErrNotExist))) || string(got) != want {
		t.Fatalf("browser log = %q, %v; want %q", got, err, want)
	}
}

type npmPTYBuffer struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (buffer *npmPTYBuffer) Write(p []byte) (int, error) {
	buffer.mu.Lock()
	defer buffer.mu.Unlock()
	return buffer.buffer.Write(p)
}

func (buffer *npmPTYBuffer) String() string {
	buffer.mu.Lock()
	defer buffer.mu.Unlock()
	return buffer.buffer.String()
}

func waitForNPMPrompt(t *testing.T, ctx context.Context, process *terminaltest.PTYProcess, screen *npmPTYBuffer, want string, respond bool) {
	t.Helper()
	waitForNPMOutput(t, ctx, process, screen, want, 0, respond)
}

func waitForNPMOutputAfter(t *testing.T, ctx context.Context, process *terminaltest.PTYProcess, screen *npmPTYBuffer, want string, offset int) {
	t.Helper()
	waitForNPMOutput(t, ctx, process, screen, want, offset, false)
}

func waitForNPMOutput(t *testing.T, ctx context.Context, process *terminaltest.PTYProcess, screen *npmPTYBuffer, want string, offset int, respond bool) {
	t.Helper()
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for {
		output := screen.String()
		if strings.Contains(output[offset:], want) {
			return
		}
		if respond && (strings.Contains(output, "\x1b]11;?") || strings.Contains(output, "\x1b[6n")) {
			if _, err := io.WriteString(process.Terminal(), "\x1b]11;rgb:0000/0000/0000\x1b\\\x1b[1;1R"); err != nil {
				t.Fatal(err)
			}
			respond = false
		}
		select {
		case <-ctx.Done():
			t.Fatalf("waiting for %q: %v, terminal %q", want, ctx.Err(), output)
		case <-tick.C:
		}
	}
}
