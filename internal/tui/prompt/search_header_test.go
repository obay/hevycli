package prompt

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// searchScreens are the terminals and searches in which the header of the
// search-and-select prompt is checked.
func searchScreens() map[string]tea.Model {
	loaded := optionsLoadedMsg{options: manyOptions()}
	screens := map[string]tea.Model{"no size": openSearch(loaded)}
	// From 6 rows up the prompt shows the number of options.
	for height := 6; height <= 40; height++ {
		size := tea.WindowSizeMsg{Width: 80, Height: height}
		screens[fmt.Sprintf("%d rows", height)] = openSearch(loaded, size)
		screens[fmt.Sprintf("%d rows, search", height)] = openSearch(loaded, size, typed("lift 0"))
	}
	return screens
}

// HEV-567: the list drew its own number of items below the one of the prompt.
func TestSearchSelectShowsTheNumberOfOptionsOnce(t *testing.T) {
	for name, m := range searchScreens() {
		t.Run(name, func(t *testing.T) {
			found := len(m.(searchSelectModel).filtered)
			view := m.View()
			assert.Equal(t, 1, strings.Count(view, fmt.Sprintf("%d item", found)), "screen:\n%s", view)
		})
	}
}

// HEV-567: the list drew its title bar without a title, a coloured block, between
// the number of options and the first option. At most one empty line belongs there.
func TestSearchSelectShowsNoEmptyTitleAboveTheOptions(t *testing.T) {
	for name, m := range searchScreens() {
		t.Run(name, func(t *testing.T) {
			view := m.View()
			lines := strings.Split(view, "\n")
			count := slices.IndexFunc(lines, func(line string) bool { return strings.Contains(line, "item(s) found") })
			first := slices.IndexFunc(lines, func(line string) bool { return strings.Contains(line, "Lift 00") })
			require.NotEqual(t, -1, count, "number of options:\n%s", view)
			require.NotEqual(t, -1, first, "first option:\n%s", view)

			between := lines[count+1 : first]
			assert.LessOrEqual(t, len(between), 1, "lines above the first option:\n%s", view)
			for _, line := range between {
				assert.Empty(t, line)
			}
		})
	}
}
