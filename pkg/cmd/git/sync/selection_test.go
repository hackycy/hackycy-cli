package sync

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hackycy/hackycy-cli/internal/gitprocess"
	"github.com/hackycy/hackycy-cli/internal/terminal"
)

func commitFile(t *testing.T, repo, name, contents, message string) string {
	t.Helper()
	put(t, repo, name, contents)
	runGit(t, repo, "add", "--", name)
	runGit(t, repo, "commit", "-qm", message)
	return runGit(t, repo, "rev-parse", "HEAD")
}

func TestRecentCommitsFiltersAndLimitsSourceHEADHistory(t *testing.T) {
	t.Setenv("GIT_COMMITTER_DATE", "2020-01-01T00:00:00Z")
	source, _, first := fixture(t)
	git := localGit(&gitprocess.Runner{})
	candidates, err := git.recentCommits(t.Context(), repository{root: source})
	if err != nil || len(candidates) != 1 || candidates[0].id != first {
		t.Fatalf("only the non-root commit should be listed: %v, %v", candidates, err)
	}
	root := runGit(t, source, "rev-parse", "HEAD^")
	var ids []string
	for i := range 22 {
		runGit(t, source, "commit", "--allow-empty", "-qm", fmt.Sprintf("candidate %d", i))
		ids = append(ids, runGit(t, source, "rev-parse", "HEAD"))
	}
	t.Setenv("GIT_COMMITTER_DATE", "2020-01-02T00:00:00Z")
	side := runGit(t, source, "commit-tree", "HEAD^{tree}", "-p", root, "-m", "merged branch")
	unmerged := runGit(t, source, "commit-tree", "HEAD^{tree}", "-p", root, "-m", "unmerged branch")
	runGit(t, source, "update-ref", "refs/heads/unmerged", unmerged)
	merge := runGit(t, source, "commit-tree", "HEAD^{tree}", "-p", ids[len(ids)-1], "-p", side, "-m", "merge")
	runGit(t, source, "checkout", "--detach", "-q", merge)
	ids = append(ids, side)
	candidates, err = git.recentCommits(t.Context(), repository{root: source})
	if err != nil || len(candidates) != 20 {
		t.Fatalf("got %d eligible commits, %v", len(candidates), err)
	}
	for i, c := range candidates {
		if want := ids[len(ids)-1-i]; c.id != want {
			t.Fatalf("candidate %d: %s, want %s", i+1, c.id, want)
		}
	}
}

func TestRecentCommitsWithEmptyOrShallowHistory(t *testing.T) {
	source, _, _ := fixture(t)
	git := localGit(&gitprocess.Runner{})
	unborn := t.TempDir()
	runGit(t, unborn, "init", "-q")
	shallow := filepath.Join(t.TempDir(), "shallow")
	runGit(t, source, "clone", "-q", "--no-local", "--depth=1", source, shallow)
	for _, root := range []string{unborn, shallow} {
		if _, err := git.recentCommits(t.Context(), repository{root: root}); !errors.Is(err, errNoRecentCommits) {
			t.Errorf("recent commits in %s: %v", root, err)
		}
	}
}

