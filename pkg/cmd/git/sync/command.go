// Package sync applies selected commits to a separate local Git worktree.
package sync

import (
	"context"
	"errors"

	"github.com/hackycy/hackycy-cli/internal/gitprocess"
	"github.com/hackycy/hackycy-cli/internal/terminal"
	"github.com/hackycy/hackycy-cli/pkg/cmdutil"
	"github.com/spf13/cobra"
)

// Options carries the parsed request and process capabilities used by git sync.
type Options struct {
	Context          context.Context
	Commit, Target   string
	DryRun           bool
	WorkingDirectory func() (string, error)
	Git              *gitprocess.Runner
	Terminal         *terminal.Runtime
}

// NewCmdSync constructs the git sync leaf with an optional test runner.
func NewCmdSync(factory *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	if runF == nil {
		runF = runSync
	}
	var dryRun bool
	command := &cobra.Command{
		Use:   "sync <commit|range|list> <target>",
		Short: "Apply a commit, linear range or ordered list to a clean local worktree without staging (Git 2.45+)",
		Example: "  ycy git sync a1b2c3d ../merchant-a --dry-run\n" +
			"  ycy git sync a1b2c3d ../merchant-a\n" +
			"  ycy git sync a1b2c3d..e5f6a7b ../merchant-a    # Exclude the first commit\n" +
			"  ycy git sync \"a1b2c3d^..e5f6a7b\" ../merchant-a # Include the first commit\n" +
			"  ycy git sync a1b2c3d,c3d4e5f,e5f6a7b ../merchant-a -d",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if factory == nil || factory.WorkingDirectory == nil || factory.GitRunner == nil || factory.Terminal == nil {
				return errors.New("git sync Factory is incomplete")
			}
			return runF(&Options{
				Context: cmd.Context(), Commit: args[0], Target: args[1], DryRun: dryRun,
				WorkingDirectory: factory.WorkingDirectory, Git: factory.GitRunner(), Terminal: factory.Terminal,
			})
		},
	}
	command.Flags().BoolVarP(&dryRun, "dry-run", "d", false, "Check for conflicts and preview changes without modifying the target")
	return command
}
