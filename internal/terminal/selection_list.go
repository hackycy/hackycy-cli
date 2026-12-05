package terminal

import (
	"context"
	"errors"
	"slices"
)

// SelectionList describes a list that stays open while each selection is used.
type SelectionList struct {
	Message       string
	ConsoleStepID string
	BusyLabel     string
	Options       []InteractionOption
}

// SelectRepeatedly sends one option value per selection. After each value, the
// caller sends its updated option description. Rich mode accepts Esc throughout.
// Plain mode reads a number or q after each update. Both exit with ErrInteractionCancelled.
func SelectRepeatedly(run ExperienceRun, request SelectionList, selections chan<- string, descriptions <-chan string) error {
	if picker, ok := run.(interface {
		selectRepeatedly(SelectionList, chan<- string, <-chan string) error
	}); ok {
		return picker.selectRepeatedly(request, selections, descriptions)
	}
	return errors.New("terminal selection list is unavailable")
}

func (run *runtimeRun) selectRepeatedly(request SelectionList, selections chan<- string, descriptions <-chan string) error {
	run.operation.Lock()
	defer run.operation.Unlock()
	if err := run.interactiveAvailable(); err != nil {
		return err
	}
	if err := run.ctx.Err(); err != nil {
		return err
	}
	if run.runtime.capabilities.Interaction == Automation {
		return ErrAutomationInteraction
	}
	interaction := InteractionRequest{
		Kind: InteractionSelect, Message: request.Message, ConsoleStepID: request.ConsoleStepID,
		Options: request.Options, TranscriptLabel: request.Message,
		TranscriptProject: func(answer InteractionAnswer) string { return answer.Value },
	}
	if err := validateInteractionRequest(interaction); err != nil {
		return err
	}
	if err := run.validateWorkSessionForm(interaction); err != nil {
		return err
	}
	list := &selectionList{
		options: slices.Clone(request.Options), busyLabel: request.BusyLabel, selected: -1,
		ctx: run.ctx, selections: selections,
		record: func(value string) { run.recordInteraction(interaction, InteractionAnswer{Value: value}, nil) },
	}
	if run.richEnabled() {
		controller, err := run.ensureRich()
		if err == nil {
			if err := run.validateConsoleForm(interaction); err != nil {
				return err
			}
			err = controller.selectRepeatedly(run.interactions, interaction, list, descriptions)
			if err != nil && controller.stopped() {
				err = run.recoverRichFailure(err)
			}
			return err
		}
		if !errors.Is(err, errRichUnavailable) {
			return err
		}
		run.disableRich()
	}
	return run.interactions.selectRepeatedlyByLine(interaction, list, descriptions)
}

type selectionList struct {
	ctx        context.Context
	options    []InteractionOption
	busyLabel  string
	selected   int
	selections chan<- string
	record     func(string)
}

func (list *selectionList) choose(index int) bool {
	if list.selected >= 0 || list.ctx.Err() != nil {
		return false
	}
	value := list.options[index].Value
	select {
	case <-list.ctx.Done():
		return false
	case list.selections <- value:
		list.selected = index
		list.record(value)
		return true
	}
}

func (list *selectionList) complete(description string) {
	if list.selected >= 0 {
		list.options[list.selected].Description = description
		list.selected = -1
	}
}

func (list *selectionList) displayOptions() []InteractionOption {
	if list.selected < 0 {
		return list.options
	}
	options := slices.Clone(list.options)
	option := &options[list.selected]
	if option.Description == "" {
		option.Description = list.busyLabel
	} else if list.busyLabel != "" {
		option.Description += " · " + list.busyLabel
	}
	return options
}
