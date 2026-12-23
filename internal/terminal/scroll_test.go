package terminal

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestConsoleScrollReachesEntireNoticeHistory(t *testing.T) {
	model := newRichRootModel(60, 15, false)
	for i := range 30 {
		model.Update(richNoticeMsg{document: PresentationDocument{Blocks: []PresentationBlock{{Text: fmt.Sprintf("history-%02d", i)}}}, ack: make(chan struct{})})
	}
	model.Update(tea.KeyPressMsg{Code: tea.KeyHome})
	if !strings.Contains(model.View().Content, "history-00") {
		t.Fatalf("earliest content cannot be reached: %s", model.View().Content)
	}
	for range 40 {
		model.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown, X: 5, Y: 5})
	}
	if !strings.Contains(model.View().Content, "history-29") {
		t.Fatalf("last content cannot be reached with wheel: %s", model.View().Content)
	}
}

func TestConsoleScrollPausesAndResumesFollow(t *testing.T) {
	model := newRichRootModel(60, 15, false)
	appendNotice := func(text string) {
		model.Update(richNoticeMsg{document: PresentationDocument{Blocks: []PresentationBlock{{Text: text}}}, ack: make(chan struct{})})
	}
	appendNotice(strings.Repeat("older\n", 30) + "tail")
	if !strings.Contains(model.View().Content, "tail") {
		t.Fatal("not following latest output")
	}
	model.Update(tea.KeyPressMsg{Code: tea.KeyHome})
	before := model.scroll.viewport.YOffset()
	appendNotice("new-entry")
	if model.scroll.viewport.YOffset() != before || model.scroll.following || model.scroll.unread == 0 {
		t.Fatalf("new output moved paused reader: %#v", model.scroll)
	}
	if !strings.Contains(model.View().Content, "End follow") {
		t.Fatal("missing paused-follow hint")
	}
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	if !model.scroll.following || model.scroll.unread != 0 || !strings.Contains(model.View().Content, "new-entry") {
		t.Fatal("End did not resume following")
	}
}

func TestConsoleScrollSeparatesInformationFromEachInteraction(t *testing.T) {
	for _, kind := range []InteractionKind{InteractionSelect, InteractionMultiSelect, InteractionConfirm} {
		for _, color := range []bool{false, true} {
			request := InteractionRequest{Kind: kind, Message: "Choose", Options: []InteractionOption{{Label: "One", Value: "one"}}}
			form, answer, err := newRichForm(NewInteractionHandler(InteractionOptions{}), request, 7)
			if err != nil {
				t.Fatal(err)
			}
			model := newRichRootModelWithConsole(60, 15, color, ConsoleDescriptor{
				Command: "YCY", Metadata: []ConsoleMetadata{{Label: "route", Value: "explicit"}},
				FormCatalog: []ConsoleFormStep{{ID: "choice", Name: "Confirmation"}},
			})
			model.Update(richNoticeMsg{document: PresentationDocument{Blocks: []PresentationBlock{{Text: "First detail\nSecond detail"}}}, ack: make(chan struct{})})
			model.Update(richNoticeMsg{document: PresentationDocument{Blocks: []PresentationBlock{{Text: "Last detail"}}}, ack: make(chan struct{})})
			model.Update(richShowFormMsg{id: 7, form: form, answer: answer, response: make(chan richAskResult, 1), step: consoleFormStep{id: 7, catalogID: "choice"}, ack: make(chan struct{})})
			blocks := model.scrollBlocks(60)
			wantIDs := []string{"metadata", "before-notice-0", "notice-0", "before-notice-1", "notice-1", "before-current", "current-heading", "form"}
			if len(blocks) != len(wantIDs) {
				t.Fatalf("kind=%d color=%t blocks = %#v", kind, color, blocks)
			}
			for i, id := range wantIDs {
				if blocks[i].id != id {
					t.Fatalf("kind=%d color=%t block %d = %q, want %q", kind, color, i, blocks[i].id, id)
				}
			}
			heading := "└─ INPUT"
			if blocks[2].text != "First detail\nSecond detail" || blocks[5].text != "" || ansi.Strip(blocks[6].text) != heading {
				t.Fatalf("kind=%d color=%t layout = %#v", kind, color, blocks)
			}
			if color && (!strings.Contains(blocks[6].text, "\x1b[") || strings.Contains(blocks[6].text, "38;2;199;146;234") || strings.Contains(blocks[6].text, "38;2;79;227;177") || !strings.Contains(blocks[6].text, "38;2;139;233;253")) || !color && strings.Contains(blocks[6].text, "\x1b[") {
				t.Fatalf("kind=%d color=%t heading styling = %q", kind, color, blocks[6].text)
			}
			model.View()
			if !model.scroll.focusVisible() {
				t.Fatalf("kind=%d color=%t heading hid the focused control", kind, color)
			}
		}
	}
}

