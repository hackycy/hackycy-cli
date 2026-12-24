package sync

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hackycy/hackycy-cli/internal/gitprocess"
)

type gitRunner interface {
	RunInputEnv(context.Context, []string, []byte, []string) (gitprocess.Output, error)
}

type gitClient struct {
	runner gitRunner
	env    []string
}

// A command launched from a hook can inherit a different worktree, index or
// object store. Keep Git discovery local to each explicit -C directory.
func localGit(runner gitRunner) gitClient {
	env := os.Environ()
	local := env[:0]
	for _, entry := range env {
		name, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(name) {
		case "GIT_DIR", "GIT_COMMON_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY",
			"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_SHALLOW_FILE", "GIT_GRAFT_FILE", "GIT_PREFIX",
			"GIT_ALLOW_PROTOCOL", "GIT_NO_LAZY_FETCH", "GIT_LFS_SKIP_SMUDGE":
			continue
		}
		local = append(local, entry)
	}
	return gitClient{runner: runner, env: append(local, "GIT_ALLOW_PROTOCOL=", "GIT_NO_LAZY_FETCH=1", "GIT_LFS_SKIP_SMUDGE=1")}
}

func (git gitClient) checkVersion(ctx context.Context) error {
	out, err := git.runner.RunInputEnv(ctx, []string{"--version"}, nil, git.env)
	if err != nil {
		return fmt.Errorf("git sync requires Git 2.45 or later: %w", err)
	}
	var major, minor int
	n, _ := fmt.Sscanf(string(out.Stdout), "git version %d.%d", &major, &minor)
	if out.ExitCode != 0 || n != 2 || major < 2 || (major == 2 && minor < 45) {
		return errors.New("git sync requires Git 2.45 or later")
	}
	return nil
}

func (git gitClient) run(ctx context.Context, root string, input []byte, args ...string) (gitprocess.Output, error) {
	flags := []string{"--no-optional-locks", "--no-lazy-fetch", "--no-replace-objects", "-C", root}
	return git.runner.RunInputEnv(ctx, append(flags, args...), input, git.env)
}

func (git gitClient) read(ctx context.Context, root string, args ...string) ([]byte, error) {
	out, err := git.run(ctx, root, nil, args...)
	if err != nil {
		return nil, err
	}
	if out.ExitCode != 0 {
		return nil, gitError(args[0], out)
	}
	return out.Stdout, nil
}

func gitError(command string, out gitprocess.Output) error {
	return fmt.Errorf("git %s failed (exit %d): %s", command, out.ExitCode, strings.TrimSpace(string(out.Stderr)))
}

type repository struct {
	root, gitDir, objects, format string
}

func (git gitClient) repository(ctx context.Context, path string) (repository, error) {
	out, err := git.read(ctx, path, "rev-parse", "--path-format=absolute", "--show-toplevel",
		"--absolute-git-dir", "--git-path", "objects", "--show-object-format")
	if err != nil {
		return repository{}, fmt.Errorf("expected a local Git worktree: %w", err)
	}
	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(lines) != 4 {
		return repository{}, errors.New("cannot determine Git worktree paths")
	}
	return repository{root: lines[0], gitDir: lines[1], objects: lines[2], format: lines[3]}, nil
}

func (git gitClient) repositories(ctx context.Context, cwd, path string) (repository, repository, error) {
	source, err := git.repository(ctx, cwd)
	if err != nil {
		return repository{}, repository{}, fmt.Errorf("source: %w", err)
	}
	if path == "" || strings.Contains(path, "://") || strings.HasPrefix(filepath.ToSlash(path), "//") {
		return repository{}, repository{}, errors.New("target must be a local Git worktree root")
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(cwd, path)
	}
	target, err := git.repository(ctx, path)
	if err != nil {
		return repository{}, repository{}, fmt.Errorf("target: %w", err)
	}
	requested, err := os.Stat(path)
	if err != nil {
		return repository{}, repository{}, err
	}
	root, err := os.Stat(target.root)
	if err != nil {
		return repository{}, repository{}, err
	}
	if !os.SameFile(requested, root) {
		return repository{}, repository{}, errors.New("target must be the root of a Git worktree")
	}
	origin, err := os.Stat(source.root)
	if err != nil {
		return repository{}, repository{}, err
	}
	if os.SameFile(origin, root) {
		return repository{}, repository{}, errors.New("source and target must be different Git worktrees")
	}
	if source.format != target.format {
		return repository{}, repository{}, fmt.Errorf("incompatible Git object formats: source %s, target %s", source.format, target.format)
	}
	return source, target, nil
}

