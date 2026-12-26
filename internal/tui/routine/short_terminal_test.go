package routine

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
)

// manyTitles are more exercises than any terminal in these tests has rows.
var manyTitles = func() []string {
	titles := make([]string, 30)
	for i := range titles {
		titles[i] = fmt.Sprintf("Exercise %c", 'A'+i%26)
	}
	return titles
}()

// shortScreens opens each screen of a builder with many exercises. from is the
// fewest rows of an 80-column terminal that hold the texts without blank lines,
// and want are the texts that must show from there on.
var shortScreens = []struct {
	name string
	from int
	open func(m tea.Model) tea.Model
	want []string
}{
	{"exercise list", 8, func(m tea.Model) tea.Model {
		return press(m, tea.KeyUp, len(manyTitles))
	}, []string{"Title: ", "1. Exercise A", "[s] save", "[K/J] move up/down"}},
	{"add exercise", 8, func(m tea.Model) tea.Model {
		return typeText(m, "a")
	}, []string{"Search: ", "30 exercises found", "Exercise A", "enter select"}},
	{"edit", 6, func(m tea.Model) tea.Model {
		return press(press(m, tea.KeyUp, len(manyTitles)), tea.KeyEnter, 1)
	}, []string{"Exercise A", "Sets: ", "Rest (seconds): ", "Notes: ", "enter save"}},
	{"refused edit", 7, func(m tea.Model) tea.Model {
		return press(retype(press(m, tea.KeyEnter, 1), "0"), tea.KeyEnter, 1)
	}, []string{"Sets: ", "Notes: ", "Error: sets must be", "enter save"}},
	{"confirm", 7, func(m tea.Model) tea.Model {
		return typeText(m, "s")
	}, []string{"Save Routine?", "Title: ", "Exercises: 30", "1. Exercise A", "↓ more", "↑/↓ scroll"}},
	{"failed save", 8, func(m tea.Model) tea.Model {
		m, _ = typeText(m, "s").Update(errMsg{err: errors.New("no network")})
		return m
	}, []string{"Error: no network", "Save Routine?", "1. Exercise A", "↓ more", "↑/↓ scroll"}},
}

// HEV-505: only the lists got shorter in a short terminal. When the other texts
// and their blank lines were higher than the terminal, Bubble Tea dropped the
// top lines of the screen.
func TestBuilderKeepsTheTopOfTheScreenInShortTerminals(t *testing.T) {
	for _, screen := range shortScreens {
		for height := screen.from; height <= 24; height++ {
			t.Run(fmt.Sprintf("%s at %d rows", screen.name, height), func(t *testing.T) {
				size := tea.WindowSizeMsg{Width: 80, Height: height}
				m := screen.open(resized(builderWithExercises(t, manyTitles...), size))
				view := m.View()
				assert.LessOrEqual(t, lipgloss.Height(view), height, "rows of the screen")
				assert.Contains(t, view, "Create Routine")
				for _, text := range screen.want {
					assert.Contains(t, view, text)
				}
			})
		}
	}
}

// Every exercise can be reached on the short screens too.
func TestBuilderScrollsThroughAllExercisesInAShortTerminal(t *testing.T) {
	size := tea.WindowSizeMsg{Width: 80, Height: 10}

	t.Run("exercise list", func(t *testing.T) {
		m := resized(builderWithExercises(t, manyTitles...), size)
		m = press(m, tea.KeyUp, len(manyTitles))
		for i, title := range manyTitles {
			assert.Contains(t, m.View(), fmt.Sprintf("%d. %s", i+1, title))
			m = press(m, tea.KeyDown, 1)
		}
	})
	t.Run("confirm", func(t *testing.T) {
		m := typeText(resized(builderWithExercises(t, manyTitles...), size), "s")
		for i, title := range manyTitles {
			assert.Contains(t, m.View(), fmt.Sprintf("%d. %s", i+1, title))
			m = press(m, tea.KeyDown, 1)
		}
		// One key press moves back from the end: the scroll position stopped there.
		m = press(m, tea.KeyUp, 1)
		assert.Contains(t, m.View(), "↓ more")
	})
}

// A terminal with enough rows keeps the blank lines between the texts.
func TestBuilderKeepsBlankLinesWhenTheyFit(t *testing.T) {
	for _, screen := range shortScreens {
		t.Run(screen.name, func(t *testing.T) {
			m := screen.open(resized(builderWithExercises(t, manyTitles...), tea.WindowSizeMsg{Width: 80, Height: 24}))
			lines := strings.Split(m.View(), "\n")
			assert.Empty(t, strings.TrimSpace(lines[1]), "the line under the name of the builder")
		})
	}
}
