package common

import (
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

// FitTextInput gives the typed text the room that columns leaves, up to widest,
// so that the terminal does not cut off its end. Below 5 columns the text input
// loses its "> ". A terminal with no size reports 0 columns, and Bubble Tea does
// not cut its lines: there the text input gets the widest size.
func FitTextInput(input *textinput.Model, columns, widest int) {
	input.Prompt = "> "
	if columns > 0 && columns < 5 {
		input.Prompt = ""
	}

	input.Width = widest
	if columns > 0 {
		reserved := lipgloss.Width(input.Prompt) + 1 // the cursor
		// At least 1: the text input panics on a negative width.
		input.Width = max(1, min(columns-reserved, widest))
	}

	// The text input picks the part of the text to show when the cursor leaves
	// the part shown before, not when the width changes. Go to the end and back.
	position := input.Position()
	input.CursorEnd()
	input.SetCursor(position)
}
