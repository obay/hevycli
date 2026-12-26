package common

import "github.com/charmbracelet/lipgloss"

// CutLine shortens a line that is wider than columns and ends it in "…", because
// Bubble Tea cuts it without a sign. A terminal with no size reports 0 columns, and
// Bubble Tea does not cut its lines: there the line stays as it is.
func CutLine(line string, columns int) string {
	const more = "…"
	if columns <= 0 || lipgloss.Width(line) <= columns {
		return line
	}
	room := columns - lipgloss.Width(more)
	if room <= 0 { // MaxWidth takes 0 for no limit
		return more
	}
	return lipgloss.NewStyle().MaxWidth(room).Render(line) + more
}
