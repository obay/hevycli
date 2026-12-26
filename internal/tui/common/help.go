package common

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// JoinHelp joins the keys of a help bar into lines of at most columns, because
// Bubble Tea cuts longer ones. It breaks between keys, so that each stays beside
// what it does, and between the words of a key only where the key itself is wider
// than the terminal. A terminal with no size reports 0 columns, and Bubble Tea does
// not cut its lines: there the help bar is one line.
func JoinHelp(keys []string, columns int) string {
	var lines []string
	for _, line := range fillLines(keys, " • ", columns) {
		if columns > 0 && lipgloss.Width(line) > columns { // one key
			lines = append(lines, fillLines(strings.Fields(line), " ", columns)...)
			continue
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// fillLines joins parts with separator and starts a new line where the next part
// does not fit. A part wider than columns gets a line of its own.
func fillLines(parts []string, separator string, columns int) []string {
	var lines []string
	for _, part := range parts {
		if last := len(lines) - 1; last >= 0 {
			joined := lines[last] + separator + part
			if columns <= 0 || lipgloss.Width(joined) <= columns {
				lines[last] = joined
				continue
			}
		}
		lines = append(lines, part)
	}
	return lines
}

// ExtraHelpLines is how many lines the highest of these help bars needs beyond the
// two that a screen has room for. The caller makes its list that much shorter.
func ExtraHelpLines(columns int, bars ...[]string) int {
	extra := 0
	for _, keys := range bars {
		extra = max(extra, lipgloss.Height(JoinHelp(keys, columns))-2)
	}
	return extra
}
