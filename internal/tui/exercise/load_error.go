package exercise

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/obay/hevycli/internal/output"
)

// errorLayout is a layout of a screen that can show a load error. Its zero value
// shows only the search box.
type errorLayout interface {
	// around is how many lines the screen has besides the error, with a help bar
	// of helpLines lines.
	around(helpLines int) int
}

// fitLoadError returns the first of layouts, which go from the highest to the
// lowest, that fits with the load error in a terminal of width columns and height
// rows, and the error's text. Where no layout fits all of its lines, the text
// ends in "…" and has the lines that fit: the whole error is returned once the
// user leaves. A terminal with no size reports 0 rows, and gets every part.
func fitLoadError[L errorLayout](err error, layouts []L, helpLines, width, height int) (L, string) {
	text := "Error: " + output.SanitizeLines(strings.TrimSpace(err.Error()))
	if height <= 0 {
		return layouts[0], text
	}

	lines := strings.Split(text, "\n")
	var layout L
	for _, layout = range layouts {
		if layout.around(helpLines)+len(lines) <= height {
			return layout, text
		}
	}

	if layout.around(helpLines) >= height {
		var searchBox L
		layout = searchBox // the help leaves no line for the error
	}
	room := max(1, height-layout.around(helpLines))
	if room >= len(lines) {
		return layout, text
	}
	const more = " …"
	last := lines[room-1]
	if columns := width - lipgloss.Width(more); columns > 0 {
		last = lipgloss.NewStyle().MaxWidth(columns).Render(last)
	}
	return layout, strings.Join(append(lines[:room-1], last+more), "\n")
}
