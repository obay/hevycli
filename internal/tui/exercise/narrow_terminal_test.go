package exercise

import (
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-122: the exercise table must draw, search and select at any terminal
// size. A pseudo-terminal that has no size reports 0 columns and 0 rows.
func TestTableWorksInTinyTerminals(t *testing.T) {
	exercises := []api.ExerciseTemplate{
		{ID: "T1", Title: "Squat"},
		{ID: "T2", Title: "Bench Press"},
	}
	sizes := []tea.WindowSizeMsg{{Width: 0, Height: 0}}
	for width := range 25 {
		sizes = append(sizes, tea.WindowSizeMsg{Width: width, Height: 24})
	}
	for height := range 14 {
		sizes = append(sizes, tea.WindowSizeMsg{Width: 80, Height: height})
	}

	for _, size := range sizes {
		t.Run(fmt.Sprintf("%dx%d", size.Width, size.Height), func(t *testing.T) {
			var m tea.Model = NewTableModel(nil)
			for _, msg := range []tea.Msg{
				size,
				tableExercisesLoadedMsg{exercises: exercises},
				tea.KeyMsg{Type: tea.KeyDown},
				tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")},
				tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("bench")},
				tea.KeyMsg{Type: tea.KeyEnter}, // leave the search
				tea.KeyMsg{Type: tea.KeyEnter}, // select
			} {
				require.NotPanics(t, func() {
					m, _ = m.Update(msg)
					_ = m.View()
				}, "after %v", msg)
			}

			selected := m.(TableModel).selected
			require.NotNil(t, selected)
			assert.Equal(t, "T2", selected.ID)
		})
	}
}
