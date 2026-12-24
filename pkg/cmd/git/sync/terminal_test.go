package sync

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hackycy/hackycy-cli/internal/terminal"
	"github.com/hackycy/hackycy-cli/internal/terminaltest"
	commandfactory "github.com/hackycy/hackycy-cli/pkg/cmd/factory"
	"github.com/hackycy/hackycy-cli/pkg/cmdutil"
)

func TestSyncPlainSelection(t *testing.T) {
	source, target, _ := fixture(t)
	commitFile(t, source, "skipped", "unrelated\n", "unrelated change")
	commitFile(t, source, "code", "final\n", "follow-up fix")
	targetHead := runGit(t, target, "rev-parse", "HEAD")
	for _, tc := range []struct {
		name, input, wantCode, wantStatus string
		dryRun                            bool
		wantErr                           error
	}{
		{name: "preview", input: "\n1,3\n", wantCode: "bug\n", dryRun: true},
		{name: "cancel", input: "q\n", wantCode: "bug\n", wantErr: terminal.ErrInteractionCancelled},
		{name: "apply", input: "1,3\n", wantCode: "final\n", wantStatus: "M code"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			streams := terminaltest.NewRedirectedStreams(tc.input)
			factory := commandfactory.New(commandfactory.Options{
				Capabilities:     terminal.Capabilities{Interaction: terminal.PlainInteractive},
				IOStreams:        cmdutil.IOStreams{In: streams.Stdin, Out: streams.Stdout, ErrOut: streams.Stderr},
				WorkingDirectory: func() (string, error) { return source, nil },
			})
			cmd := NewCmdSync(factory, nil)
			cmd.SilenceErrors, cmd.SilenceUsage = true, true
			args := []string{target}
			if tc.dryRun {
				args = append(args, "-d")
			}
			cmd.SetArgs(args)
			if err := cmd.ExecuteContext(t.Context()); !errors.Is(err, tc.wantErr) {
				t.Fatalf("sync: %v, want %v", err, tc.wantErr)
			}
			prompt := streams.Stderr.String()
			if !strings.Contains(prompt, "Select commit numbers") || !strings.Contains(prompt, "follow-up fix") || !strings.Contains(prompt, "unrelated change") {
				t.Fatalf("unexpected selection prompt: %q", prompt)
			}
			output := streams.Stdout.String()
			if tc.wantErr != nil {
				if output != "" {
					t.Fatalf("cancelled sync wrote stdout: %q", output)
				}
			} else {
				first, second := strings.Index(output, " fix\n"), strings.Index(output, " follow-up fix\n")
				if first < 0 || second <= first || strings.Contains(output, "unrelated change") {
					t.Fatalf("unexpected commit order or selection: %q", output)
				}
			}
			if tc.dryRun && (!strings.Contains(prompt, "at least one selection is required") || !strings.Contains(output, "would be synchronized")) {
				t.Fatalf("expected empty selection to be rejected and a preview to follow: %q, %q", prompt, output)
			}
			if got, err := os.ReadFile(filepath.Join(target, "code")); err != nil || string(got) != tc.wantCode {
				t.Fatalf("target code = %q, %v", got, err)
			}
			if head, status := runGit(t, target, "rev-parse", "HEAD"), runGit(t, target, "--no-optional-locks", "status", "--porcelain"); head != targetHead || status != tc.wantStatus {
				t.Fatalf("target HEAD = %s, status = %q", head, status)
			}
		})
	}
}
