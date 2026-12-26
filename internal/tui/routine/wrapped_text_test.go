package routine

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
)

// fullTitle has as many characters as the title input accepts.
var fullTitle = strings.Repeat("Push day with a long name ", 4)[:98] + "QZ"

// textScreens opens each screen of the builder in a terminal of the given size,
// and holds the texts that the screen must show whole.
var textScreens = []struct {
	name string
	open func(t *testing.T, size tea.WindowSizeMsg) tea.Model
	want []string
}{
	{"title", func(_ *testing.T, size tea.WindowSizeMsg) tea.Model {
		return resized(newBuilder("Squat"), size)
	}, []string{"Create Routine", "enter continue • esc cancel"}},
	{"empty exercise list", func(_ *testing.T, size tea.WindowSizeMsg) tea.Model {
		return titled(size)
	}, []string{
		"Title: " + fullTitle,
		"No exercises added yet. Press 'a' to add exercises.",
		"[a] add exercise • [esc] back",
	}},
	{"add exercise", func(_ *testing.T, size tea.WindowSizeMsg) tea.Model {
		return typeText(titled(size), "a")
	}, []string{"↑/↓ navigate • enter select • esc cancel"}},
	{"exercise list", func(_ *testing.T, size tea.WindowSizeMsg) tea.Model {
		return withSquat(size)
	}, []string{
		"Title: " + fullTitle,
		"↑/↓ navigate • [a] add • [enter] edit • [d] delete • [s] save • [esc] back",
		"[K/J] move up/down",
	}},
	{"edit", func(_ *testing.T, size tea.WindowSizeMsg) tea.Model {
		return press(withSquat(size), tea.KeyEnter, 1)
	}, []string{"tab next field • enter save • esc cancel"}},
	{"refused edit", func(_ *testing.T, size tea.WindowSizeMsg) tea.Model {
		return press(retype(press(withSquat(size), tea.KeyEnter, 1), "0"), tea.KeyEnter, 1)
	}, []string{"Error: sets must be a whole number from 1 to 20"}},
	{"confirm", func(_ *testing.T, size tea.WindowSizeMsg) tea.Model {
		return typeText(withSquat(size), "s")
	}, []string{
		"Save Routine?",
		"Title: " + fullTitle,
		"1. Squat (3 sets)",
		"enter confirm • esc cancel",
	}},
	{"failed save", func(_ *testing.T, size tea.WindowSizeMsg) tea.Model {
		m, _ := typeText(withSquat(size), "s").Update(errMsg{err: errors.New("failed to create routine: no network")})
		return m
	}, []string{"Error: failed to create routine: no network"}},
}

func resized(m tea.Model, size tea.WindowSizeMsg) tea.Model {
	m, _ = m.Update(size)
	return m
}

// titled returns a builder on the exercise list screen, with the longest title.
func titled(size tea.WindowSizeMsg) tea.Model {
	return press(typeText(resized(newBuilder("Squat"), size), fullTitle), tea.KeyEnter, 1)
}

func withSquat(size tea.WindowSizeMsg) tea.Model {
	return press(typeText(titled(size), "a"), tea.KeyEnter, 1)
}

// HEV-480: each text was one line, so a terminal narrower than the text cut off
// its end: the end of the title, and the last keys of the help.
func TestBuilderShowsWholeTextsInNarrowTerminals(t *testing.T) {
	for _, screen := range textScreens {
		for _, width := range []int{10, 20, 45, 80, 120} {
			t.Run(fmt.Sprintf("%s at %d columns", screen.name, width), func(t *testing.T) {
				size := tea.WindowSizeMsg{Width: width, Height: 60}
				shown := unwrapped(onScreen(screen.open(t, size), width))
				for _, text := range screen.want {
					assert.Contains(t, shown, unwrapped(text))
				}
			})
		}
	}
}

// Bubble Tea drops the top lines of a screen higher than the terminal, so the
// lists must make room for the lines that wrapping adds.
func TestBuilderWrappedTextsKeepTheTopOfTheScreen(t *testing.T) {
	for _, screen := range textScreens {
		t.Run(screen.name, func(t *testing.T) {
			m := screen.open(t, tea.WindowSizeMsg{Width: 20, Height: 24})
			assert.LessOrEqual(t, strings.Count(m.View(), "\n")+1, 24)
		})
	}
}

// The shorter list still shows the selected exercise.
func TestBuilderShortExerciseListShowsTheSelection(t *testing.T) {
	titles := []string{"Alpha", "Bravo", "Charlie", "Delta", "Echo"}
	m := resized(builderWithExercises(t, titles...), tea.WindowSizeMsg{Width: 20, Height: 24})
	m = press(m, tea.KeyUp, len(titles))
	for i, title := range titles {
		assert.Contains(t, onScreen(m, 20), fmt.Sprintf("%d. %s", i+1, title))
		m = press(m, tea.KeyDown, 1)
	}
}

// unwrapped removes the white space, which differs once a text is wrapped.
func unwrapped(text string) string {
	return strings.Join(strings.Fields(text), "")
}
