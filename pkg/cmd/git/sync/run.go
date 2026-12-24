package sync

import (
	"context"
	"errors"
	"fmt"
	"os"
)

type result struct {
	source, target string
	plan           syncPlan
	dryRun         bool
	changes        []change
	conflicts      []conflict
	conflictStep   int
}

func (git gitClient) synchronize(ctx context.Context, cwd, spec, path string, dryRun bool, selectCommits func([]commit) ([]string, error)) (res result, err error) {
	if err := git.checkVersion(ctx); err != nil {
		return result{}, err
	}
	source, target, err := git.repositories(ctx, cwd, path)
	if err != nil {
		return result{}, err
	}
	if selectCommits != nil {
		spec, err = git.selectRecentCommits(ctx, source, selectCommits)
		if err != nil {
			return result{}, err
		}
	}
	head, err := git.cleanHead(ctx, target)
	if err != nil {
		return result{}, err
	}
	plan, err := git.plan(ctx, source, spec)
	if err != nil {
		return result{}, err
	}
	res = result{source: source.root, target: target.root, plan: plan, dryRun: dryRun}
	if len(plan.steps) == 0 {
		return res, nil
	}
	for _, step := range plan.steps {
		if _, _, err := git.diff(ctx, source.root, step.base, step.tip, false); err != nil {
			return result{}, fmt.Errorf("inspect source changes: %w", err)
		}
	}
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
	// Only the final diff may reach the worktree. Git 2.45+ accepts the
	// previous tree directly as our side of the next three-way merge.
	tree := head
	for i, step := range plan.steps {
		next, conflicts, err := isolated.merge(ctx, target.root, tree, step)
		if err != nil {
			return result{}, err
		}
		if len(conflicts) != 0 {
			res.conflicts = conflicts
			res.conflictStep = i + 1
			err := fmt.Errorf("%s detected. Target repository unchanged.", quantity(len(conflicts), "conflict"))
			if len(plan.steps) > 1 {
				err = fmt.Errorf("commit [%d/%d] %s: %w", i+1, len(plan.steps), step.tip, err)
			}
			return res, err
		}
		tree = next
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
