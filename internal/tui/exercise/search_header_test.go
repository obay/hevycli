package exercise

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// headerScreens are the terminals and searches in which the header of the exercise
// search is checked.
func headerScreens() map[string]SearchModel {
	open := func(msgs ...tea.Msg) tea.Model {
		m, _ := NewSearchModel(nil).Update(exercisesLoadedMsg{exercises: manyExercises()})
		for _, msg := range msgs {
			m, _ = m.Update(msg)
		}
		return m
	}
	screens := map[string]SearchModel{
		"no size":         open().(SearchModel),
		"no size, picker": NewPickerModel(manyExercises(), "back to workout"),
	}
	// From 6 rows up the search shows the number of exercises.
	for height := 6; height <= 40; height++ {
		size := tea.WindowSizeMsg{Width: 80, Height: height}
		screens[fmt.Sprintf("%d rows", height)] = open(size).(SearchModel)
		screens[fmt.Sprintf("%d rows, search", height)] = typeSearch(open(), size, "lift 0").(SearchModel)
	}
	return screens
}

// HEV-595: the list drew its own number of items below the number of exercises.
func TestSearchShowsTheNumberOfExercisesOnce(t *testing.T) {
	for name, m := range headerScreens() {
		t.Run(name, func(t *testing.T) {
			view := m.View()
			assert.Equal(t, 1, strings.Count(view, fmt.Sprintf("%d exercises found", len(m.filtered))), "screen:\n%s", view)
			assert.NotContains(t, view, fmt.Sprintf("%d items", len(m.filtered)))
		})
	}
}

// HEV-595: the list drew a second title, "Exercise Templates", between the number of
// exercises and the first exercise. At most one empty line belongs there.
func TestSearchShowsNoSecondTitleAboveTheExercises(t *testing.T) {
	for name, m := range headerScreens() {
		t.Run(name, func(t *testing.T) {
			view := m.View()
			lines := strings.Split(view, "\n")
			count := slices.IndexFunc(lines, func(line string) bool { return strings.Contains(line, "exercises found") })
			first := slices.IndexFunc(lines, func(line string) bool { return strings.Contains(line, "Lift 00") })
			require.NotEqual(t, -1, count, "number of exercises:\n%s", view)
			require.NotEqual(t, -1, first, "first exercise:\n%s", view)

			between := lines[count+1 : first]
			assert.LessOrEqual(t, len(between), 1, "lines above the first exercise:\n%s", view)
			for _, line := range between {
				assert.Empty(t, line)
			}
		})
	}
}
