package sync

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hackycy/hackycy-cli/internal/gitprocess"
)

func runGit(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %q: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func put(t *testing.T, dir, file, value string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, file), []byte(value), 0o600); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) (source, target, id string) {
	t.Helper()
	if err := exec.Command("git", "--no-lazy-fetch", "--version").Run(); err != nil {
		t.Skip("git sync requires Git 2.45+")
	}
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_DEFAULT_HASH", "sha1")
	source = t.TempDir()
	target = filepath.Join(t.TempDir(), "store"+string(os.PathListSeparator)+"B")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, root := range []string{source, target} {
		runGit(t, root, "init", "-q")
		runGit(t, root, "config", "user.name", "Fixture")
		runGit(t, root, "config", "user.email", "fixture@example.test")
		put(t, root, "code", "bug\n")
		runGit(t, root, "add", "code")
		runGit(t, root, "commit", "-qm", filepath.Base(root))
	}
	put(t, source, "code", "fixed\n")
	runGit(t, source, "commit", "-qam", "fix")
	return source, target, runGit(t, source, "rev-parse", "HEAD")
}

func TestRejectInvalidInputs(t *testing.T) {
	source, target, id := fixture(t)
	git := localGit(&gitprocess.Runner{})
	expect := func(cwd, hash, path, message string) {
		t.Helper()
		_, err := git.synchronize(t.Context(), cwd, hash, path, false, nil)
		if err == nil || !strings.Contains(err.Error(), message) {
			t.Fatalf("sync %s %s: %v, want %q", hash, path, err, message)
		}
	}
	expect(t.TempDir(), id, target, "source:")
	expect(source, id, t.TempDir(), "target:")
	expect(source, id, "https://example.test/repo", "local Git worktree")
	expect(source, id, source, "different Git worktrees")
	if link := filepath.Join(t.TempDir(), "alias"); os.Symlink(source, link) == nil {
		expect(source, id, link, "different Git worktrees")
	}
	subdir := filepath.Join(target, "sub")
	if err := os.Mkdir(subdir, 0o700); err != nil {
		t.Fatal(err)
	}
	expect(source, id, subdir, "root of a Git worktree")
	unborn := t.TempDir()
	runGit(t, unborn, "init", "-q")
	expect(source, id, unborn, "valid HEAD")
	bare := t.TempDir()
	runGit(t, bare, "init", "-q", "--bare")
	expect(source, id, bare, "local Git worktree")
	sha256 := t.TempDir()
	runGit(t, sha256, "init", "-q", "--object-format=sha256")
	expect(source, id, sha256, "incompatible Git object formats")
	for _, hash := range []string{"HEAD", "abc", id + "^", "--help", "1234xyz"} {
		expect(source, hash, target, "commit hash")
	}
	expect(source, strings.Repeat("f", 40), target, "not found")
	expect(source, runGit(t, source, "rev-parse", "HEAD:code"), target, "does not identify a commit")
	parent := runGit(t, source, "rev-parse", "HEAD^")
	expect(source, parent, target, "root commit")
	merge := runGit(t, source, "commit-tree", "HEAD^{tree}", "-p", id, "-p", parent, "-m", "merge")
	expect(source, merge, target, "merge commits")
	runGit(t, source, "update-index", "--add", "--cacheinfo", "160000,"+id+",external")
	runGit(t, source, "commit", "-qm", "submodule")
	expect(source, runGit(t, source, "rev-parse", "HEAD"), target, "submodule changes")
	if got := runGit(t, target, "status", "--porcelain"); got != "" {
		t.Fatalf("changed target: %s", got)
	}
}

func TestDoesNotApplyToBusyOrDirtyTarget(t *testing.T) {
	source, target, id := fixture(t)
	git := localGit(&gitprocess.Runner{})
	reject := func(message string) {
		t.Helper()
		_, err := git.synchronize(t.Context(), source, id, target, false, nil)
		if err == nil || !strings.Contains(err.Error(), message) {
			t.Fatalf("sync: %v, want %q", err, message)
		}
	}
	for _, marker := range []string{"MERGE_HEAD", "CHERRY_PICK_HEAD", "rebase-merge", "sequencer", "REVERT_HEAD", "index.lock"} {
		put(t, filepath.Join(target, ".git"), marker, "")
		reject("operation in progress")
		if err := os.Remove(filepath.Join(target, ".git", marker)); err != nil {
			t.Fatal(err)
		}
	}
	put(t, target, "scratch", "untracked")
	reject("must be clean")
	runGit(t, target, "add", "scratch")
	reject("must be clean")
	runGit(t, target, "commit", "-qm", "keep file")
	put(t, target, "scratch", "unstaged")
	reject("must be clean")
	if got := runGit(t, target, "diff", "--name-only"); got != "scratch" {
		t.Fatalf("unexpected changes: %s", got)
	}
}

