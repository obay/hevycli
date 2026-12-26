package prompt

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-122: a prompt must draw and take an answer at any terminal size. A
// scripted pseudo-terminal that has no size reports 0 columns and 0 rows.
func TestPromptsWorkInTinyTerminals(t *testing.T) {
	options := []SelectOption{{ID: "1", Title: "Legs"}, {ID: "2", Title: "Pull day"}}

	for width := range 25 {
		for _, height := range []int{0, 1, 24} {
			size := tea.WindowSizeMsg{Width: width, Height: height}
			t.Run(fmt.Sprintf("%dx%d", width, height), func(t *testing.T) {
				t.Run("text", func(t *testing.T) {
					m := answer(t, newTextInputModel("Date format", "2006-01-02", "enter save"), size, "02 Jan 2006")
					assert.Equal(t, "02 Jan 2006", m.(textInputModel).value)
				})
				t.Run("select", func(t *testing.T) {
					m := answer(t, newSelectModel("Units", options, "enter select"), size, "")
					require.NotNil(t, m.(selectModel).selected)
					assert.Equal(t, "1", m.(selectModel).selected.ID)
				})
				t.Run("search", func(t *testing.T) {
					loaded, _ := newSearchSelectModel(SearchSelectConfig{Placeholder: "Type to search"}).
						Update(optionsLoadedMsg{options: options})
					m := answer(t, loaded, size, "pull")
					require.NotNil(t, m.(searchSelectModel).selected)
					assert.Equal(t, "2", m.(searchSelectModel).selected.ID)
				})
			})
		}
	}
}

