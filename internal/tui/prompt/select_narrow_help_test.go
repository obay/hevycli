package prompt

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The help of 'hevycli completion', 63 columns with the keys after it.
const shellHelp = "Choose the shell for completion scripts"

// openShells returns the select prompt with that help, after msgs.
func openShells(msgs ...tea.Msg) tea.Model {
	var m tea.Model = newSelectModel("Pick a Lift", manyOptions(), shellHelp)
	for _, msg := range msgs {
		m, _ = m.Update(msg)
	}
	return m
}

// HEV-585: the help was one line, and Bubble Tea cut its end, "esc cancel", in a
// narrower terminal. Every key must be on screen, beside what it does, and the rest
// of the screen must still fit.
func TestSelectShowsAllHelpInNarrowTerminals(t *testing.T) {
	want := []string{shellHelp, "/ filter", "esc cancel"}
	for width := 12; width <= 100; width++ {
		size := tea.WindowSizeMsg{Width: width, Height: 24}
		for name, msgs := range map[string][]tea.Msg{
			"opened":        {size},
			"resized":       {tea.WindowSizeMsg{Width: 100, Height: 24}, size},
			"filter open":   {size, typed("/")},
			"full key help": {size, typed("?")},
		} {
			t.Run(fmt.Sprintf("%s, %d columns", name, width), func(t *testing.T) {
				shown := onScreen(openShells(msgs...), width)
				requireFits(t, shown, 24)
				assert.Contains(t, shown, "Lift 00")

				start := strings.LastIndex(shown, "Choose")
				require.GreaterOrEqual(t, start, 0, "no help:\n%s", shown)
				var parts []string
				for _, line := range strings.Split(shown[start:], "\n") {
					parts = append(parts, strings.Split(strings.TrimRight(line, " "), " • ")...)
				}
				if width >= lipgloss.Width(shellHelp) {
					assert.Equal(t, want, parts, "each key on one line with what it does")
				} else {
					assert.Equal(t, strings.Join(want, " "), strings.Join(parts, " "), "every word")
				}
			})
		}
	}
}

// A help of several lines leaves fewer for the rest. In a short terminal too, the
// screen must fit, with the title and the chosen option.
func TestSelectFitsShortTerminalsWithHelpOfSeveralLines(t *testing.T) {
	for _, tt := range []struct{ width, helpLines int }{{63, 1}, {62, 2}, {40, 2}, {38, 3}, {20, 4}} {
		for height := 2; height <= 30; height++ {
			t.Run(fmt.Sprintf("%dx%d", tt.width, height), func(t *testing.T) {
				shown := onScreen(openShells(tea.WindowSizeMsg{Width: tt.width, Height: height}), tt.width)
				requireFits(t, shown, height)
				assert.Contains(t, shown, "Pick a Lift")
				assert.Contains(t, shown, "Lift 00")
				// Below the title and the option.
				assert.Equal(t, height >= tt.helpLines+2, strings.Contains(shown, "esc cancel"), "help:\n%s", shown)
			})
		}
	}
}
