package prompt

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
)

// HEV-580: the prompt left 4 rows of the terminal empty below its help line, so
// it showed one option where there was room for two or three. From 10 rows, where
// every part of the screen fits, it must use them all.
func TestSelectUsesAllRowsOfTheTerminal(t *testing.T) {
	const (
		otherLines  = 8 // title, page marker and both helps, with their blank lines
		optionLines = 3 // name, description and a blank line
	)
	for height := 10; height <= 40; height++ {
		size := tea.WindowSizeMsg{Width: 80, Height: height}
		for name, msgs := range map[string][]tea.Msg{
			"opened":      {size},
			"resized":     {tea.WindowSizeMsg{Width: 80, Height: 5}, size},
			"filter open": {size, typed("/")},
		} {
			t.Run(fmt.Sprintf("%s %d rows", name, height), func(t *testing.T) {
				view := openLifts(msgs...).View()
				assert.Equal(t, height, lipgloss.Height(view), "lines of the screen:\n%s", view)
				rows := height - otherLines
				if name == "filter open" {
					rows++ // the filter box is one line shorter than the title
				}
				want := max(1, rows/optionLines)
				assert.Equal(t, want, strings.Count(view, "chest"), "options on screen:\n%s", view)
			})
		}
	}
}

// 'hevycli completion' has four options: all must show in a terminal with room
// for them.
func TestSelectShowsAllOfFourOptionsIn20Rows(t *testing.T) {
	view := openSelectWith(4, tea.WindowSizeMsg{Width: 80, Height: 20}).View()
	requireFits(t, view, 20)
	for _, option := range manyOptions()[:4] {
		assert.Contains(t, view, option.Title)
	}
}
