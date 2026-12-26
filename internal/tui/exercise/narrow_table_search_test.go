package exercise

import (
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
)

// tableSearch is longer than any search box: no other text on the screen
// contains its last letters.
const tableSearch = "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefgh13579"

// HEV-462: the end of the typed search, where the next letter goes, must be
// visible at any terminal width. The label "Search: > " took the first ten
// columns, so a terminal of ten columns or fewer showed none of it.
func TestTableShowsTypedSearchInNarrowTerminals(t *testing.T) {
	for width := 1; width <= 80; width++ {
		// Two letters need two columns and one more for the cursor.
		want := "79"
		if width < 3 {
			want = "9"
		}
		size := tea.WindowSizeMsg{Width: width, Height: 24}
		wide := tea.WindowSizeMsg{Width: 80, Height: 24}

		t.Run(fmt.Sprintf("typed at %d columns", width), func(t *testing.T) {
			m := searchTable(size, tableSearch)
			assert.Contains(t, tableOnScreen(m, width), want)
		})
		t.Run(fmt.Sprintf("resized to %d columns", width), func(t *testing.T) {
			m, _ := searchTable(wide, tableSearch).Update(size)
			assert.Contains(t, tableOnScreen(m, width), want)
		})
		t.Run(fmt.Sprintf("resized to %d columns with the cursor inside the text", width), func(t *testing.T) {
			m := searchTable(wide, tableSearch)
			for range 3 {
				m, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
			}
			m, _ = m.Update(size)
			assert.Contains(t, tableOnScreen(m, width), "5", "the letter under the cursor")
		})
	}
}

// The label goes away only where there is no room for it, and comes back when
// the terminal is made wider. A terminal with no size reports 0 columns, and
// Bubble Tea does not cut its lines.
func TestTableKeepsItsSearchLabelWhereItFits(t *testing.T) {
	m := searchTable(tea.WindowSizeMsg{Width: 80, Height: 24}, "bench")
	for _, width := range []int{80, 5, 20, 0} {
		m, _ = m.Update(tea.WindowSizeMsg{Width: width, Height: 24})
		if width == 5 {
			assert.NotContains(t, m.View(), "Search:")
			continue
		}
		assert.Contains(t, m.View(), "Search: > bench", "%d columns", width)
	}
}

// searchTable opens the table in a terminal of this size and types a search.
func searchTable(size tea.WindowSizeMsg, text string) tea.Model {
	var m tea.Model = NewTableModel(nil)
	m, _ = m.Update(size)
	for _, r := range "/" + text {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	return m
}

// tableOnScreen is what a terminal of this width shows: Bubble Tea cuts each
// line off at the last column.
func tableOnScreen(m tea.Model, width int) string {
	return lipgloss.NewStyle().MaxWidth(width).Render(m.View())
}

// The search box shows at most 60 columns of text, however wide the terminal
// is. A terminal with no size gets the full width too.
func TestTableSearchIsAtMost60ColumnsWide(t *testing.T) {
	shown := tableSearch[len(tableSearch)-60:]
	for _, width := range []int{0, 71, 80, 200} {
		view := searchTable(tea.WindowSizeMsg{Width: width, Height: 24}, tableSearch).View()
		assert.Contains(t, view, "Search: > "+shown, "%d columns", width)
	}
}
