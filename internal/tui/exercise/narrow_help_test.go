package exercise

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-517: Bubble Tea cuts every line at the terminal width, so in a narrow
// terminal the one-line help bars lost their last keys, esc quit first. They go on
// over more lines instead, and the screen still fits in 24 lines: Bubble Tea drops
// the top lines of a higher one.
func TestHelpShowsEveryKeyInNarrowTerminals(t *testing.T) {
	exercises := make([]api.ExerciseTemplate, 50)
	for i := range exercises {
		exercises[i] = api.ExerciseTemplate{ID: fmt.Sprint(i), Title: fmt.Sprintf("Exercise %d", i)}
	}
	screens := []struct {
		name string
		new  func() tea.Model
		msgs []tea.Msg
		keys []string
	}{
		{"search", func() tea.Model { return NewSearchModel(nil) },
			[]tea.Msg{exercisesLoadedMsg{exercises: exercises}},
			[]string{"↑/↓ navigate", "enter select", "esc quit"}},
		{"picker", func() tea.Model { return NewPickerModel(exercises, "back to workout") },
			nil,
			[]string{"↑/↓ navigate", "enter select", "esc back to workout"}},
		{"table", func() tea.Model { return NewTableModel(nil) },
			[]tea.Msg{tableExercisesLoadedMsg{exercises: exercises}},
			[]string{"↑/↓ navigate", "enter select", "/ search", "esc clear/quit", "q quit"}},
		{"table while searching", func() tea.Model { return NewTableModel(nil) },
			[]tea.Msg{
				tableExercisesLoadedMsg{exercises: exercises},
				tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")},
			},
			[]string{"type to search", "enter/esc back to table", "ctrl+c quit"}},
	}

	for _, screen := range screens {
		widest := 0
		for _, key := range screen.keys {
			widest = max(widest, lipgloss.Width(key))
		}
		// 10 columns: the longest word, clear/quit.
		for width := 10; width <= 100; width++ {
			t.Run(fmt.Sprintf("%s at %d columns", screen.name, width), func(t *testing.T) {
				m, _ := screen.new().Update(tea.WindowSizeMsg{Width: width, Height: 24})
				for _, msg := range screen.msgs {
					m, _ = m.Update(msg)
				}

				shown := onScreen(m, width)
				assert.LessOrEqual(t, lipgloss.Height(shown), 24, "higher than the terminal:\n%s", shown)

				firstWord := strings.Fields(screen.keys[0])[0]
				start := strings.LastIndex(shown, firstWord)
				require.GreaterOrEqual(t, start, 0, "no help bar:\n%s", shown)
				var keys []string
				for _, line := range strings.Split(shown[start:], "\n") {
					keys = append(keys, strings.Split(strings.TrimRight(line, " "), " • ")...)
				}
				if width >= widest {
					assert.Equal(t, screen.keys, keys, "each key on one line with what it does")
				} else {
					assert.Equal(t, strings.Join(screen.keys, " "), strings.Join(keys, " "), "every word")
				}
			})
		}
	}
}