func TestRangeBoundaries(t *testing.T) {
	src, dst, b := fixture(t)
	a := runGit(t, src, "rev-parse", "HEAD^")
	c := commitFile(t, src, "extra", "details\n", "more details")
	d := commitFile(t, src, "final", "done\n", "last change")
	for _, tc := range []struct {
		spec     string
		paths    []string
		subjects []string
	}{
		{b, []string{"code"}, []string{"fix"}},
		{a + ".." + d, []string{"code", "extra", "final"}, []string{"fix", "more details", "last change"}},
		{b[:10] + "^.." + d[:10], []string{"code", "extra", "final"}, []string{"fix", "more details", "last change"}},
		{b + ".." + d, []string{"extra", "final"}, []string{"more details", "last change"}},
		{c + "^.." + c, []string{"extra"}, []string{"more details"}},
		{b + ".." + b[:10], nil, nil},
		{a + ".." + a, nil, nil},
	} {
		t.Run(tc.spec, func(t *testing.T) {
			res, err := localGit(&gitprocess.Runner{}).synchronize(t.Context(), src, tc.spec, dst, true, nil)
			if err != nil {
				t.Fatal(err)
			}
			var paths []string
			for _, ch := range res.changes {
				paths = append(paths, ch.path)
			}
			if !slices.Equal(paths, tc.paths) {
				t.Fatalf("paths %q, want %q", paths, tc.paths)
			}
			output := terminal.RenderPlain(*syncDocument(res))
			if tc.spec == b {
				if !strings.Contains(output, "  Commit   ") || strings.Contains(output, "Mode") {
					t.Fatalf("single commit output changed: %s", output)
				}
			} else if !strings.Contains(output, tc.spec) || !strings.Contains(output, "Commit range") {
				t.Fatalf("missing range in output: %s", output)
			}
			for _, subject := range tc.subjects {
				_, remaining, found := strings.Cut(output, " "+subject+"\n")
				if !found {
					t.Fatalf("missing or out of order %q: %s", subject, output)
				}
				output = remaining
			}
		})
	}
	if got := runGit(t, dst, "status", "--porcelain"); got != "" {
		t.Fatalf("dry run changed target: %s", got)
	}
}

func TestRangeMergesNetChangeOnly(t *testing.T) {
	src, dst, b := fixture(t)
	c := commitFile(t, src, "code", "revised\n", "revise")
	d := commitFile(t, src, "code", "bug\n", "undo both")
	commitFile(t, dst, "code", "custom\n", "customization")
	// Either intermediate commit conflicts with the customization, but the net change is empty.
	git := localGit(&gitprocess.Runner{})
	res, err := git.synchronize(t.Context(), src, b+"^.."+d, dst, false, nil)
	if err != nil || len(res.changes) != 0 || len(res.conflicts) != 0 {
		t.Fatalf("net change: %#v, %v", res, err)
	}
	res, err = git.synchronize(t.Context(), src, b+"^.."+c, dst, false, nil)
	if err == nil || len(res.conflicts) != 1 {
		t.Fatalf("expected range conflict: %#v, %v", res, err)
	}
	if got := runGit(t, dst, "status", "--porcelain"); got != "" {
		t.Fatalf("target changed: %s", got)
	}
}

func TestListUsesInputOrderAndAcceptsOtherBranches(t *testing.T) {
	src, dst, b := fixture(t)
	c := commitFile(t, src, "code", "second\n", "second fix")
	runGit(t, src, "checkout", "-qb", "side", b+"^")
	side := commitFile(t, src, "side", "branch\n", "other branch")
	git := localGit(&gitprocess.Runner{})
	res, err := git.synchronize(t.Context(), src, c+","+b, dst, false, nil)
	if err == nil || len(res.conflicts) != 1 {
		t.Fatalf("out-of-order commits must conflict: %#v, %v", res, err)
	}
	if got := runGit(t, dst, "status", "--porcelain"); got != "" {
		t.Fatal(got)
	}
	res, err = git.synchronize(t.Context(), src, side+","+b+","+c, dst, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.changes) != 2 {
		t.Fatalf("unexpected changes: %v", res.changes)
	}
	for name, want := range map[string]string{"code": "second\n", "side": "branch\n"} {
		if data, err := os.ReadFile(filepath.Join(dst, name)); err != nil || string(data) != want {
			t.Fatalf("%s: %q %v", name, data, err)
		}
	}
}

