package routine

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"

	"github.com/obay/hevycli/internal/api"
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
	builder := builderWithExercises(t, manyTitles...) // once: adding them takes most of the time
	for _, screen := range shortScreens {
		for height := screen.from; height <= 24; height++ {
			t.Run(fmt.Sprintf("%s at %d rows", screen.name, height), func(t *testing.T) {
				size := tea.WindowSizeMsg{Width: 80, Height: height}
				m := screen.open(resized(builder, size))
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

// bareScreens opens each screen of the builder, with the texts that must show in
// an 80-column terminal of at least that many rows, however few rows it has.
var bareScreens = []struct {
	name string
	open func(t *testing.T) tea.Model
	want map[int][]string
}{
	{"title", func(*testing.T) tea.Model {
		return typeText(newBuilder("Squat"), "Legs")
	}, map[int][]string{1: {"> Legs"}, 2: {"enter continue"}, 3: {"Create Routine"}}},
	{"empty exercise list", func(*testing.T) tea.Model {
		return press(typeText(newBuilder("Squat"), "Legs"), tea.KeyEnter, 1)
	}, map[int][]string{1: {"Press 'a' to add"}, 2: {"[esc] back"}, 3: {"Title: Legs"}, 4: {"Create Routine"}}},
	{"exercise list", func(t *testing.T) tea.Model {
		m := press(builderWithExercises(t, manyTitles...), tea.KeyUp, len(manyTitles))
		return press(m, tea.KeyDown, 2)
	}, map[int][]string{1: {"3. Exercise C"}, 4: {"[s] save", "[K/J] move"}, 6: {"Title: Push"}, 7: {"Create Routine"}}},
	{"add exercise", func(t *testing.T) tea.Model {
		return press(typeText(builderWithExercises(t, manyTitles...), "ae"), tea.KeyDown, 2)
	}, map[int][]string{1: {"Exercise C"}, 2: {"Search: > e"}, 3: {"enter select"}, 6: {"Create Routine"}}},
	{"add exercise without a match", func(t *testing.T) tea.Model {
		return typeText(builderWithExercises(t, manyTitles...), "axyz")
	}, map[int][]string{1: {"Search: > xyz"}, 3: {"esc cancel"}}},
	{"add exercise while loading", func(*testing.T) tea.Model {
		return typeText(press(typeText(NewBuilderModel(api.NewClient("k")), "Legs"), tea.KeyEnter, 1), "axyz")
	}, map[int][]string{1: {"Search: > xyz"}, 2: {"Loading exercises"}, 3: {"esc cancel"}}},
	{"edit sets", func(t *testing.T) tea.Model {
		return retype(press(builderWithExercises(t, "Squat"), tea.KeyEnter, 1), "17")
	}, map[int][]string{1: {"Sets: > 17"}, 3: {"Rest (seconds): ", "Notes: "}, 4: {"enter save"}, 5: {"Squat"}}},
	{"edit notes", func(t *testing.T) tea.Model {
		m := press(builderWithExercises(t, "Squat"), tea.KeyEnter, 1)
		return typeText(press(m, tea.KeyTab, 2), "slow")
	}, map[int][]string{1: {"Notes: > slow"}, 3: {"Sets: ", "Rest (seconds): "}}},
	{"refused edit", func(t *testing.T) tea.Model {
		m := press(builderWithExercises(t, "Squat"), tea.KeyEnter, 1)
		return press(retype(m, "0"), tea.KeyEnter, 1)
	}, map[int][]string{1: {"Sets: > 0"}, 2: {"Error: sets must be"}, 5: {"enter save"}}},
	{"confirm", func(t *testing.T) tea.Model {
		return press(typeText(builderWithExercises(t, manyTitles...), "s"), tea.KeyDown, 2)
	}, map[int][]string{1: {"Save Routine?"}, 2: {"3. Exercise C"}, 3: {"enter confirm"}, 4: {"↓ more"}, 5: {"Title: Push"}, 6: {"Create Routine"}}},
	{"failed save", func(t *testing.T) tea.Model {
		m, _ := typeText(builderWithExercises(t, manyTitles...), "s").Update(errMsg{err: errors.New("no network")})
		return m
	}, map[int][]string{1: {"Save Routine?"}, 2: {"Error: no network"}, 3: {"1. Exercise A"}, 4: {"enter confirm"}}},
	{"saving", func(t *testing.T) tea.Model {
		return press(typeText(builderWithExercises(t, "Squat"), "s"), tea.KeyEnter, 1)
	}, map[int][]string{1: {"Loading..."}, 2: {"Create Routine"}}},
}

// HEV-529: without blank lines the texts still needed up to 8 rows. In a shorter
// terminal Bubble Tea dropped the top lines of the screen, such as the search box.
func TestBuilderKeepsWhatMattersMostInVeryShortTerminals(t *testing.T) {
	for _, screen := range bareScreens {
		open := screen.open(t)
		for height := 1; height <= 12; height++ {
			t.Run(fmt.Sprintf("%s at %d rows", screen.name, height), func(t *testing.T) {
				view := resized(open, tea.WindowSizeMsg{Width: 80, Height: height}).View()
				assert.LessOrEqual(t, lipgloss.Height(view), height, "rows of the screen:\n%s", view)
				for from, texts := range screen.want {
					for _, text := range texts {
						if height >= from {
							assert.Contains(t, view, text)
						}
					}
				}
			})
		}
	}
}

// Wrapped texts, a long error and labels above their fields need more rows, but
// the screen must fit all the same.
func TestBuilderFitsEveryTerminalSize(t *testing.T) {
	longError := errMsg{err: errors.New(strings.Repeat("failed to reach the server ", 10))}
	for _, screen := range append(bareScreens, struct {
		name string
		open func(t *testing.T) tea.Model
		want map[int][]string
	}{name: "long title", open: func(t *testing.T) tea.Model {
		return withSquat(tea.WindowSizeMsg{Width: 80, Height: 24})
	}}) {
		t.Run(screen.name, func(t *testing.T) {
			t.Parallel()
			open := screen.open(t)
			failed, _ := open.Update(longError)
			for _, width := range []int{1, 5, 10, 14, 20, 40, 80} {
				for height := 1; height <= 30; height++ {
					size := tea.WindowSizeMsg{Width: width, Height: height}
					assert.LessOrEqual(t, lipgloss.Height(resized(open, size).View()), height, "at %dx%d", width, height)
					view := resized(failed, size).View()
					assert.LessOrEqual(t, lipgloss.Height(view), height, "with an error at %dx%d", width, height)
					if height > 1 && width >= 10 {
						assert.Contains(t, view, "Error:", "at %dx%d", width, height)
					}
				}
			}
		})
	}
}

// Without room for the scroll marker, the keys still reach every exercise.
func TestBuilderScrollsTheConfirmScreenInAVeryShortTerminal(t *testing.T) {
	m := typeText(resized(builderWithExercises(t, manyTitles...), tea.WindowSizeMsg{Width: 80, Height: 2}), "s")
	for i, title := range manyTitles {
		assert.LessOrEqual(t, lipgloss.Height(m.View()), 2, "rows of the screen")
		assert.Contains(t, m.View(), fmt.Sprintf("%d. %s", i+1, title))
		m = press(m, tea.KeyDown, 1)
	}
	assert.Contains(t, press(m, tea.KeyUp, 1).View(), "29. ")
}

// HEV-533: the blank lines came back as soon as they fitted, in rows that had
// shown exercises: the confirm screen went from 6 exercises to 1 at 13 rows.
// HEV-562: so did the help line and the line below each exercise: the exercise
// list went from 2 exercises to 1 at 3 and at 5 rows, and from 8 to 1 at 9 rows
// in a terminal of 14 columns.
func TestBuilderShowsNoFewerExercisesInATallerTerminal(t *testing.T) {
	screens := []struct {
		name string
		open func(m tea.Model) tea.Model
	}{
		{"exercise list", func(m tea.Model) tea.Model { return press(m, tea.KeyUp, len(manyTitles)) }},
		{"add exercise", func(m tea.Model) tea.Model { return typeText(m, "a") }},
		{"confirm", func(m tea.Model) tea.Model { return typeText(m, "s") }},
		{"failed save", func(m tea.Model) tea.Model {
			m, _ = typeText(m, "s").Update(errMsg{err: errors.New("no network")})
			return m
		}},
	}
	// Short enough to show in one piece in the narrowest of the terminals.
	titles := make([]string, 30)
	for i := range titles {
		titles[i] = fmt.Sprintf("Row%d", i+1)
	}
	for _, screen := range screens {
		for _, total := range []int{1, 2, 3, 5, 8, 30} {
			for _, width := range []int{14, 20, 80} {
				t.Run(fmt.Sprintf("%s with %d exercises at %d columns", screen.name, total, width), func(t *testing.T) {
					t.Parallel()
					m := screen.open(builderWithExercises(t, titles[:total]...))
					before := 0
					for height := 1; height <= 60; height++ {
						view := resized(m, tea.WindowSizeMsg{Width: width, Height: height}).View()
						shown := strings.Count(view, "Row")
						assert.GreaterOrEqual(t, shown, before, "exercises at %d rows:\n%s", height, view)
						assert.LessOrEqual(t, lipgloss.Height(view), height, "rows of the screen")
						before = shown
					}
					assert.Positive(t, before, "exercises at 60 rows")
				})
			}
		}
	}
}

// HEV-601: the last page of a list held only the exercises left over from the pages
// before it, so with one more exercise on each page it could show fewer.
func TestBuilderShowsNoFewerExercisesOnTheLastPageInATallerTerminal(t *testing.T) {
	screens := []struct {
		name string
		open func(m tea.Model, total int) tea.Model
	}{
		{"exercise list", func(m tea.Model, total int) tea.Model { return press(m, tea.KeyDown, total) }},
		{"add exercise", func(m tea.Model, total int) tea.Model {
			return press(typeText(m, "a"), tea.KeyDown, total)
		}},
	}
	for _, screen := range screens {
		for _, total := range []int{3, 4, 5, 8, 30} {
			titles := make([]string, total)
			for i := range titles {
				titles[i] = fmt.Sprintf("Row%02d", i+1)
			}
			for _, width := range []int{14, 20, 80} {
				t.Run(fmt.Sprintf("%s with %d exercises at %d columns", screen.name, total, width), func(t *testing.T) {
					t.Parallel()
					m := screen.open(builderWithExercises(t, titles...), total)
					before := 0
					for height := 1; height <= 60; height++ {
						view := resized(m, tea.WindowSizeMsg{Width: width, Height: height}).View()
						shown := regexp.MustCompile(`Row\d+`).FindAllString(view, -1)
						assert.GreaterOrEqual(t, len(shown), before, "exercises at %d rows:\n%s", height, view)
						assert.Equal(t, titles[total-len(shown):], shown, "the last exercises, in order, at %d rows", height)
						assert.Regexp(t, fmt.Sprintf(`(?m)^(\d+\. )?Row%02d`, total), view, "the selected exercise, not indented, at %d rows", height)
						assert.LessOrEqual(t, lipgloss.Height(view), height, "rows of the screen")
						if strings.Contains(view, " items") {
							assert.Contains(t, view, fmt.Sprintf(" %d items", total))
						}
						before = len(shown)
					}
				})
			}
		}
	}
}

// HEV-533: the confirm screen kept a row for the scroll marker, and hid the last
// exercise behind it, when all exercises fitted without a marker.
func TestBuilderConfirmScreenShowsAllExercisesThatFitWithoutAMarker(t *testing.T) {
	for total := 2; total <= 7; total++ {
		t.Run(fmt.Sprintf("%d exercises", total), func(t *testing.T) {
			// The other texts take 5 rows without blank lines.
			m := confirmingBuilder(t, total, 80, total+5)
			assertConfirmScreenFits(t, m, total, total+5)
			assert.Equal(t, total, exerciseLines(m), "exercises:\n%s", m.View())
			assert.NotContains(t, m.View(), "more")
			assert.NotContains(t, m.View(), "scroll")

			// With one row less they do not all fit. Below 7 rows there is no room
			// for the number of exercises either.
			if total > 2 {
				m = confirmingBuilder(t, total, 80, total+4)
				assertConfirmScreenFits(t, m, total, total+4)
				assert.Contains(t, m.View(), "↓ more")
			}
		})
	}
}

// HEV-561: the exercise list was 10 rows high in every terminal, which is room for
// 2 exercises.
func TestBuilderExerciseListUsesTheRowsOfATallTerminal(t *testing.T) {
	for _, height := range []int{24, 40, 60} {
		t.Run(fmt.Sprintf("%d rows", height), func(t *testing.T) {
			m := press(builderWithExercises(t, manyTitles...), tea.KeyUp, len(manyTitles))
			m = resized(m, tea.WindowSizeMsg{Width: 80, Height: height})
			// The other texts take at most 12 rows, and an exercise takes 3.
			assert.GreaterOrEqual(t, exerciseLines(m), (height-12)/3, "exercises:\n%s", m.View())

			for i, title := range manyTitles {
				assert.LessOrEqual(t, lipgloss.Height(m.View()), height, "rows of the screen")
				assert.Contains(t, m.View(), fmt.Sprintf("%d. %s", i+1, title), "the selected exercise")
				m = press(m, tea.KeyDown, 1)
			}
		})
	}
}

// The list is only as high as its exercises need, so that the help line stays near
// them and not at the bottom of a tall terminal.
func TestBuilderExerciseListIsNoHigherThanItsExercisesNeed(t *testing.T) {
	for _, total := range []int{1, 2, 3, 5, 8, 30} {
		t.Run(fmt.Sprintf("%d exercises", total), func(t *testing.T) {
			m := builderWithExercises(t, manyTitles[:total]...)
			view := resized(m, tea.WindowSizeMsg{Width: 80, Height: 120}).View()
			assert.Equal(t, total, strings.Count(view, ". Exercise "), "exercises:\n%s", view)
			assert.NotContains(t, view, "••", "page dots")
			assert.LessOrEqual(t, lipgloss.Height(view), 3*max(total, 2)+12, "rows of the screen:\n%s", view)
			assert.Equal(t, view, resized(m, tea.WindowSizeMsg{Width: 80, Height: 200}).View())
		})
	}
}

// HEV-598: to find what fits, the builder wrapped every text and prepared its list
// again at each step, so a screen of a short terminal took up to 45 times the work
// of the same screen without a height to fit. It counts allocations, because time
// depends on the machine.
func TestBuilderFitsItsScreensWithLittleWork(t *testing.T) {
	list := builderWithExercises(t, manyTitles...)
	confirm := typeText(list, "s")
	failed, _ := confirm.Update(errMsg{err: errors.New("no network")})
	for _, screen := range []struct {
		name string
		m    tea.Model
		most float64 // times the work of the same screen without a height
	}{{"exercise list", list, 28}, {"confirm", confirm, 16}, {"failed save", failed, 16}} {
		for _, width := range []int{14, 20} {
			t.Run(fmt.Sprintf("%s at %d columns", screen.name, width), func(t *testing.T) {
				work := func(height int) float64 {
					sized := resized(screen.m, tea.WindowSizeMsg{Width: width, Height: height})
					return testing.AllocsPerRun(1, func() { _ = sized.View() })
				}
				whole := work(0)
				for height := 1; height <= 30; height++ {
					assert.LessOrEqual(t, work(height), screen.most*whole, "allocations at %d rows, %v without a height", height, whole)
				}
			})
		}
	}
}
