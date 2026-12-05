package packagesettings

import (
	"context"
	"errors"
	"fmt"

	"github.com/hackycy/hackycy-cli/internal/logging"
	"github.com/hackycy/hackycy-cli/internal/terminal"
)

type packageOpening struct {
	opened bool
	err    error
}

func (opening packageOpening) status() string {
	switch {
	case opening.opened && opening.err != nil:
		return "Opened · Last attempt failed"
	case opening.opened:
		return "Opened"
	case opening.err != nil:
		return "Failed"
	default:
		return "Pending"
	}
}

func openInteractively(options *Options, names []string) (runErr error) {
	ctx, cancel := context.WithCancel(options.Context)
	defer cancel()
	interactiveOptions := *options
	interactiveOptions.Context = ctx

	const step = "open-settings"
	run, err := options.Terminal.OpenConsole(ctx, terminal.ConsoleDescriptor{
		Command:     "ycy npm open package-settings",
		FormCatalog: []terminal.ConsoleFormStep{{ID: step, Name: "Open package settings"}},
	})
	if err != nil {
		return err
	}
	choice := terminal.SelectionList{Message: "Select an npm package", ConsoleStepID: step, BusyLabel: "Opening"}
	for _, name := range names {
		choice.Options = append(choice.Options, terminal.InteractionOption{Label: name, Value: name})
	}

	results := make(map[string]packageOpening, len(names))
	stopped := false
	defer func() {
		summary, result, failures := packageResults(names, results)
		if len(failures.Blocks) > 0 {
			runErr = errors.Join(runErr, fmt.Errorf("failed to open %d npm package settings page(s)", len(failures.Blocks)))
		}
		outcome := terminal.Succeeded
		switch {
		case options.Context.Err() != nil || errors.Is(runErr, context.Canceled):
			outcome = terminal.Cancelled
		case runErr != nil:
			outcome = terminal.Failed
		case stopped:
			outcome = terminal.Cancelled
		}
		runErr = errors.Join(runErr, run.Finish(terminal.FinishRequest{Outcome: outcome, Summary: summary}, &result), run.Close())
		if len(failures.Blocks) > 0 {
			runErr = errors.Join(runErr, terminal.WritePlain(options.Terminal.DiagnosticWriter(), failures))
		}
	}()

	selections := make(chan string, 1)
	descriptions := make(chan string, 1)
	pickerDone := make(chan error, 1)
	go func() {
		pickerDone <- terminal.SelectRepeatedly(run, choice, selections, descriptions)
	}()

	type attemptResult struct {
		name string
		err  error
	}
	completed := make(chan attemptResult, 1)
	save := func(attempt attemptResult) string {
		opening := results[attempt.name]
		if attempt.err == nil {
			opening.opened = true
		}
		opening.err = attempt.err
		results[attempt.name] = opening
		return opening.status()
	}

	var pickerErr error
	opening := false
selecting:
	for {
		select {
		case pickerErr = <-pickerDone:
			break selecting
		case name := <-selections:
			select {
			case pickerErr = <-pickerDone:
				break selecting
			default:
			}
			// The selector keeps further selections disabled until it receives
			// the corresponding description.
			opening = true
			go func() {
				completed <- attemptResult{name: name, err: openPackage(&interactiveOptions, name)}
			}()
		case attempt := <-completed:
			opening = false
			if attempt.err == nil || !errors.Is(attempt.err, ctx.Err()) {
				descriptions <- save(attempt)
			}
		}
	}
	cancel()
	if opening {
		// Wait for the launcher to release its resources. An attempt that
		// succeeded before cancellation still belongs in the final result.
		attempt := <-completed
		if !errors.Is(attempt.err, ctx.Err()) {
			save(attempt)
		}
	}
	if pickerErr == terminal.ErrInteractionCancelled {
		stopped = true
		return nil
	}
	return pickerErr
}

func packageResults(names []string, results map[string]packageOpening) (terminal.PresentationDocument, terminal.PresentationDocument, terminal.PresentationDocument) {
	var opened, pending, failed int
	result := terminal.PresentationDocument{Blocks: make([]terminal.PresentationBlock, 1, len(names)+1)}
	var failures terminal.PresentationDocument
	for _, name := range names {
		opening := results[name]
		role := terminal.VisualRoleMuted
		if opening.opened {
			opened++
			role = terminal.VisualRoleSuccess
		}
		if opening.err != nil {
			failed++
			role = terminal.VisualRoleError
			failures.Blocks = append(failures.Blocks, terminal.PresentationBlock{Text: logging.RedactDiagnostic(opening.err.Error())})
		}
		if !opening.opened && opening.err == nil {
			pending++
		}
		result.Blocks = append(result.Blocks, terminal.PresentationBlock{Role: role, Text: fmt.Sprintf("  %-12s  %s", opening.status(), name)})
	}
	result.Blocks[0] = terminal.PresentationBlock{
		Role: terminal.VisualRoleTitle,
		Text: fmt.Sprintf("Opened %d · Pending %d · Failed %d", opened, pending, failed),
	}
	return terminal.PresentationDocument{Blocks: result.Blocks[:1]}, result, failures
}