func TestConsoleScrollLabelsCurrentStateWithoutInformation(t *testing.T) {
	model := newRichRootModelWithConsole(40, 15, false, ConsoleDescriptor{Command: "YCY"})
	model.mode = richFormMode
	model.form = consoleTestForm{}
	blocks := model.scrollBlocks(40)
	if len(blocks) != 2 || blocks[0].id != "current-heading" || ansi.Strip(blocks[0].text) != "└─ INPUT" || blocks[1].id != "form" {
		t.Fatalf("catalog-free form blocks = %#v", blocks)
	}
	model.form = nil
	model.mode = richTrackMode
	model.track = &trackedState{phases: []OperationPhase{{Name: "Scanning", State: PhaseActive}}}
	blocks = model.scrollBlocks(40)
	if len(blocks) != 2 || ansi.Strip(blocks[0].text) != "└─ WORK" {
		t.Fatalf("work blocks = %#v", blocks)
	}
	model.track = nil
	model.mode = richOutcomeMode
	model.outcome = FinishRequest{Outcome: Succeeded, Summary: PresentationDocument{Blocks: []PresentationBlock{{Text: "Done"}}}}
	blocks = model.scrollBlocks(40)
	if len(blocks) != 2 || ansi.Strip(blocks[0].text) != "└─ RESULT" {
		t.Fatalf("result blocks = %#v", blocks)
	}
}

func TestConsoleScrollSectionAnchorsSurviveResizeAndLongInformation(t *testing.T) {
	model := newRichRootModelWithConsole(60, 15, false, ConsoleDescriptor{
		Command: "YCY", Metadata: []ConsoleMetadata{{Label: "directory", Value: strings.Repeat("long-directory/", 8)}},
	})
	model.Update(richNoticeMsg{document: PresentationDocument{Blocks: []PresentationBlock{{Text: strings.Repeat("中文长路径/", 30)}}}, ack: make(chan struct{})})
	model.View()
	model.scroll.following = false
	for index, anchor := range model.scroll.anchors {
		if anchor.block == "notice-0" {
			model.scroll.viewport.SetYOffset(index)
			break
		}
	}
	before := model.scroll.anchors[model.scroll.viewport.YOffset()]
	model.Update(tea.WindowSizeMsg{Width: 30, Height: 10})
	model.View()
	after := model.scroll.anchors[model.scroll.viewport.YOffset()]
	if before.block != after.block || before.line != after.line || after.column > before.column {
		t.Fatalf("resize moved logical history position from %#v to %#v", before, after)
	}
	form, answer, err := newRichForm(NewInteractionHandler(InteractionOptions{}), InteractionRequest{
		Kind: InteractionConfirm, Message: "Delete 1 item?",
	}, 1)
	if err != nil {
		t.Fatal(err)
	}
	model.Update(richShowFormMsg{id: 1, form: form, answer: answer, response: make(chan richAskResult, 1), ack: make(chan struct{})})
	view := model.View().Content
	if !model.scroll.focusVisible() || lineCount(view) != 10 {
		t.Fatalf("30x10 long information hid the confirmation: %q", view)
	}
	for _, line := range strings.Split(view, "\n") {
		if ansi.StringWidth(line) > 30 {
			t.Fatalf("30x10 section exceeded width: %q", line)
		}
	}
}

func TestConsoleFooterShowsPagerOnlyWhenUseful(t *testing.T) {
	model := newRichRootModel(80, 24, false)
	model.View()
	footer := model.scrollFooter()
	for _, unwanted := range []string{"1–", "wheel", "following"} {
		if strings.Contains(footer, unwanted) {
			t.Fatalf("fitting footer retained %q: %q", unwanted, footer)
		}
	}
	if !strings.Contains(footer, "ctrl+g copy") {
		t.Fatalf("fitting footer omitted copy toggle: %q", footer)
	}

	model.notices = []PresentationDocument{{Blocks: []PresentationBlock{{Text: strings.Repeat("history\n", 60)}}}}
	model.View()
	footer = model.scrollFooter()
	for _, expected := range []string{"/", "wheel", "following", "ctrl+g copy"} {
		if !strings.Contains(footer, expected) {
			t.Fatalf("overflowing footer omitted %q: %q", expected, footer)
		}
	}

	model.Update(tea.KeyPressMsg{Code: 'g', Mod: tea.ModCtrl})
	footer = model.scrollFooter()
	if strings.Contains(footer, "wheel") || !strings.Contains(footer, "ctrl+g mouse") {
		t.Fatalf("copy-mode footer advertises unavailable input: %q", footer)
	}
}

