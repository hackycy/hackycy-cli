package sync

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/hackycy/hackycy-cli/internal/logging"
	"github.com/hackycy/hackycy-cli/internal/terminal"
)

func runSync(options *Options) error {
	var selectCommits func([]commit) ([]string, error)
	if options.Commit == "" {
		if options.Terminal.Capabilities().Interaction == terminal.Automation {
			return errors.New("commit selection requires an interactive terminal, use ycy git sync <commit|range|list> <target>")
		}
		selectCommits = func(candidates []commit) ([]string, error) {
			return askSyncCommits(options.Context, options.Terminal, candidates)
		}
	}
	cwd, err := options.WorkingDirectory()
	if err != nil {
		return err
	}
	res, err := localGit(options.Git).synchronize(options.Context, cwd, options.Commit, options.Target, options.DryRun, selectCommits)
	run := options.Terminal.Open(options.Context)
	defer run.Close()
	outcome := terminal.Succeeded
	if err != nil {
		outcome = terminal.Failed
		if errors.Is(err, terminal.ErrInteractionCancelled) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			outcome = terminal.Cancelled
		}
	}
	var doc *terminal.PresentationDocument
	if res.target != "" {
		doc = syncDocument(res)
	}
	return errors.Join(err, run.Finish(terminal.FinishRequest{Outcome: outcome, Location: "Git Sync"}, doc))
}

func askSyncCommits(ctx context.Context, runtime *terminal.Runtime, candidates []commit) (ids []string, err error) {
	const stepID = "git-sync-select-commits"
	run, err := runtime.OpenConsole(ctx, terminal.ConsoleDescriptor{
		Command: "Git Sync",
		Status:  "SELECT",
		FormCatalog: []terminal.ConsoleFormStep{{
			ID: stepID, Name: "Select commits",
		}},
	})
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, run.Close()) }()
	options := make([]terminal.InteractionOption, 0, len(candidates))
	for _, c := range candidates {
		options = append(options, terminal.InteractionOption{Label: logging.RedactDiagnostic(c.summary), Value: c.id})
	}
	answer, err := run.Ask(terminal.InteractionRequest{
		Kind:            terminal.InteractionMultiSelect,
		Message:         "Select commits to synchronize",
		Description:     "Selected commits are applied in history order, oldest first.",
		Options:         options,
		PlainPrompt:     "Select commit numbers separated by commas (q to cancel): ",
		CancelValues:    []string{"q", "quit", "cancel"},
		ConsoleStepID:   stepID,
		TranscriptLabel: "Selected commits",
		TranscriptProject: func(answer terminal.InteractionAnswer) string {
			return quantity(len(answer.Values), "commit")
		},
		Validate: func(answer terminal.InteractionAnswer) error {
			if len(answer.Values) == 0 {
				return errors.New("select at least one commit")
			}
			return nil
		},
	})
	return answer.Values, err
}

func displayPath(path string) string {
	if strings.IndexFunc(path, unicode.IsControl) >= 0 || strings.TrimSpace(path) != path {
		return strconv.Quote(path)
	}
	return path
}

func syncDocument(res result) *terminal.PresentationDocument {
	doc := &terminal.PresentationDocument{}
	line := func(role terminal.VisualRole, text string) {
		doc.Blocks = append(doc.Blocks, terminal.PresentationBlock{Role: role, Text: text})
	}
	title := "Git Sync"
	if res.dryRun {
		title += " (dry run)"
	}
	line(terminal.VisualRoleTitle, title)
	line(terminal.VisualRolePlain, "  Source   "+displayPath(res.source))
	line(terminal.VisualRolePlain, "  Target   "+displayPath(res.target))
	commits := res.plan.commits
	count := len(commits)
	isRange := res.plan.rangeSpec != ""
	multiple := isRange || count > 1
	if isRange {
		line(terminal.VisualRolePlain, "  Mode     Commit range")
		line(terminal.VisualRolePlain, "  Range    "+res.plan.rangeSpec)
	} else if multiple {
		line(terminal.VisualRolePlain, "  Mode     Commit list")
	} else {
		line(terminal.VisualRolePlain, "  Commit   "+logging.RedactDiagnostic(commits[0].summary))
	}
	if multiple {
		line(terminal.VisualRolePlain, fmt.Sprintf("  Commits  %d", count))
	}
	line(terminal.VisualRoleSuccess, "  ✓ Validate repositories")
	if multiple {
		line(terminal.VisualRoleSuccess, "  ✓ Inspect commits")
		for i, c := range commits {
			item := fmt.Sprintf("[%d/%d] %s", i+1, count, logging.RedactDiagnostic(c.summary))
			switch {
			case isRange:
				line(terminal.VisualRolePlain, "  "+item)
			case res.conflictStep == i+1:
				line(terminal.VisualRoleError, "  ✗ "+item)
			case res.conflictStep > 0 && i+1 > res.conflictStep:
				line(terminal.VisualRoleMuted, "  - "+item+" (not attempted)")
			default:
				line(terminal.VisualRoleSuccess, "  ✓ "+item)
			}
		}
	} else {
		line(terminal.VisualRoleSuccess, "  ✓ Inspect commit")
	}
	if len(res.conflicts) != 0 {
		line(terminal.VisualRoleError, "  ✗ Check conflicts")
		line(terminal.VisualRoleTitle, "Conflicts")
		for _, item := range res.conflicts {
			reason := item.reason
			if reason == "" {
				reason = "Merge conflict"
			}
			line(terminal.VisualRoleError, "  "+displayPath(item.path)+"  "+reason)
		}
		return doc
	}
	if count > 0 {
		line(terminal.VisualRoleSuccess, "  ✓ Check conflicts")
	}
	if !res.dryRun && len(res.changes) > 0 {
		line(terminal.VisualRoleSuccess, "  ✓ Apply changes")
	}
	for _, item := range res.changes {
		path := displayPath(item.path)
		if item.destination != "" {
			path += " -> " + displayPath(item.destination)
		}
		line(terminal.VisualRolePlain, "  "+item.status+"  "+path)
	}
	if multiple {
		line(terminal.VisualRolePlain, quantity(count, "commit")+" processed.")
	}
	if len(res.changes) == 0 {
		line(terminal.VisualRoleSuccess, "No changes needed. Target repository unchanged.")
		return doc
	}
	files := quantity(len(res.changes), "file")
	if res.dryRun {
		line(terminal.VisualRoleSuccess, files+" would be synchronized. Target repository unchanged.")
	} else {
		line(terminal.VisualRoleSuccess, files+" synchronized successfully. Changes are unstaged.")
	}
	return doc
}

func quantity(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}
	return fmt.Sprintf("%d %s", n, noun)
}
