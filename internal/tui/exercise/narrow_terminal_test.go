package exercise

import (
	"errors"
	"fmt"
	"strings"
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

// HEV-548: the exercise rows were 4 columns narrower than the terminal, so a very
// narrow one cut the names to nothing, although it had room for them. A name that
// does not fit ends in "…". Rows are indented by 2 columns.
func TestSearchShowsExerciseNamesInVeryNarrowTerminals(t *testing.T) {
	exercises := []api.ExerciseTemplate{{ID: "T1", Title: "Squat"}, {ID: "T2", Title: "Lunge"}}
	screens := map[string]func() tea.Model{
		"search": func() tea.Model {
			m, _ := NewSearchModel(nil).Update(exercisesLoadedMsg{exercises: exercises})
			return m
		},
		"picker": func() tea.Model { return NewPickerModel(exercises, "back to workout") },
	}
	names := map[int][]string{
		5: {"Sq…", "  Lu…"},
		6: {"Squ…", "  Lun…"},
		7: {"Squat", "  Lunge"},
		9: {"Squat", "  Lunge"},
	}
	for name, open := range screens {
		for width, want := range names {
			// The lower terminal has no room for the list's title, and for one
			// exercise only.
			for height, want := range map[int][]string{40: want, 12: want[:1]} {
				t.Run(fmt.Sprintf("%s %dx%d", name, width, height), func(t *testing.T) {
					m, _ := open().Update(tea.WindowSizeMsg{Width: width, Height: height})
					shown := onScreen(m, width)
					for _, exercise := range want {
						assert.Contains(t, shown, exercise)
					}
				})
			}
		}
	}
}

// HEV-564: the heading, the number of exercises and the loading line were cut at the
// edge of a narrow terminal, with nothing to say so: "2 exercis" at 9 columns. A line
// that does not fit ends in "…", and one that does stays whole.
func TestSearchMarksCutLinesInNarrowTerminals(t *testing.T) {
	exercises := []api.ExerciseTemplate{{ID: "T1", Title: "Squat"}, {ID: "T2", Title: "Lunge"}}
	screens := []struct {
		name  string
		open  func() tea.Model
		lines []string
	}{
		{"loading", func() tea.Model { return NewSearchModel(nil) },
			[]string{"Exercise Search", "Loading exercises..."}},
		{"loaded", func() tea.Model {
			m, _ := NewSearchModel(nil).Update(exercisesLoadedMsg{exercises: exercises})
			return m
		}, []string{"Exercise Search", "2 exercises found"}},
		{"picker", func() tea.Model { return NewPickerModel(exercises, "back to workout") },
			[]string{"Exercise Search", "2 exercises found"}},
		{"load error", func() tea.Model {
			m, _ := NewSearchModel(nil).Update(errMsg{err: errors.New("no network")})
			return m
		}, []string{"Exercise Search"}},
	}
	for _, screen := range screens {
		for width := range 25 { // 0 columns: a terminal with no size, which cuts nothing
			t.Run(fmt.Sprintf("%s at %d columns", screen.name, width), func(t *testing.T) {
				assertMarksCutLines(t, screen.open(), width, screen.lines)
			})
		}
	}
}

// HEV-593: the list's own "No items." line was cut at the edge of a very narrow
// terminal, with nothing to say so: "No item" at 7 columns.
func TestSearchMarksCutListLinesInNarrowTerminals(t *testing.T) {
	exercises := []api.ExerciseTemplate{{ID: "T1", Title: "Squat"}, {ID: "T2", Title: "Lunge"}}
	lines := []string{"No items."}
	for width := range 15 { // 0 columns: a terminal with no size, which cuts nothing
		t.Run(fmt.Sprintf("%d columns", width), func(t *testing.T) {
			wide := tea.WindowSizeMsg{Width: 80, Height: 40}
			m := typeSearch(NewPickerModel(exercises, "back to workout"), wide, "zzz")
			assertMarksCutLines(t, m, width, lines)

			m, _ = m.Update(tea.WindowSizeMsg{Width: 1, Height: 40})
			m, _ = m.Update(wide)
			assertMarksCutLines(t, m, 80, lines)
		})
	}
}

// HEV-614: the list's page marker was cut at the edge of a very narrow terminal, with
// nothing to say so: "1/6" of 65 pages at 5 columns. It gives up its indent before it is
// cut, and ends in "…" where it still does not fit.
func TestSearchMarksCutPageMarkerInNarrowTerminals(t *testing.T) {
	exercises := make([]api.ExerciseTemplate, 450)
	for i := range exercises {
		exercises[i] = api.ExerciseTemplate{ID: fmt.Sprint(i), Title: fmt.Sprintf("Lift %d", i)}
	}
	for width := range 15 {
		height := 40
		if width == 0 {
			height = 0 // a terminal with no size, which cuts nothing
		}
		for name, downs := range map[string]int{"first": 0, "last": len(exercises) - 1} {
			t.Run(fmt.Sprintf("%s page at %d columns", name, width), func(t *testing.T) {
				m, _ := NewPickerModel(exercises, "back to workout").Update(tea.WindowSizeMsg{Width: width, Height: height})
				for range downs {
					m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
				}

				pages := m.(SearchModel).list.Paginator
				marker := fmt.Sprintf("%d/%d", pages.Page+1, pages.TotalPages)
				want := "  " + marker
				if width > 0 && len(marker) > width {
					want = marker[:width-1] + "…"
				} else if width > 0 && len(want) > width {
					want = want[len(want)-width:]
				}
				shown := strings.Split(withoutLineEnds(m), "\n")
				assert.Contains(t, shown, want)
			})
		}
	}
}

// The page dots, which show where they fit, keep their indent.
func TestSearchIndentsPageDots(t *testing.T) {
	m, _ := NewPickerModel(manyExercises(), "back to workout").Update(tea.WindowSizeMsg{Width: 80, Height: 40})
	pages := m.(SearchModel).list.Paginator.TotalPages
	assert.Contains(t, strings.Split(withoutLineEnds(m), "\n"), "  "+strings.Repeat("•", pages))
}

// assertMarksCutLines checks that a terminal of this width shows each of the lines:
// whole where it fits, else cut with a "…" at the end.
func assertMarksCutLines(t *testing.T, m tea.Model, width int, lines []string) {
	t.Helper()
	m, _ = m.Update(tea.WindowSizeMsg{Width: width, Height: 40})

	var shown []string
	for _, line := range strings.Split(onScreen(m, width), "\n") {
		shown = append(shown, strings.TrimRight(line, " "))
	}
	for _, line := range lines {
		want := line
		if width > 0 && len(line) > width {
			want = line[:width-1] + "…"
		}
		assert.Contains(t, shown, want)
	}
}

// HEV-557: a terminal with no size reports 0 columns and 0 rows. The list and the
// table took that as their size and drew no exercise, although Bubble Tea does not
// cut such a screen: they must look as they do before any size arrives.
func TestExercisesShowWithoutATerminalSize(t *testing.T) {
	exercises := manyExercises()
	screens := map[string]func() tea.Model{
		"search": func() tea.Model {
			m, _ := NewSearchModel(nil).Update(exercisesLoadedMsg{exercises: exercises})
			return m
		},
		"picker": func() tea.Model { return NewPickerModel(exercises, "back to workout") },
		"table": func() tea.Model {
			m, _ := NewTableModel(nil).Update(tableExercisesLoadedMsg{exercises: exercises})
			return m
		},
	}
	for name, open := range screens {
		t.Run(name, func(t *testing.T) {
			before := withoutLineEnds(open())
			for _, exercise := range exercises[:3] {
				assert.Contains(t, before, exercise.Title)
			}

			m, _ := open().Update(tea.WindowSizeMsg{})
			assert.Equal(t, before, withoutLineEnds(m))

			m, _ = open().Update(tea.WindowSizeMsg{Width: 80, Height: 24})
			m, _ = m.Update(tea.WindowSizeMsg{})
			assert.Equal(t, before, withoutLineEnds(m), "after a size was known")
		})
	}
}

// withoutLineEnds is the screen without the spaces that fill its lines, whose
// number does not matter.
func withoutLineEnds(m tea.Model) string {
	lines := strings.Split(m.View(), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return strings.Join(lines, "\n")
}
