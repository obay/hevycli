package common

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/obay/hevycli/internal/output"
)

// ErrorLayout is a layout of a screen that can show a load error. Its zero value
// shows only the search box.
type ErrorLayout interface {
	// Around is how many lines the screen has besides the error, with a help bar
	// of helpLines lines.
	Around(helpLines int) int
}

// FitLoadError returns the first of layouts, which go from the highest to the
// lowest, that fits with the load error in a terminal of width columns and height
// rows, and the error's text, wrapped to the width. Where no layout fits all of
// its lines, the text ends in "…" and has the lines that fit: the whole error is
// returned once the user leaves. A terminal with no size reports 0 columns and
// rows, and gets every part.
func FitLoadError[L ErrorLayout](err error, layouts []L, helpLines, width, height int) (L, string) {
	text := wrapLines("Error: "+output.SanitizeLines(strings.TrimSpace(err.Error())), width)
	if height <= 0 {
		return layouts[0], text
	}

	lines := strings.Split(text, "\n")
	var layout L
	for _, layout = range layouts {
		if layout.Around(helpLines)+len(lines) <= height {
			return layout, text
		}
	}

	if layout.Around(helpLines) >= height {
		var searchBox L
		layout = searchBox // the help leaves no line for the error
	}
	room := max(1, height-layout.Around(helpLines))
	if room >= len(lines) {
		return layout, text
	}
	return layout, strings.Join(append(lines[:room-1], markCut(lines[room-1], width)), "\n")
}

// wrapLines breaks the lines of text that are wider than columns, because Bubble
// Tea cuts them. It breaks between words, and inside a word only where the word
// itself is wider. A terminal with no size reports 0 columns, and Bubble Tea does
// not cut its lines: there the text stays as it is.
func wrapLines(text string, columns int) string {
	if columns <= 0 || lipgloss.Width(text) <= columns {
		return text
	}
	lines := strings.Split(lipgloss.NewStyle().Width(columns).Render(text), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ") // Render fills each line up with spaces
	}
	return strings.Join(lines, "\n")
}

// markCut ends line in "…", and shortens it so that the "…" is within columns.
func markCut(line string, columns int) string {
	const more = " …"
	if columns <= 0 {
		return line + more
	}
	room := columns - lipgloss.Width(more)
	if room <= 0 {
		return "…"
	}
	return lipgloss.NewStyle().MaxWidth(room).Render(line) + more
}
