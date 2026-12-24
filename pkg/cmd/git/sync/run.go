package sync

import (
	"context"
	"errors"
	"fmt"
	"os"
)

type result struct {
	source, target, summary string
	dryRun                  bool
	changes                 []change
	conflicts               []conflict
}

func (git gitClient) synchronize(ctx context.Context, cwd, hash, path string, dryRun bool) (res result, err error) {
	if err := git.checkVersion(ctx); err != nil {
		return result{}, err
	}
	source, target, err := git.repositories(ctx, cwd, path)
	if err != nil {
		return result{}, err
	}
	head, err := git.cleanHead(ctx, target)
	if err != nil {
		return result{}, err
	}
	fix, err := git.inspectCommit(ctx, source, hash)
	if err != nil {
		return result{}, err
	}
	if _, _, err := git.diff(ctx, source.root, fix.parent, fix.id, false); err != nil {
		return result{}, fmt.Errorf("inspect source changes: %w", err)
	}
	res = result{source: source.root, target: target.root, summary: fix.summary, dryRun: dryRun}
	dir, err := os.MkdirTemp("", "ycy-git-sync-")
	if err != nil {
		return result{}, err
	}
	defer func() {
		if cleanup := os.RemoveAll(dir); cleanup != nil {
			err = errors.Join(err, fmt.Errorf("remove temporary Git objects: %w", cleanup))
		}
	}()
	isolated := git.withObjects(dir, source, target)
	tree, conflicts, err := isolated.merge(ctx, target.root, head, fix)
	if err != nil {
		return result{}, err
	}
	if len(conflicts) != 0 {
		res.conflicts = conflicts
		return res, fmt.Errorf("%s detected. Target repository unchanged.", quantity(len(conflicts), "conflict"))
	}
	changes, patch, err := isolated.diff(ctx, target.root, head, tree, true)
	if err != nil {
		return result{}, err
	}
	res.changes = changes
	if len(patch) == 0 {
		return res, nil
	}
	if err := git.apply(ctx, target.root, patch, true); err != nil {
		return result{}, fmt.Errorf("patch check failed, target repository unchanged: %w", err)
	}
	if dryRun {
		return res, nil
	}
	current, err := git.cleanHead(ctx, target)
	if err != nil {
		return result{}, err
	}
	if current != head {
		return result{}, errors.New("target HEAD changed during sync, run the command again")
	}
	if err := git.apply(ctx, target.root, patch, false); err != nil {
		return result{}, fmt.Errorf("could not apply changes, inspect target with git status: %w", err)
	}
	return res, nil
}

func (git gitClient) apply(ctx context.Context, root string, patch []byte, check bool) error {
	args := []string{"-c", "apply.ignoreWhitespace=no", "apply", "--whitespace=nowarn"}
	if check {
		args = append(args, "--check")
	}
	out, err := git.run(ctx, root, patch, append(args, "-")...)
	if err != nil {
		return err
	}
	if out.ExitCode != 0 {
		return gitError("apply", out)
	}
	return nil
}