func TestRejectBadSelectionsBeforeMerging(t *testing.T) {
	src, dst, b := fixture(t)
	a := runGit(t, src, "rev-parse", "HEAD^")
	c := commitFile(t, src, "extra", "added\n", "new file")
	side := runGit(t, src, "commit-tree", "HEAD^{tree}", "-p", a, "-m", "side")
	merge := runGit(t, src, "commit-tree", "HEAD^{tree}", "-p", c, "-p", side, "-m", "merge")
	end := runGit(t, src, "commit-tree", "HEAD^{tree}", "-p", merge, "-m", "after")
	blob := runGit(t, src, "rev-parse", "HEAD:code")
	runGit(t, src, "update-index", "--add", "--cacheinfo", "160000,"+b+",external")
	runGit(t, src, "commit", "-qm", "gitlink")
	gitlink := runGit(t, src, "rev-parse", "HEAD")
	native := &gitprocess.Runner{}
	git := localGit(runnerFunc(func(ctx context.Context, args []string, in []byte, env []string) (gitprocess.Output, error) {
		if slices.Contains(args, "merge-tree") || slices.Contains(args, "apply") {
			t.Fatalf("unexpected command: %s", args)
		}
		return native.RunInputEnv(ctx, args, in, env)
	}))
	for _, tc := range []struct{ spec, message string }{
		{b + "," + strings.ToUpper(b[:10]), "duplicate"}, {b + ",", "empty"}, {"," + c, "empty"}, {b + ",," + c, "empty"},
		{b + ".." + c + "," + side, "mix"}, {b + "," + c + ".." + side, "mix"},
		{b + "..." + c, "range"}, {b + ".." + c + ".." + side, "range"}, {".." + c, "range"}, {b + "..", "range"},
		{b + "..HEAD", "commit hash"}, {b + "^^.." + c, "commit hash"}, {b + ".." + blob, "commit object"},
		{c + ".." + b, "ancestor"}, {c + "^.." + b, "ancestor"}, {b + "^.." + side, "ancestor"},
		{a + "^.." + b, "root commit"}, {b + "," + a, "root commit"}, {b + "," + merge, "merge commits"},
		{b + ".." + end, merge}, {b + ".." + merge, merge}, {merge + "^.." + end, merge},
		{b + "," + gitlink, "submodule"}, {b + ".." + gitlink, "submodule"},
	} {
		_, err := git.synchronize(t.Context(), src, tc.spec, dst, false, nil)
		if err == nil || !strings.Contains(err.Error(), tc.message) {
			t.Errorf("sync %q = %v, want %q", tc.spec, err, tc.message)
		}
	}
	// An excluded boundary need not be a single-parent commit.
	if _, err := localGit(native).synchronize(t.Context(), src, merge+".."+end, dst, true, nil); err != nil {
		t.Fatal(err)
	}
}

func TestListSkipsAnEditInTheSameFileAndWritesOnce(t *testing.T) {
	src, dst, _ := fixture(t)
	base := "standard\nline 2\nold heading\nline 4\nbug\n"
	commitFile(t, src, "code", base, "source baseline")
	commitFile(t, dst, "code", strings.Replace(base, "standard", "merchant", 1), "merchant baseline")
	first := commitFile(t, src, "code", strings.Replace(base, "bug", "partial", 1), "first fix")
	modified := strings.Replace(base, "old heading", "new heading", 1)
	commitFile(t, src, "code", strings.Replace(modified, "bug", "partial", 1), "skip this heading")
	last := commitFile(t, src, "code", strings.Replace(modified, "bug", "fixed", 1), "second fix")
	native := &gitprocess.Runner{}
	var merges, checks, writes int
	git := localGit(runnerFunc(func(ctx context.Context, args []string, in []byte, env []string) (gitprocess.Output, error) {
		switch {
		case slices.Contains(args, "merge-tree"):
			merges++
		case slices.Contains(args, "apply"):
			if slices.Contains(args, "--check") {
				checks++
			} else {
				writes++
			}
		}
		return native.RunInputEnv(ctx, args, in, env)
	}))
	if _, err := git.synchronize(t.Context(), src, first+","+last, dst, false, nil); err != nil {
		t.Fatal(err)
	}
	if merges != 2 || checks != 1 || writes != 1 {
		t.Fatalf("merges=%d checks=%d writes=%d", merges, checks, writes)
	}
	if data, err := os.ReadFile(filepath.Join(dst, "code")); err != nil || string(data) != "merchant\nline 2\nold heading\nline 4\nfixed\n" {
		t.Fatalf("merged content: %q %v", data, err)
	}
}
