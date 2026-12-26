package exercise

import (
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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

// HEV-461: the search box kept its 40 columns in a narrower terminal, which
// then cut off the end of a long search, where the next letter goes.
func TestSearchShowsTypedTextInNarrowTerminals(t *testing.T) {
	const longSearch = "abcdefghijklmnopqrstuvwxyzabcdefghijklmn13579"

	for _, width := range []int{1, 2, 3, 4, 5, 6, 10, 20, 40, 42, 43, 44, 80} {
		// Two letters need two columns and one more for the cursor.
		want := "79"
		if width < 3 {
			want = "9"
		}
		size := tea.WindowSizeMsg{Width: width, Height: 24}
		wide := tea.WindowSizeMsg{Width: 80, Height: 24}

		t.Run(fmt.Sprintf("typed at %d columns", width), func(t *testing.T) {
			m := typeSearch(NewSearchModel(nil), size, longSearch)
			assert.Contains(t, onScreen(m, width), want)
		})
		t.Run(fmt.Sprintf("resized to %d columns", width), func(t *testing.T) {
			m := typeSearch(NewSearchModel(nil), wide, longSearch)
			m, _ = m.Update(size)
			assert.Contains(t, onScreen(m, width), want)
		})
	}
}

// typeSearch sizes the search and types text into it.
func typeSearch(m tea.Model, size tea.WindowSizeMsg, text string) tea.Model {
	m, _ = m.Update(size)
	for _, r := range text {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	return m
}

// onScreen is what a terminal of this width shows: Bubble Tea cuts each line
// off at the last column.
func onScreen(m tea.Model, width int) string {
	return lipgloss.NewStyle().MaxWidth(width).Render(m.View())
}
