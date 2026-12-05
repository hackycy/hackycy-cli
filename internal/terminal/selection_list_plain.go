package terminal

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func (handler *InteractionHandler) selectRepeatedlyByLine(request InteractionRequest, list *selectionList, descriptions <-chan string) error {
	request.PlainPrompt = "Enter a number to open or q to quit: "
	request.CancelValues = []string{"q"}
	request.Options = list.options
	request.ParsePlain = func(line string) (InteractionAnswer, error) {
		number, err := strconv.ParseUint(strings.TrimSpace(line), 10, strconv.IntSize)
		if err != nil || number == 0 || number > uint64(len(list.options)) {
			return InteractionAnswer{}, fmt.Errorf("enter a number between 1 and %d", len(list.options))
		}
		return InteractionAnswer{Value: list.options[number-1].Value}, nil
	}
	for {
		answer, err := handler.Ask(list.ctx, request)
		if err != nil {
			return err
		}
		index := slices.IndexFunc(list.options, func(option InteractionOption) bool { return option.Value == answer.Value })
		if !list.choose(index) {
			return list.ctx.Err()
		}
		select {
		case <-list.ctx.Done():
			return list.ctx.Err()
		case description, ok := <-descriptions:
			if !ok {
				return nil
			}
			list.complete(description)
		}
	}
}
