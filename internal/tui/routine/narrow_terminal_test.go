package routine

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
)

// longText fills every text field: no other text on the screens contains its
// last letters.
const longText = "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopQZ"

// textFields opens the screen of each text field of the builder with the focus
// in that field, and holds a text to type there.
var textFields = []struct {
	name, label string
	open        func(t *testing.T) tea.Model
	text        string
}{
	{"title", "Title:", func(*testing.T) tea.Model { return newBuilder("Squat") }, longText},
	{"search", "Search:", func(*testing.T) tea.Model {
		return typeText(press(typeText(newBuilder("Squat"), "Legs"), tea.KeyEnter, 1), "a")
	}, longText},
	{"sets", "Sets:", func(t *testing.T) tea.Model { return retype(editingBuilder(t), "") }, "17"},
	{"rest", "Rest (seconds):", func(t *testing.T) tea.Model {
		return retype(press(editingBuilder(t), tea.KeyTab, 1), "")
	}, "1379"},
	{"notes", "Notes:", func(t *testing.T) tea.Model { return press(editingBuilder(t), tea.KeyTab, 2) }, longText},
}

// HEV-471: the fields kept their full width beside their label in a narrower
// terminal, which then cut off the end of the text, where the next letter goes.
func TestBuilderShowsTypedTextInNarrowTerminals(t *testing.T) {
	for _, field := range textFields {
		for _, width := range []int{1, 2, 3, 4, 5, 6, 10, 15, 16, 17, 18, 20, 25, 26, 40, 45, 48, 49, 50, 51, 80} {
			// Two letters need two columns and one more for the cursor.
			want := field.text[len(field.text)-2:]
			if width < 3 {
				want = want[1:]
			}
			size := tea.WindowSizeMsg{Width: width, Height: 24}
			wide := tea.WindowSizeMsg{Width: 80, Height: 24}

			t.Run(fmt.Sprintf("%s typed at %d columns", field.name, width), func(t *testing.T) {
				m, _ := field.open(t).Update(size)
				assert.Contains(t, onScreen(typeText(m, field.text), width), want)
			})
			t.Run(fmt.Sprintf("%s resized to %d columns", field.name, width), func(t *testing.T) {
				m, _ := field.open(t).Update(wide)
				m, _ = typeText(m, field.text).Update(size)
				assert.Contains(t, onScreen(m, width), want)
			})
		}
	}
}

// A terminal too narrow for a label and its field side by side shows both, and
// one narrower than the label shows it on more lines (HEV-499).
func TestBuilderShowsFieldLabelsInNarrowTerminals(t *testing.T) {
	for _, field := range textFields {
		for _, width := range []int{1, 5, 6, 10, 14, 15, 20, 30, 80} {
			t.Run(fmt.Sprintf("%s at %d columns", field.name, width), func(t *testing.T) {
				m, _ := field.open(t).Update(tea.WindowSizeMsg{Width: width, Height: 24})
				shown := unwrapped(onScreen(typeText(m, field.text), width))
				assert.Contains(t, shown, unwrapped(field.label))
			})
		}
	}
}

// The size arrives once, at the start: a field opened later must have it too.
func TestBuilderFitsFieldsOfScreensOpenedAfterTheSize(t *testing.T) {
	m, _ := newBuilder("Squat").Update(tea.WindowSizeMsg{Width: 20, Height: 24})
	m = typeText(press(typeText(m, "Legs"), tea.KeyEnter, 1), "a")
	assert.Contains(t, onScreen(typeText(m, longText), 20), "QZ", "search")

	m = typeText(press(m, tea.KeyEsc, 1), "a")
	m = press(m, tea.KeyEnter, 2) // add the exercise, then edit it
	m = typeText(press(m, tea.KeyTab, 2), longText)
	assert.Contains(t, onScreen(m, 20), "QZ", "notes")
}

// A terminal with no size reports 0 columns, and Bubble Tea does not cut its
// lines, so a field keeps its full width beside its label.
func TestBuilderKeepsFieldWidthWithoutATerminalSize(t *testing.T) {
	m, _ := newBuilder("Squat").Update(tea.WindowSizeMsg{})
	assert.Contains(t, typeText(m, longText[:40]).View(), "Title: > "+longText[:40])
}

// onScreen is what a terminal of this width shows: Bubble Tea cuts each line
// off at the last column.
func onScreen(m tea.Model, width int) string {
	return lipgloss.NewStyle().MaxWidth(width).Render(m.View())
}

