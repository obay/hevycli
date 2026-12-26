package routine

import (
	"fmt"
	"regexp"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
)

// HEV-621: the list of exercises to add drew its own number of items below the
// number of exercises found.
func TestBuilderShowsTheNumberOfExercisesToAddOnce(t *testing.T) {
	counts := regexp.MustCompile(`(?m)(\d+|No) (exercises?|items?)( found)?[ ]*$`)
	searches := []struct {
		name, typed, want string
	}{
		{"all", "", "30 exercises found"},
		{"one match", "exercise c", "2 exercises found"},
		{"no match", "zzz", "0 exercises found"},
	}
	for _, search := range searches {
		open := func(m tea.Model) tea.Model {
			return typeText(addingExercise(m), search.typed)
		}
		check := func(name string, m tea.Model) {
			t.Run(search.name+" at "+name, func(t *testing.T) {
				view := m.View()
				assert.Equal(t, []string{search.want}, counts.FindAllString(view, -1), "screen:\n%s", view)
			})
		}

		builder := newBuilder(manyTitles...)
		check("no size", open(builder))
		// From 8 rows up the screen has room for the number of exercises.
		for height := 8; height <= 40; height++ {
			size := tea.WindowSizeMsg{Width: 80, Height: height}
			check(fmt.Sprintf("%d rows", height), open(resized(builder, size)))
		}
	}
}

// HEV-621: without the list's own number of items the blank lines of the screen fitted
// in a lower terminal, where they took the rows of an exercise.
func TestBuilderShowsExercisesToAddBeforeBlankLines(t *testing.T) {
	builder := addingExercise(newBuilder(manyTitles...))
	for _, screen := range []struct{ width, from int }{{20, 16}, {80, 15}} {
		for height := screen.from; height <= 24; height++ {
			t.Run(fmt.Sprintf("%d columns and %d rows", screen.width, height), func(t *testing.T) {
				view := resized(builder, tea.WindowSizeMsg{Width: screen.width, Height: height}).View()
				shown := regexp.MustCompile(`Exercise [A-Z]\b`).FindAllString(view, -1)
				assert.GreaterOrEqual(t, len(shown), 3, "exercises:\n%s", view)
			})
		}
	}
}
