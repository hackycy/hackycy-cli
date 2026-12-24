//go:build acceptance

package acceptance

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGitSyncStandaloneBinary(t *testing.T) {
	if err := exec.Command("git", "--no-lazy-fetch", "--version").Run(); err != nil {
		t.Skip("git sync requires Git 2.45+")
	}
	binary := buildDiffStandaloneBinary(t)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	base := t.TempDir()
	source := filepath.Join(base, "standard")
	target := filepath.Join(base, "商户 A")
	nested := filepath.Join(source, "src")
	for _, repo := range []string{source, target} {
		if err := os.MkdirAll(filepath.Join(repo, "src"), 0o700); err != nil {
			t.Fatal(err)
		}
		runGitCM(t, repo, "init", "-q")
		runGitCM(t, repo, "config", "user.name", "Fixture")
		runGitCM(t, repo, "config", "user.email", "fixture@example.test")
		runGitCM(t, repo, "config", "core.autocrlf", "false")
		writeGitCMFile(t, filepath.Join(repo, "src", "price"), "standard\nshared\nbug\n")
		writeGitCMFile(t, filepath.Join(repo, "旧 文件"), "rename me\n")
		writeGitCMFile(t, filepath.Join(repo, "obsolete"), "obsolete\n")
		writeGitCMFile(t, filepath.Join(repo, "image"), "\x00old")
	}
	commit := func(repo, message string) string {
		t.Helper()
		runGitCM(t, repo, "add", "-A")
		runGitCM(t, repo, "commit", "-qm", message)
		return strings.TrimSpace(gitCMCommand(t, repo, "rev-parse", "HEAD"))
	}
	initial := commit(source, "standard edition")
	writeGitCMFile(t, filepath.Join(nested, "price"), "standard\nshared\nfixed\n")
	writeGitCMFile(t, filepath.Join(source, "added"), "new\n")
	writeGitCMFile(t, filepath.Join(source, "image"), "\x00new")
	runGitCM(t, source, "mv", "旧 文件", "新 文件")
	runGitCM(t, source, "rm", "obsolete")
	hash := commit(source, "fix: correct price")
	writeGitCMFile(t, filepath.Join(source, "unrelated"), "page layout\n")
	unrelated := commit(source, "change page layout")
	writeGitCMFile(t, filepath.Join(nested, "price"), "standard\nshared\nrevised\n")
	revision := commit(source, "revise calculation")
	writeGitCMFile(t, filepath.Join(nested, "price"), "do not copy the dirty source\n")

	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	run := func(code int, args ...string) string {
		t.Helper()
		cmd := exec.Command(binary, append([]string{"git", "sync"}, args...)...)
		cmd.Dir = nested
		cmd.Env = environmentWith(map[string]string{
			"GIT_CONFIG_NOSYSTEM": "1", "NO_COLOR": "1", "GIT_DIR": filepath.Join(source, ".git"),
			"GIT_WORK_TREE": source, "GIT_INDEX_FILE": filepath.Join(source, ".git", "index"),
		})
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		output := stdout.String() + stderr.String()
		if exitCode(err) != code || (code == 0 && stderr.Len() != 0) || (code != 0 && stderr.Len() == 0) || strings.Contains(output, "\x1b") {
			t.Fatalf("sync %q = %v, stdout=%q stderr=%q", args, err, stdout.String(), stderr.String())
		}
		return output
	}
	check := func(output string, want ...string) {
		t.Helper()
		for _, text := range want {
			if !strings.Contains(output, text) {
				t.Fatalf("missing %q in:\n%s", text, output)
			}
		}
	}

	// The first target has one conflicting file and four applicable changes.
	price := filepath.Join(target, "src", "price")
	writeGitCMFile(t, price, "merchant\nshared\ncustom\n")
	head := commit(target, "independent merchant edition")
	index := filepath.Join(target, ".git", "index")
	before := read(index)
	assertUnchanged := func() {
		t.Helper()
		if read(index) != before || strings.TrimSpace(gitCMCommand(t, target, "rev-parse", "HEAD")) != head ||
			gitCMCommand(t, target, "--no-optional-locks", "status", "--porcelain=v1") != "" {
			t.Fatal("target HEAD, index or worktree changed")
		}
	}
	for _, flags := range [][]string{nil, {"--dry-run"}} {
		check(run(1, append([]string{hash, target}, flags...)...), "src/price", "Content conflict", "1 conflict detected", "Target repository unchanged")
		assertUnchanged()
		// The first virtual merge creates a file, but the second one must
		// leave neither that file nor the other non-conflicting changes behind.
		check(run(1, append([]string{unrelated + "," + hash, target}, flags...)...),
			"Commit list", "✓ [1/2]", "✗ [2/2]", hash, "src/price", "Target repository unchanged")
		assertUnchanged()
		check(run(1, append([]string{initial + ".." + revision, target}, flags...)...),
			"Commit range", "src/price", "Target repository unchanged")
		assertUnchanged()
	}

	writeGitCMFile(t, price, "merchant\nshared\nbug\n")
	head = commit(target, "keep the custom discount")
	before = read(index)
	relative, err := filepath.Rel(nested, target)
	if err != nil {
		t.Fatal(err)
	}
	check(run(0, hash[:10], relative, "-d"), "dry run", "fix: correct price", "5 files would be synchronized", "Target repository unchanged")
	assertUnchanged()
	selected := hash[:10] + "," + revision
	preview := run(0, selected, relative, "--dry-run")
	check(preview, "Commit list", "[1/2]", "fix: correct price", "[2/2]", "revise calculation", "5 files would be synchronized")
	if strings.Contains(preview, "change page layout") || strings.Contains(preview, "A  unrelated") {
		t.Fatalf("preview included skipped commit: %s", preview)
	}
	assertUnchanged()
	inclusive := hash[:10] + "^.." + revision[:10]
	check(run(0, inclusive, relative, "-d"), "Commit range", inclusive, "[1/3]", "[2/3]", "[3/3]",
		"change page layout", "A  unrelated", "6 files would be synchronized")
	assertUnchanged()
	check(run(0, hash, target), "M  src/price", "M  image", "A  added", "D  obsolete", "R  旧 文件 -> 新 文件",
		"5 files synchronized successfully", "Changes are unstaged")
	if read(index) != before || strings.TrimSpace(gitCMCommand(t, target, "rev-parse", "HEAD")) != head ||
		read(price) != "merchant\nshared\nfixed\n" || read(filepath.Join(target, "added")) != "new\n" ||
		read(filepath.Join(target, "新 文件")) != "rename me\n" || read(filepath.Join(target, "image")) != "\x00new" ||
		fileExists(filepath.Join(target, "obsolete")) || fileExists(filepath.Join(target, "旧 文件")) ||
		read(filepath.Join(nested, "price")) != "do not copy the dirty source\n" {
		t.Fatal("unexpected target contents, staging, commit or source modification")
	}
	check(run(1, hash, target), "must be clean")
	head = commit(target, "accept the fix")
	before = read(index)
	check(run(0, hash, target), "No changes needed")
	assertUnchanged()
	check(run(1, hash, target, "--log-level", "invalid"), "log level")

	check(run(0, selected, target), "2 commits processed", "M  src/price", "1 file synchronized successfully")
	if read(price) != "merchant\nshared\nrevised\n" || fileExists(filepath.Join(target, "unrelated")) || read(index) != before {
		t.Fatal("list lost merchant changes, applied the skipped commit or staged changes")
	}
	head = commit(target, "accept selected fixes")
	before = read(index)
	check(run(0, hash+".."+revision, target), "2 commits processed", "A  unrelated", "1 file synchronized successfully")
	if read(filepath.Join(target, "unrelated")) != "page layout\n" || read(price) != "merchant\nshared\nrevised\n" ||
		read(index) != before || strings.TrimSpace(gitCMCommand(t, target, "rev-parse", "HEAD")) != head {
		t.Fatal("range did not apply just the remaining net change to the worktree")
	}
}