// cleanHead is run both before merging and immediately before applying.
func (git gitClient) cleanHead(ctx context.Context, target repository) (string, error) {
	for _, marker := range []string{"MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "REBASE_HEAD",
		"rebase-merge", "rebase-apply", "sequencer", "BISECT_START", "index.lock"} {
		_, err := os.Lstat(filepath.Join(target.gitDir, marker))
		if err == nil {
			return "", fmt.Errorf("target has a Git operation in progress (%s)", marker)
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	head, err := git.read(ctx, target.root, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return "", fmt.Errorf("target requires a valid HEAD: %w", err)
	}
	status, err := git.read(ctx, target.root, "status", "--porcelain=v1", "-z", "--untracked-files=normal", "--ignore-submodules=none")
	if err != nil {
		return "", fmt.Errorf("inspect target: %w", err)
	}
	if len(status) != 0 {
		return "", errors.New("target worktree and index must be clean, including untracked files")
	}
	return strings.TrimSpace(string(head)), nil
}

type commit struct {
	id, summary string
	parents     []string
}

const commitFormat = "--format=%H%x00%P%x00%h %s"

var errNoRecentCommits = errors.New("no synchronizable commits in the current source HEAD history")

func parseCommit(record string) (commit, error) {
	fields := strings.SplitN(record, "\x00", 3)
	if len(fields) != 3 || fields[0] == "" {
		return commit{}, errors.New("invalid source commit record")
	}
	return commit{id: fields[0], parents: strings.Fields(fields[1]), summary: fields[2]}, nil
}

func (git gitClient) recentCommits(ctx context.Context, source repository) ([]commit, error) {
	head, err := git.run(ctx, source.root, nil, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	if err != nil {
		return nil, err
	}
	if head.ExitCode == 1 {
		return nil, errNoRecentCommits
	}
	if head.ExitCode != 0 {
		return nil, gitError("rev-parse", head)
	}
	raw, err := git.read(ctx, source.root, "log", "-20", "--date-order", "--min-parents=1", "--max-parents=1",
		"--no-show-signature", "--no-notes", commitFormat, strings.TrimSpace(string(head.Stdout)), "--")
	if err != nil {
		return nil, fmt.Errorf("read recent source commits: %w", err)
	}
	var commits []commit
	for line := range strings.Lines(string(raw)) {
		c, err := parseCommit(strings.TrimSuffix(line, "\n"))
		if err != nil {
			return nil, err
		}
		commits = append(commits, c)
	}
	if len(commits) == 0 {
		return nil, errNoRecentCommits
	}
	return commits, nil
}

// A range's excluded boundary may itself be a merge or a root. Validate
// parent counts only once we know which commits are actually selected.
func (git gitClient) inspectCommit(ctx context.Context, source repository, hash string) (commit, error) {
	hash = strings.ToLower(hash)
	if len(hash) < 4 || len(hash) > 64 || strings.Trim(hash, "0123456789abcdef") != "" {
		return commit{}, errors.New("expected a full or unique abbreviated commit hash (at least 4 hexadecimal digits)")
	}
	matches, err := git.read(ctx, source.root, "rev-parse", "--disambiguate="+hash)
	if err != nil {
		return commit{}, err
	}
	ids := strings.Fields(string(matches))
	if len(ids) == 0 {
		return commit{}, fmt.Errorf("commit %s not found in the local source repository", hash)
	}
	if len(ids) != 1 {
		return commit{}, fmt.Errorf("ambiguous commit hash %s, use a longer hash", hash)
	}
	id := ids[0]
	out, err := git.read(ctx, source.root, "log", "-1", "--no-show-signature", "--no-notes", commitFormat, id, "--")
	if err != nil {
		return commit{}, fmt.Errorf("read source commit: %w", err)
	}
	c, err := parseCommit(strings.TrimSuffix(string(out), "\n"))
	if err != nil || c.id != id {
		return commit{}, fmt.Errorf("%s does not identify a commit object", hash)
	}
	return c, nil
}
