package terminal

import (
	"context"
	"slices"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

type richSelectionCompletedMsg struct {
	id          uint64
	description string
	ack         chan struct{}
}

func (controller *richController) selectRepeatedly(handler *InteractionHandler, request InteractionRequest, list *selectionList, descriptions <-chan string) error {
	controller.next++
	id := controller.next
	model, _, err := newRichForm(handler, request, id)
	if err != nil {
		return err
	}
	form := model.(*richHuhForm)
	form.selectionList = list
	keyMap := huh.NewDefaultKeyMap()
	keyMap.Select.SetFilter.SetKeys("enter")
	keyMap.Select.ClearFilter.SetKeys("ctrl+l")
	keyMap.Select.Next.SetEnabled(false)
	keyMap.Select.Prev.SetEnabled(false)
	form.form.WithKeyMap(keyMap)
	response := make(chan richAskResult, 1)
	ack := make(chan struct{})
	if err := controller.send(richShowFormMsg{
		id: id, form: form, step: newConsoleFormStep(id, request), response: response, ack: ack,
	}, ack); err != nil {
		return err
	}
	for {
		select {
		case result := <-response:
			return result.err
		case <-list.ctx.Done():
			ack := make(chan struct{})
			_ = controller.send(richCancelFormMsg{id: id, err: list.ctx.Err(), ack: ack}, ack)
			return list.ctx.Err()
		case <-controller.done:
			return controller.programError()
		case description, ok := <-descriptions:
			if !ok {
				descriptions = nil
				continue
			}
			ack := make(chan struct{})
			if err := controller.send(richSelectionCompletedMsg{id: id, description: description, ack: ack}, ack); err != nil {
				return err
			}
		}
	}
}

func (model *richRootModel) updateSelectionList(form *richHuhForm, pressed tea.KeyPressMsg) (bool, tea.Cmd) {
	switch pressed.String() {
	case "esc", "ctrl+c":
		err := ErrInteractionCancelled
		if pressed.String() == "ctrl+c" {
			err = context.Canceled
		}
		model.finishFormRow(model.formID, PhaseCancelled, "cancelled")
		model.response <- richAskResult{err: err}
		return true, model.clearForm()
	}
	list := form.selectionList
	if list.selected >= 0 {
		return true, nil
	}
	if pressed.String() != "enter" || form.handlesEscape() {
		return false, nil
	}
	if !model.scroll.focusVisible() {
		model.scroll.reveal = true
		return true, nil
	}
	field := form.form.GetFocusedField().(*huh.Select[string])
	if value, ok := field.Hovered(); ok {
		index := slices.IndexFunc(list.options, func(option InteractionOption) bool { return option.Value == value })
		if index >= 0 && list.choose(index) {
			// Return to the full list with the opened item still highlighted.
			_, _ = field.Update(tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
			form.refreshSelection(value)
		}
	}
	return true, nil
}

func (form *richHuhForm) completeSelection(description string) {
	list := form.selectionList
	if list.selected >= 0 {
		value := list.options[list.selected].Value
		list.complete(description)
		form.refreshSelection(value)
	}
}

func (form *richHuhForm) refreshSelection(value string) {
	field := form.form.GetFocusedField().(*huh.Select[string])
	field.Options(huhOptions(form.selectionList.displayOptions())...).Value(&value)
}