func scrollTestForm(t *testing.T, kind InteractionKind, width, height int) (*richRootModel, *richHuhForm) {
	t.Helper()
	options := make([]InteractionOption, 100)
	for i := range options {
		options[i] = InteractionOption{Label: fmt.Sprintf("item-%03d", i), Value: fmt.Sprint(i)}
	}
	form, answer, err := newRichForm(NewInteractionHandler(InteractionOptions{}), InteractionRequest{
		Kind: kind, Message: "Choose", Options: options,
	}, 1)
	if err != nil {
		t.Fatal(err)
	}
	model := newRichRootModel(width, height, false)
	model.Update(richShowFormMsg{id: 1, form: form, answer: answer, response: make(chan richAskResult, 1), ack: make(chan struct{})})
	return model, form.(*richHuhForm)
}

func TestConsoleScrollListWheelDoesNotSelectOrSubmitHiddenItem(t *testing.T) {
	for _, kind := range []InteractionKind{InteractionSelect, InteractionMultiSelect} {
		t.Run(fmt.Sprint(kind), func(t *testing.T) {
			model, form := scrollTestForm(t, kind, 60, 15)
			before := fmt.Sprint(form.form.GetFocusedField().GetValue())
			for range 40 {
				model.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown, X: 4, Y: 4})
			}
			if !strings.Contains(model.View().Content, "item-099") {
				t.Fatalf("last item missing: %s", model.View().Content)
			}
			if got := fmt.Sprint(form.form.GetFocusedField().GetValue()); got != before {
				t.Fatalf("wheel changed selection from %s to %s", before, got)
			}
			_, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if cmd != nil {
				t.Fatal("hidden item was submitted")
			}
			if !model.scroll.focusVisible() || !strings.Contains(model.View().Content, "item-000") {
				t.Fatal("first Enter did not reveal selection")
			}
			_, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if cmd == nil {
				t.Fatal("visible item could not be submitted")
			}
		})
	}
}

func TestConsoleScrollListNavigationAndResizeKeepsSelectionVisible(t *testing.T) {
	for _, kind := range []InteractionKind{InteractionSelect, InteractionMultiSelect} {
		model, _ := scrollTestForm(t, kind, 120, 40)
		for range 70 {
			model.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		}
		for _, size := range [][2]int{{80, 24}, {60, 15}, {10, 3}, {120, 40}} {
			model.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			view := model.View().Content
			if lineCount(view) > size[1] {
				t.Fatalf("height overflow %dx%d: %s", size[0], size[1], view)
			}
			for _, line := range strings.Split(view, "\n") {
				if ansi.StringWidth(line) > size[0] {
					t.Fatalf("width overflow %dx%d: %s", size[0], size[1], line)
				}
			}
			if !model.tooSmall() && !strings.Contains(view, "item-070") {
				t.Fatalf("selection missing after resize: %s", view)
			}
		}
	}
}

func TestScrollAnchorPreservesLogicalTextOnReflow(t *testing.T) {
	scroll := newConsoleScroll()
	scroll.following = false
	blocks := []scrollBlock{{"first", strings.Repeat("中文长路径", 120)}, {"second", "tail"}}
	scroll.setContent(blocks, 60, 8)
	scroll.viewport.SetYOffset(4)
	anchor := scroll.anchors[4]
	scroll.setContent(blocks, 30, 8)
	got := scroll.anchors[scroll.viewport.YOffset()]
	if got != anchor {
		t.Fatalf("reflow anchor = %#v, want %#v", got, anchor)
	}
}

