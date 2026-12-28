package cm

import (
	"context"
	"errors"
	"strings"
)

type gitRunnerWithoutTerminal interface {
	RunWithoutTerminal(context.Context, []string) (GitOutput, error)
}

// PushCommit pushes the current branch through Git's normal upstream workflow.
func PushCommit(ctx context.Context, runner GitRunner, root, remote string) error {
	branchOutput, err := runner.Run(ctx, []string{"-C", root, "branch", "--show-current"})
	if err != nil {
		return err
	}
	if branchOutput.ExitCode != 0 {
		return gitOutputError(branchOutput, "git branch --show-current failed")
	}
	branch := strings.TrimSpace(string(branchOutput.Stdout))
	if branch == "" {
		return errors.New("Cannot push from detached HEAD. Check out a branch first.")
	}
	if remote == "" {
		remote = "origin"
	}
	run := runner.Run
	if detached, ok := runner.(gitRunnerWithoutTerminal); ok {
		run = detached.RunWithoutTerminal
	}
	output, err := run(ctx, []string{"-C", root, "push", "-u", remote, branch})
	if err != nil {
		return err
	}
	if output.ExitCode != 0 {
		return gitOutputError(output, "git push failed")
	}
	return nil
}
