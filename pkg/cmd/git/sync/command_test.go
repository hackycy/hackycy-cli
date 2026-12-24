package sync

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/hackycy/hackycy-cli/internal/gitprocess"
	commandfactory "github.com/hackycy/hackycy-cli/pkg/cmd/factory"
)

func TestNewCmdSync(t *testing.T) {
	factory := commandfactory.New(commandfactory.Options{})
	for _, tc := range []struct {
		args           []string
		commit, target string
		dryRun         bool
	}{
		{args: []string{}},
		{args: []string{"abcd", "../target", "extra"}},
		{args: []string{"", "../target"}},
		{args: []string{""}},
		{args: []string{"abcd", ""}},
		{args: []string{"abcd"}, target: "abcd"},
		{args: []string{"../target"}, target: "../target"},
		{args: []string{"-d", "../target"}, target: "../target", dryRun: true},
		{args: []string{"abcd", "../target"}, commit: "abcd", target: "../target"},
		{args: []string{"abcd", "../target", "-d"}, commit: "abcd", target: "../target", dryRun: true},
		{args: []string{"abcd", "../target", "--dry-run"}, commit: "abcd", target: "../target", dryRun: true},
		{args: []string{"abcd..efab", "../target"}, commit: "abcd..efab", target: "../target"},
		{args: []string{"abcd^..efab", "../target", "-d"}, commit: "abcd^..efab", target: "../target", dryRun: true},
		{args: []string{"abcd,efab", "../target"}, commit: "abcd,efab", target: "../target"},
	} {
		var got *Options
		cmd := NewCmdSync(factory, func(o *Options) error {
			got = o
			return nil
		})
		cmd.SetOut(io.Discard)
		cmd.SetErr(io.Discard)
		cmd.SetArgs(tc.args)
		err := cmd.ExecuteContext(t.Context())
		if tc.target == "" {
			if err == nil || got != nil {
				t.Fatalf("invalid args %q reached runner: %#v, %v", tc.args, got, err)
			}
			continue
		}
		if err != nil || got == nil || got.Commit != tc.commit || got.Target != tc.target || got.DryRun != tc.dryRun ||
			got.Context != t.Context() || got.Git != factory.GitRunner() || got.Terminal != factory.Terminal || got.WorkingDirectory == nil {
			t.Fatalf("args %q: %#v, %v", tc.args, got, err)
		}
	}
}

type runnerFunc func(context.Context, []string, []byte, []string) (gitprocess.Output, error)

func (f runnerFunc) RunInputEnv(ctx context.Context, args []string, in []byte, env []string) (gitprocess.Output, error) {
	return f(ctx, args, in, env)
}

func TestVersionAndLocalEnvironment(t *testing.T) {
	for _, version := range []string{"git version 2.44.9", "git version 2.45.0.windows.1", "git version 2.50.1 (Apple Git-155)", "unknown"} {
		t.Setenv("GIT_DIR", "wrong")
		t.Setenv("GIT_INDEX_FILE", "wrong")
		t.Setenv("GIT_ALLOW_PROTOCOL", "https")
		git := localGit(runnerFunc(func(_ context.Context, args []string, _ []byte, env []string) (gitprocess.Output, error) {
			if !slices.Equal(args, []string{"--version"}) || !slices.Contains(env, "GIT_NO_LAZY_FETCH=1") || !slices.Contains(env, "GIT_ALLOW_PROTOCOL=") ||
				slices.Contains(env, "GIT_DIR=wrong") || slices.Contains(env, "GIT_INDEX_FILE=wrong") || slices.Contains(env, "GIT_ALLOW_PROTOCOL=https") {
				t.Fatal("unexpected Git arguments or environment")
			}
			return gitprocess.Output{Stdout: []byte(version)}, nil
		}))
		supported := strings.Contains(version, "2.45") || strings.Contains(version, "2.50")
		if err := git.checkVersion(t.Context()); (err == nil) != supported {
			t.Errorf("version %q: %v", version, err)
		}
	}
}

func TestRejectAmbiguousObjectPrefix(t *testing.T) {
	git := localGit(runnerFunc(func(_ context.Context, args []string, _ []byte, _ []string) (gitprocess.Output, error) {
		if !slices.Contains(args, "--disambiguate=abcd") {
			t.Fatal(args)
		}
		return gitprocess.Output{Stdout: []byte("abcd1\nabcd2\n")}, nil
	}))
	if _, err := git.inspectCommit(t.Context(), repository{}, "ABCD"); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("inspectCommit: %v", err)
	}
}

func TestMergeErrorsAreNotClean(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := localGit(&gitprocess.Runner{}).synchronize(ctx, "", "", "", false, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
	for _, code := range []int{0, 1, 128} {
		git := localGit(runnerFunc(func(context.Context, []string, []byte, []string) (gitprocess.Output, error) {
			return gitprocess.Output{ExitCode: code, Stdout: []byte("not a tree")}, nil
		}))
		if _, _, err := git.merge(t.Context(), "", "abcd", mergeStep{}); err == nil {
			t.Fatalf("accepted invalid merge output for exit %d", code)
		}
	}
}