// HEV-514: both lists were 4 columns narrower than the terminal, so a very
// narrow one cut the exercise names to nothing, although it had room for them.
// The list keeps 2 columns to indent the rows that are not selected.
func TestBuilderShowsExerciseNamesInVeryNarrowTerminals(t *testing.T) {
	adding := func(m tea.Model) tea.Model {
		return typeText(press(typeText(m, "Legs"), tea.KeyEnter, 1), "a")
	}
	screens := []struct {
		name string
		open func(t *testing.T) tea.Model
		want map[int][]string // the names on screen at each width
	}{
		{"add exercise", func(*testing.T) tea.Model { return adding(newBuilder("Squat", "Lunge")) },
			map[int][]string{
				6: {"Squ…", "  Lun…"},
				7: {"Squat", "  Lunge"},
				9: {"Squat", "  Lunge"},
			}},
		{"exercise list", func(t *testing.T) tea.Model {
			return press(builderWithExercises(t, "Squat", "Lunge"), tea.KeyUp, 2)
		}, map[int][]string{
			7:  {"1. S…", "  2. L…"},
			9:  {"1. Squ…", "  2. Lun…"},
			10: {"1. Squat", "  2. Lunge"},
		}},
	}
	for _, screen := range screens {
		for width, names := range screen.want {
			t.Run(fmt.Sprintf("%s at %d columns", screen.name, width), func(t *testing.T) {
				m := resized(screen.open(t), tea.WindowSizeMsg{Width: width, Height: 60})
				shown := onScreen(m, width)
				for _, name := range names {
					assert.Contains(t, shown, name)
				}
			})
		}
	}
}

// HEV-543: a terminal with no size reports 0 columns and 0 rows. The lists took
// that as their size and drew no exercise, although Bubble Tea does not cut such a
// screen: they must look as they do before any size arrives.
func TestBuilderShowsExercisesWithoutATerminalSize(t *testing.T) {
	titles := []string{"Squat", "Lunge"}
	adding := func(m tea.Model) tea.Model {
		return typeText(press(typeText(m, "Legs"), tea.KeyEnter, 1), "a")
	}
	// Each opens its screen in a builder that has been told these sizes.
	screens := map[string]func(sizes ...tea.WindowSizeMsg) tea.Model{
		"add exercise": func(sizes ...tea.WindowSizeMsg) tea.Model {
			m := newBuilder(titles...)
			for _, size := range sizes {
				m = resized(m, size)
			}
			return adding(m)
		},
		"exercise list": func(sizes ...tea.WindowSizeMsg) tea.Model {
			m := newBuilder(titles...)
			for _, size := range sizes {
				m = resized(m, size)
			}
			m = press(adding(m), tea.KeyEnter, 1)
			return press(press(typeText(m, "a"), tea.KeyDown, 1), tea.KeyEnter, 1)
		},
	}
	for name, open := range screens {
		t.Run(name, func(t *testing.T) {
			before := open().View()
			for _, title := range titles {
				assert.Contains(t, before, title)
			}
			assert.Equal(t, before, open(tea.WindowSizeMsg{}).View())
			assert.Equal(t, before, open(tea.WindowSizeMsg{Width: 80, Height: 24}, tea.WindowSizeMsg{}).View(),
				"after a size was known")
		})
	}
}

// addingExercise opens the add-exercise screen of a builder on its title screen.
func addingExercise(m tea.Model) tea.Model {
	return typeText(press(typeText(m, "Legs"), tea.KeyEnter, 1), "a")
}

// HEV-547: with as many pages as the terminal has columns, or one fewer, the row
// of page dots was wider than the terminal, which cut off the dot of the last page.
func TestBuilderShowsThePageOfTheLastExercise(t *testing.T) {
	const width = 20
	screens := map[string]func(t *testing.T, titles []string) tea.Model{
		"add exercise": func(_ *testing.T, titles []string) tea.Model {
			return addingExercise(newBuilder(titles...))
		},
		"exercise list": func(t *testing.T, titles []string) tea.Model {
			return builderWithExercises(t, titles...)
		},
	}
	for name, open := range screens {
		for pages := width - 5; pages <= width+2; pages++ {
			t.Run(fmt.Sprintf("%s with %d pages", name, pages), func(t *testing.T) {
				// The page dots show in a terminal with room for a few exercises.
				size := tea.WindowSizeMsg{Width: width, Height: 24}
				squats := func(total int) []string {
					titles := make([]string, total)
					for i := range titles {
						titles[i] = fmt.Sprintf("Squat %d", i+1)
					}
					return titles
				}
				perPage := strings.Count(resized(open(t, squats(30)), size).View(), "Squat ")
				total := pages * perPage
				m := press(open(t, squats(total)), tea.KeyDown, total)
				shown := onScreen(resized(m, size), width)

				number := fmt.Sprintf("%d/%d", pages, pages)
				assert.Contains(t, []string{strings.Repeat("•", pages), number}, pageMark(shown), shown)
			})
		}
	}
}

// pageMark returns what a screen shows below a list to tell the page: a dot for
// each page, or the numbers of the page and of all pages.
func pageMark(shown string) string {
	mark := ""
	for _, line := range strings.Split(shown, "\n") {
		if line = strings.TrimSpace(line); line != "" && strings.Trim(line, "•/0123456789") == "" {
			mark = line // the last one: an exercise without details shows a lone dot
		}
	}
	return mark
}

// HEV-547, HEV-549: a list title wider than the terminal lost the "…" that says it
// is cut.
func TestBuilderMarksACutListTitle(t *testing.T) {
	for width := 10; width <= 16; width++ {
		t.Run(fmt.Sprintf("%d columns", width), func(t *testing.T) {
			m := resized(addingExercise(newBuilder("Squat")), tea.WindowSizeMsg{Width: width, Height: 60})
			assert.Regexp(t, `(?m)^  Se[A-Za-z ]*… *$`, onScreen(m, width))
		})
	}
}