func TestConsoleScrollLongOutcomeWaitsForReader(t *testing.T) {
	model := newRichRootModel(60, 15, false)
	model.Update(richShowOutcomeMsg{request: FinishRequest{Outcome: Succeeded, Summary: PresentationDocument{Blocks: []PresentationBlock{{Text: strings.Repeat("result\n", 50) + "final-result"}}}}, ack: make(chan struct{})})
	_, cmd := model.Update(richOutcomeElapsedMsg{})
	if cmd != nil {
		t.Fatal("long outcome vanished before it could be read")
	}
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	if !strings.Contains(model.View().Content, "final-result") {
		t.Fatal("last result not reachable")
	}
	_, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter did not close result")
	}
}

func TestConsoleScrollCompletionPreservesPausedHistory(t *testing.T) {
	for _, summary := range []string{"done", strings.Repeat("result\n", 50)} {
		model := newRichRootModel(60, 15, false)
		model.Update(richNoticeMsg{document: PresentationDocument{Blocks: []PresentationBlock{{Text: strings.Repeat("history\n", 40)}}}, ack: make(chan struct{})})
		model.Update(tea.KeyPressMsg{Code: tea.KeyHome})
		for range 4 {
			model.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		}
		before := model.scroll.anchors[model.scroll.viewport.YOffset()]
		model.Update(richShowOutcomeMsg{request: FinishRequest{Outcome: Succeeded, Summary: PresentationDocument{Blocks: []PresentationBlock{{Text: summary}}}}, ack: make(chan struct{})})
		if got := model.scroll.anchors[model.scroll.viewport.YOffset()]; got != before {
			t.Fatalf("completion moved history reader from %#v to %#v", before, got)
		}
		if _, cmd := model.Update(richOutcomeElapsedMsg{}); cmd != nil {
			t.Fatal("completion closed while reading history")
		}
		model.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
		if _, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter}); cmd == nil {
			t.Fatal("reader could not dismiss completed outcome")
		}
	}
}

func TestConsoleScrollMultiSelectPreservesSelectAll(t *testing.T) {
	model, form := scrollTestForm(t, InteractionMultiSelect, 80, 24)
	model.Update(tea.KeyPressMsg{Code: 'a', Mod: tea.ModCtrl})
	if got := len(form.selectionOrder.answer().Values); got != 100 {
		t.Fatalf("selected %d, want 100", got)
	}
}

func TestConsoleScrollInputAndValidationRemainVisible(t *testing.T) {
	form, answer, err := newRichForm(NewInteractionHandler(InteractionOptions{}), InteractionRequest{
		Kind: InteractionText, Message: "Project path", Description: strings.Repeat("中文说明和长路径/", 80),
		Validate: func(InteractionAnswer) error { return fmt.Errorf("invalid path\nchoose an existing directory") },
	}, 1)
	if err != nil {
		t.Fatal(err)
	}
	model := newRichRootModel(60, 15, false)
	model.Update(richShowFormMsg{id: 1, form: form, answer: answer, response: make(chan richAskResult, 1), ack: make(chan struct{})})
	for range 40 {
		model.Update(tea.MouseWheelMsg{Button: tea.MouseWheelUp, X: 4, Y: 4})
	}
	model.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	if answer().Value != "x" || !model.scroll.focusVisible() {
		t.Fatal("typing did not restore input focus")
	}
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	view := model.View().Content
	if !strings.Contains(view, "invalid path") || !strings.Contains(view, "existing directory") || !model.scroll.focusVisible() {
		t.Fatalf("input/error hidden: %s", view)
	}
	plain := ansi.Strip(view)
	for _, message := range []string{"invalid path", "choose an existing directory"} {
		if !hasLinePrefix(plain, message) {
			t.Fatalf("validation message is not flush left: %q", plain)
		}
	}
	t.Logf("60x15 input with validation:\n%s", view)
}

func TestConsoleScrollMouseModeCanBeReleasedForCopy(t *testing.T) {
	model := newRichRootModel(60, 15, false)
	if model.View().MouseMode != tea.MouseModeCellMotion {
		t.Fatal("wheel reporting disabled")
	}
	model.Update(tea.KeyPressMsg{Code: 'g', Mod: tea.ModCtrl})
	if model.View().MouseMode != tea.MouseModeNone {
		t.Fatal("copy mode still captures mouse")
	}
	if !strings.Contains(model.View().Content, "ctrl+g mouse") {
		t.Fatal("missing return-to-mouse hint")
	}
	model.Update(tea.KeyPressMsg{Code: 'g', Mod: tea.ModCtrl})
	if model.View().MouseMode != tea.MouseModeCellMotion {
		t.Fatal("mouse reporting not restored")
	}
}

