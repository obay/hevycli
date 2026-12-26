package prompt

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-566: the help was one line of 74 columns, and Bubble Tea cut its end,
// "esc cancel", in a narrower terminal. Every key must be on screen, beside what it
// does, and the rest of the screen must still fit.
func TestSearchSelectShowsAllHelpInNarrowTerminals(t *testing.T) {
	const help = "Type to filter by exercise name"
	loaded := optionsLoadedMsg{options: manyOptions()}
	rowKeys := []string{help, "↑/↓ navigate", "enter select", "esc cancel"}
	noRowKeys := []string{help, "esc cancel"}
	states := []struct {
		name string
		msgs []tea.Msg
		want []string // the parts of the help
		text string   // what else must be on screen
	}{
		{"loading", nil, noRowKeys, "Loading..."},
		{"load error", []tea.Msg{loadErrMsg{err: errors.New("offline")}}, noRowKeys, "offline"},
		{"no match", []tea.Msg{loaded, typed("zzz")}, noRowKeys, "No items."},
		{"loaded", []tea.Msg{loaded}, rowKeys, "Lift 00"},
	}
	for _, state := range states {
		for width := 12; width <= 100; width++ {
			size := tea.WindowSizeMsg{Width: width, Height: 24}
			orders := map[string][]tea.Msg{
				"size first": append([]tea.Msg{size}, state.msgs...),
				"resized":    append(append([]tea.Msg{tea.WindowSizeMsg{Width: 100, Height: 24}}, state.msgs...), size),
			}
			for name, msgs := range orders {
				t.Run(fmt.Sprintf("%s, %s, %d columns", state.name, name, width), func(t *testing.T) {
					var m tea.Model = newSearchSelectModel(SearchSelectConfig{Title: "Select a Lift", Help: help})
					for _, msg := range msgs {
						m, _ = m.Update(msg)
					}
					shown := onScreen(m, width)
					requireFits(t, shown, 24)
					assert.Contains(t, shown, state.text)

					start := strings.LastIndex(shown, "Type")
					require.GreaterOrEqual(t, start, 0, "no help:\n%s", shown)
					var parts []string
					for _, line := range strings.Split(shown[start:], "\n") {
						parts = append(parts, strings.Split(strings.TrimRight(line, " "), " • ")...)
					}
					if width >= lipgloss.Width(help) {
						assert.Equal(t, state.want, parts, "each key on one line with what it does")
					} else {
						assert.Equal(t, strings.Join(state.want, " "), strings.Join(parts, " "), "every word")
					}
				})
			}
		}
	}
}

// A help of several lines leaves fewer for the rest. In a short terminal too, the
// screen must fit, with the search box and the chosen option.
func TestSearchSelectFitsShortTerminalsWithHelpOfSeveralLines(t *testing.T) {
	for _, tt := range []struct{ width, helpLines int }{{74, 1}, {73, 2}, {40, 2}, {31, 3}, {20, 5}} {
		for height := 2; height <= 30; height++ {
			t.Run(fmt.Sprintf("%dx%d", tt.width, height), func(t *testing.T) {
				var m tea.Model = newSearchSelectModel(SearchSelectConfig{Title: "Select a Lift", Help: "Type to filter by exercise name"})
				m, _ = m.Update(optionsLoadedMsg{options: manyOptions()})
				m, _ = m.Update(tea.WindowSizeMsg{Width: tt.width, Height: height})
				shown := onScreen(m, tt.width)
				requireFits(t, shown, height)
				assert.Contains(t, shown, "> ")
				assert.Contains(t, shown, "Lift 00")
				// Below the search box and the option.
				assert.Equal(t, height >= tt.helpLines+2, strings.Contains(shown, "esc cancel"), "help:\n%s", shown)
			})
		}
	}
}