// answer sizes the prompt, types text and presses Enter, drawing it after each
// step as the terminal would.
func answer(t *testing.T, m tea.Model, size tea.WindowSizeMsg, text string) tea.Model {
	t.Helper()
	msgs := []tea.Msg{size}
	for _, r := range text {
		msgs = append(msgs, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	msgs = append(msgs, tea.KeyMsg{Type: tea.KeyEnter})
	for _, msg := range msgs {
		m, _ = m.Update(msg)
		require.NotPanics(t, func() { _ = m.View() }, "drawing after %v", msg)
	}
	return m
}

// HEV-452: the end of the typed text, where the next letter goes, must be
// visible at any terminal width. The border, padding and "> " took the first
// five columns, so a terminal of five columns or fewer showed none of it.
func TestTextInputShowsTypedTextInNarrowTerminals(t *testing.T) {
	for width := 1; width < 25; width++ {
		// Two letters need two columns and one more for the cursor.
		want := "79"
		if width < 3 {
			want = "9"
		}
		size := tea.WindowSizeMsg{Width: width, Height: 24}

		t.Run(fmt.Sprintf("typed at %d columns", width), func(t *testing.T) {
			m := answer(t, newTextInputModel("Date format", "2006-01-02", "enter save"), size, "13579")
			assert.Contains(t, onScreen(m, width), want)
		})
		t.Run(fmt.Sprintf("resized to %d columns", width), func(t *testing.T) {
			wide := tea.WindowSizeMsg{Width: 80, Height: 24}
			m := answer(t, newTextInputModel("Date format", "2006-01-02", "enter save"), wide, "13579")
			m, _ = m.Update(size)
			assert.Contains(t, onScreen(m, width), want)
		})
	}
}

// The box goes away only where there is no room for it, and comes back when
// the terminal is made wider.
func TestTextInputKeepsItsBoxWhereItFits(t *testing.T) {
	var m tea.Model = newTextInputModel("Date format", "2006-01-02", "enter save")
	for _, width := range []int{80, 5, 20} {
		m, _ = m.Update(tea.WindowSizeMsg{Width: width, Height: 24})
		if width == 5 {
			assert.NotContains(t, m.View(), "╭")
			continue
		}
		assert.Contains(t, m.View(), "╭", "%d columns", width)
		assert.Contains(t, m.View(), "> ", "%d columns", width)
	}
}

// onScreen is what a terminal of this width shows: Bubble Tea cuts each line
// off at the last column.
func onScreen(m tea.Model, width int) string {
	return lipgloss.NewStyle().MaxWidth(width).Render(m.View())
}

// longSearch fills the search box: no other text on the screen contains its
// last letters.
const longSearch = "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrst13579"

// HEV-461: the search box kept its 50 columns in a narrower terminal, which
// then cut off the end of a long search, where the next letter goes.
func TestSearchSelectShowsTypedTextInNarrowTerminals(t *testing.T) {
	for _, width := range []int{1, 2, 3, 4, 5, 6, 10, 20, 40, 50, 52, 53, 54, 80} {
		// Two letters need two columns and one more for the cursor.
		want := "79"
		if width < 3 {
			want = "9"
		}
		size := tea.WindowSizeMsg{Width: width, Height: 24}
		wide := tea.WindowSizeMsg{Width: 80, Height: 24}

		t.Run(fmt.Sprintf("typed at %d columns", width), func(t *testing.T) {
			m := answer(t, newSearchSelectModel(SearchSelectConfig{Title: "Exercise"}), size, longSearch)
			assert.Contains(t, onScreen(m, width), want)
		})
		t.Run(fmt.Sprintf("resized to %d columns", width), func(t *testing.T) {
			m := answer(t, newSearchSelectModel(SearchSelectConfig{Title: "Exercise"}), wide, longSearch)
			m, _ = m.Update(size)
			assert.Contains(t, onScreen(m, width), want)
		})
		t.Run(fmt.Sprintf("resized to %d columns with the cursor inside the text", width), func(t *testing.T) {
			m := answer(t, newSearchSelectModel(SearchSelectConfig{Title: "Exercise"}), wide, longSearch)
			for range 3 {
				m, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
			}
			m, _ = m.Update(size)
			assert.Contains(t, onScreen(m, width), "5", "the letter under the cursor")
		})
	}
}

// A terminal with no size reports 0 columns, and Bubble Tea does not cut its
// lines, so the search box keeps its full width.
func TestSearchSelectKeepsItsWidthWithoutATerminalSize(t *testing.T) {
	m := answer(t, newSearchSelectModel(SearchSelectConfig{Title: "Exercise"}), tea.WindowSizeMsg{}, longSearch[:50])
	assert.Contains(t, m.View(), "> "+longSearch[:50])
}

// HEV-542: the option rows were 4 columns narrower than the terminal, so a very
// narrow one cut the names to nothing, although it had room for them. A name that
// does not fit ends in "…". The search list and the open filter box indent rows by
// 2 columns.
func TestSelectShowsOptionNamesInVeryNarrowTerminals(t *testing.T) {
	options := []SelectOption{{ID: "1", Title: "Squat"}, {ID: "2", Title: "Lunge"}}
	screens := []struct {
		name string
		open func() tea.Model
		want map[int][]string // the names on screen at each width
	}{
		{"select", func() tea.Model { return newSelectModel("Exercise", options, "enter select") },
			map[int][]string{
				3: {"Sq…", "Lu…"},
				4: {"Squ…", "Lun…"},
				5: {"Squat", "Lunge"},
				8: {"Squat", "Lunge"},
			}},
		{"select with the filter box open", func() tea.Model {
			m, _ := newSelectModel("Exercise", options, "enter select").Update(typed("/"))
			return m
		}, map[int][]string{
			5: {"Sq…", "Lu…"},
			6: {"Squ…", "Lun…"},
			7: {"Squat", "Lunge"},
		}},
		{"search", func() tea.Model {
			m, _ := newSearchSelectModel(SearchSelectConfig{Title: "Exercise"}).Update(optionsLoadedMsg{options: options})
			return m
		}, map[int][]string{
			5: {"Sq…", "  Lu…"},
			6: {"Squ…", "  Lun…"},
			7: {"Squat", "  Lunge"},
			9: {"Squat", "  Lunge"},
		}},
	}
	for _, screen := range screens {
		for width, names := range screen.want {
			t.Run(fmt.Sprintf("%s at %d columns", screen.name, width), func(t *testing.T) {
				m, _ := screen.open().Update(tea.WindowSizeMsg{Width: width, Height: 40})
				shown := onScreen(m, width)
				for _, name := range names {
					assert.Contains(t, shown, name)
				}
			})
		}
	}
}

// Wider rows must not push the rest of the list over the edge: Bubble Tea would
// cut the list's title and its key help without the "…" that says so.
func TestSelectMarksCutTitleAndHelpInNarrowTerminals(t *testing.T) {
	m, _ := newSelectModel("Exercise", []SelectOption{{ID: "1", Title: "Squat"}}, "enter select").
		Update(tea.WindowSizeMsg{Width: 9, Height: 40})
	assert.Contains(t, onScreen(m, 9), "Exe…")

	m, _ = m.Update(tea.WindowSizeMsg{Width: 30, Height: 40})
	assert.Contains(t, onScreen(m, 30), "↓/j down …")
}

// HEV-543: a terminal with no size reports 0 columns and 0 rows. The lists took
// that as their size and drew no option, although Bubble Tea does not cut such a
// screen: they must look as they do before any size arrives.
func TestSelectShowsOptionsWithoutATerminalSize(t *testing.T) {
	options := []SelectOption{{ID: "1", Title: "Squat"}, {ID: "2", Title: "Lunge"}, {ID: "3", Title: "Row"}}
	// The rest of each line is blank, and its width does not matter.
	shown := func(m tea.Model) string {
		lines := strings.Split(m.View(), "\n")
		for i, line := range lines {
			lines[i] = strings.TrimRight(line, " ")
		}
		return strings.Join(lines, "\n")
	}
	screens := map[string]func() tea.Model{
		"select": func() tea.Model { return newSelectModel("Exercise", options, "enter select") },
		"select with the filter box open": func() tea.Model {
			m, _ := newSelectModel("Exercise", options, "enter select").Update(typed("/"))
			return m
		},
		"search": func() tea.Model {
			m, _ := newSearchSelectModel(SearchSelectConfig{Title: "Exercise"}).Update(optionsLoadedMsg{options: options})
			return m
		},
	}
	for name, open := range screens {
		t.Run(name, func(t *testing.T) {
			before := shown(open())
			for _, option := range options[:2] { // the select list has the third on its next page
				assert.Contains(t, before, option.Title)
			}

			m, _ := open().Update(tea.WindowSizeMsg{})
			assert.Equal(t, before, shown(m))

			m, _ = open().Update(tea.WindowSizeMsg{Width: 80, Height: 24})
			m, _ = m.Update(tea.WindowSizeMsg{})
			assert.Equal(t, before, shown(m), "after a size was known")
		})
	}
}
