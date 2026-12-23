package terminal

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type focusStep struct {
	state PhaseState
	name  string
}

func (model *richRootModel) focusShell() string {
	styles := richStyles(model.color)
	width := model.formWidth()
	command, target := model.consoleCommand(), model.console.Target
	if command == "" {
		command = "YCY"
	}
	if target == "" {
		target = "terminal session"
	}
	role := VisualRoleActive
	if model.mode == richOutcomeMode {
		role = transcriptOutcomeRole(model.outcome.Outcome)
	}
	status := styles[role].Render(consoleTruncate(model.consoleStatusLabel(), width/2))
	identity := styles[VisualRoleTitle].Render(stripTerminalControl(command)) +
		styles[VisualRoleMuted].Render("  "+stripTerminalControl(target))
	identity = consoleTruncate(identity, max(width-lipgloss.Width(status)-2, 1))
	gap := max(width-lipgloss.Width(identity)-lipgloss.Width(status), 0)
	titleBar := consoleTruncate(identity+strings.Repeat(" ", gap)+status, width)
	divider := focusThemeStyle(model.color, focusDivider).Render(strings.Repeat("─", width))
	lines := []string{titleBar, divider}
	if trail := model.focusTrail(width); trail != "" {
		lines = append(lines, trail)
	}
	return strings.Join(lines, "\n")
}

func (model *richRootModel) focusBodyTop() int {
	return lineCount(model.focusShell()) + 1
}

func (model *richRootModel) pinnedLine(width int) string {
	field := model.console.Pinned
	if field.Label == "" {
		return ""
	}
	styles := richStyles(model.color)
	prefix := field.Label + "  "
	available := width - ansi.StringWidth(prefix)
	if available <= 0 {
		return styles[VisualRoleMuted].Render(consoleTruncate(field.Label, width))
	}
	value := field.Value
	if excess := ansi.StringWidth(value) - available; excess > 0 {
		value = ansi.TruncateLeft(value, excess+1, "…")
		// TruncateLeft can keep a wide grapheme that straddles the cut.
		if overflow := ansi.StringWidth(value) - available; overflow > 0 {
			value = ansi.TruncateLeft(field.Value, excess+1+overflow, "…")
		}
		if value == "" {
			value = "…"
		}
	}
	return styles[VisualRoleMuted].Render(prefix) + styles[VisualRolePlain].Render(value)
}

func (model *richRootModel) focusTrail(width int) string {
	if model.mode == richOutcomeMode {
		return ""
	}
	if model.checklist != nil {
		return ansi.Wrap(model.checklist.summary(model.track.phases), width, "")
	}
	rows := make([]focusStep, 0, len(model.formRows))
	for _, step := range model.formRows {
		rows = append(rows, focusStep{state: step.state, name: step.name})
	}
	current := -1
	if model.mode == richFormMode {
		for index, step := range model.formRows {
			if step.id == model.formID {
				current = index
				break
			}
		}
	} else if model.mode == richTrackMode && model.track != nil {
		rows = make([]focusStep, 0, len(model.track.phases))
		currentPhase := model.track.currentPhase()
		for index, phase := range model.track.phases {
			rows = append(rows, focusStep{state: phase.State, name: phase.Name})
			if phase == currentPhase {
				current = index
			}
		}
	}
	if len(rows) == 0 {
		return ""
	}
	if current < 0 || current >= len(rows) {
		current = focusRowIndex(rows)
	}
	styles := richStyles(model.color)
	separator := focusThemeStyle(model.color, focusDim).Render("  ─  ")
	render := func(start, end int) string {
		parts := make([]string, 0, end-start)
		for _, row := range rows[start:end] {
			glyph, _ := consoleStateLabel(row.state)
			style := styles[consoleStateRole(row.state)]
			switch row.state {
			case PhaseActive:
				style = focusThemeEmphasis(focusThemeStyle(model.color, focusAccent), model.color)
			case PhasePending:
				style = focusThemeStyle(model.color, focusDim)
			}
			parts = append(parts, style.Render(glyph+" "+stripTerminalControl(row.name)))
		}
		return strings.Join(parts, separator)
	}
	start := max(current-1, 0)
	end := min(start+3, len(rows))
	for end-start > 1 && lipgloss.Width(render(start, end)) > width {
		if end-1 > current {
			end--
		} else {
			start++
		}
	}
	return consoleTruncate(render(start, end), width)
}

func focusRowIndex(rows []focusStep) int {
	for index := len(rows) - 1; index >= 0; index-- {
		if rows[index].state == PhaseActive {
			return index
		}
	}
	for index := len(rows) - 1; index >= 0; index-- {
		if rows[index].state == PhaseFailed || rows[index].state == PhaseCancelled {
			return index
		}
	}
	for index := len(rows) - 1; index >= 0; index-- {
		if rows[index].state == PhaseCompleted {
			return index
		}
	}
	return 0
}