func TestInteractivePreviewChecksTargetAfterSelection(t *testing.T) {
	source, target, id := fixture(t)
	git := localGit(&gitprocess.Runner{})
	_, err := git.synchronize(t.Context(), source, "", target, true, func([]commit) ([]string, error) {
		put(t, target, "scratch", "added while selecting")
		return []string{id}, nil
	})
	if err == nil || !strings.Contains(err.Error(), "must be clean") {
		t.Fatalf("preview for a target changed during selection: %v", err)
	}
}

func TestNoWriteWhenPatchCheckFails(t *testing.T) {
	source, target, _ := fixture(t)
	put(t, source, "local", "incoming")
	runGit(t, source, "add", "local")
	runGit(t, source, "commit", "-qm", "add local file")
	id := runGit(t, source, "rev-parse", "HEAD")
	put(t, filepath.Join(target, ".git", "info"), "exclude", "local\n")
	put(t, target, "local", "ignored merchant settings")
	for _, dryRun := range []bool{true, false} {
		_, err := localGit(&gitprocess.Runner{}).synchronize(t.Context(), source, id, target, dryRun, nil)
		if err == nil || !strings.Contains(err.Error(), "patch check failed") {
			t.Fatalf("sync: %v", err)
		}
		if data, err := os.ReadFile(filepath.Join(target, "local")); err != nil || string(data) != "ignored merchant settings" {
			t.Fatalf("ignored file: %q %v", data, err)
		}
	}
}

func TestRecheckTargetAndCleanTemporaryObjects(t *testing.T) {
	for _, scenario := range []string{"cancel", "cancel between commits", "head changed", "new file", "success", "dry run"} {
		t.Run(scenario, func(t *testing.T) {
			source, target, id := fixture(t)
			spec := id
			switch scenario {
			case "cancel between commits", "head changed":
				spec += "," + commitFile(t, source, "code", "final\n", "second fix")
			case "new file":
				spec += "^.." + commitFile(t, source, "code", "final\n", "second fix")
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var dir string
			native := &gitprocess.Runner{}
			git := localGit(runnerFunc(func(ctx context.Context, args []string, in []byte, env []string) (gitprocess.Output, error) {
				if slices.Contains(args, "merge-tree") {
					for _, entry := range env {
						if v, ok := strings.CutPrefix(entry, "GIT_OBJECT_DIRECTORY="); ok {
							dir = v
						}
					}
					if dir == "" || !slices.Contains(args, "--no-lazy-fetch") {
						t.Fatal("merge must use isolated local objects")
					}
				}
				out, err := native.RunInputEnv(ctx, args, in, env)
				if scenario == "cancel between commits" && slices.Contains(args, "merge-tree") && err == nil && out.ExitCode == 0 {
					cancel()
				}
				if slices.Contains(args, "--check") && err == nil && out.ExitCode == 0 {
					switch scenario {
					case "cancel":
						cancel()
					case "head changed":
						runGit(t, target, "commit", "--allow-empty", "-qm", "concurrent update")
					case "new file":
						put(t, target, "scratch", "concurrent edit")
					}
				}
				return out, err
			}))
			_, err := git.synchronize(ctx, source, spec, target, scenario == "dry run", nil)
			switch scenario {
			case "cancel", "cancel between commits":
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("sync: %v", err)
				}
			case "head changed":
				if err == nil || !strings.Contains(err.Error(), "HEAD changed") {
					t.Fatalf("sync: %v", err)
				}
			case "new file":
				if err == nil || !strings.Contains(err.Error(), "must be clean") {
					t.Fatalf("sync: %v", err)
				}
			default:
				if err != nil {
					t.Fatal(err)
				}
			}
			if _, err := os.Stat(dir); dir == "" || !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("temporary objects %q: %v", dir, err)
			}
			want := "bug\n"
			if scenario == "success" {
				want = "fixed\n"
			}
			if data, err := os.ReadFile(filepath.Join(target, "code")); err != nil || string(data) != want {
				t.Fatalf("target code: %q %v", data, err)
			}
		})
	}
}