func TestConsoleScrollFramesFitAtBoundarySizes(t *testing.T) {
	for _, size := range [][2]int{{120, 40}, {80, 24}, {70, 20}, {69, 19}, {60, 15}, {30, 10}} {
		for _, kind := range []InteractionKind{InteractionText, InteractionSecret, InteractionConfirm, InteractionSelect, InteractionMultiSelect} {
			model, _ := scrollTestForm(t, kind, size[0], size[1])
			view := model.View().Content
			if lineCount(view) != size[1] {
				t.Fatalf("height %d, want %d: %s", lineCount(view), size[1], view)
			}
			for _, line := range strings.Split(view, "\n") {
				if ansi.StringWidth(line) > size[0] {
					t.Fatalf("line exceeds width %d: %s", size[0], line)
				}
			}
		}
	}
}

func TestConsolePinnedLineKeepsItsRowAcrossScrollingAndResize(t *testing.T) {
	const tail = "/项目📦/archive-source"
	path := "/launch-root" + strings.Repeat("/中文工作目录", 3) + tail
	model, _ := scrollTestForm(t, InteractionSelect, 120, 40)
	row := model.focusBodyTop() - 1
	model.console.Pinned = ConsoleMetadata{Label: "CWD", Value: path}
	for _, size := range [][2]int{{120, 40}, {40, 15}, {30, 10}, {120, 40}} {
		model.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		view := model.View().Content
		lines := strings.Split(view, "\n")
		if len(lines) != size[1] || model.focusBodyTop()-1 != row || !model.scroll.focusVisible() || !strings.Contains(view, "item-000") {
			t.Fatalf("%v: pinned directory changed the form layout: %s", size, view)
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > size[0] {
				t.Fatalf("%v: line exceeds width: %q", size, line)
			}
		}
		if size[0] == 120 {
			if lines[row] != "CWD  "+path {
				t.Fatalf("wide directory row = %q", lines[row])
			}
			continue
		}
		if !strings.HasPrefix(lines[row], "CWD  …") || !strings.HasSuffix(lines[row], tail) {
			t.Fatalf("%v: compact directory row = %q", size, lines[row])
		}
	}
	model.Update(tea.WindowSizeMsg{Width: 40, Height: 15})
	beforeScroll := strings.Split(model.View().Content, "\n")[row]
	for range model.scroll.viewport.TotalLineCount() {
		model.Update(tea.KeyPressMsg{Code: tea.KeyUp, Mod: tea.ModAlt})
	}
	scrolled := strings.Split(model.View().Content, "\n")
	body := scrolled[row+1:]
	for index, line := range body {
		body[index] = strings.TrimRight(line, " ")
	}
	if scrolled[row] != beforeScroll || !strings.Contains(strings.Join(body, ""), path) {
		t.Fatalf("directory could not be read from the scrolling region: %q", scrolled)
	}
	model.Update(tea.WindowSizeMsg{Width: 27, Height: 8})
	if view := model.View().Content; !strings.Contains(view, "Resize to at least 30×10") || !strings.Contains(view, "CWD  …") {
		t.Fatalf("too-small view = %q", view)
	}
}

func TestConsoleScrollOutcomePausesForCopyAndSmallWindow(t *testing.T) {
	for _, message := range []tea.Msg{tea.KeyPressMsg{Code: 'g', Mod: tea.ModCtrl}, tea.WindowSizeMsg{Width: 10, Height: 3}} {
		model := newRichRootModel(80, 24, false)
		model.Update(richShowOutcomeMsg{request: FinishRequest{Outcome: Succeeded}, ack: make(chan struct{})})
		model.Update(message)
		_, cmd := model.Update(richOutcomeElapsedMsg{})
		if cmd != nil {
			t.Fatalf("outcome closed while user was reading after %T", message)
		}
	}
}

func TestConsoleScrollDisarmsPendingEscapeCancellation(t *testing.T) {
	model := newRichRootModel(60, 15, false)
	cancelled := false
	model.Update(richStartTrackMsg{label: "Work", requestCancel: func() error { cancelled = true; return nil }, ack: make(chan struct{})})
	model.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	model.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	model.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if cancelled {
		t.Fatal("scrolling left an old Escape armed")
	}
	model.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if !cancelled {
		t.Fatal("consecutive Escape presses no longer cancel")
	}
}
