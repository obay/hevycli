package exercise

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-71: the exercise list table must let the user pick the last template, in
// the fewest requests the API allows.
func TestTableModelSelectsTemplateOnLastPage(t *testing.T) {
	client, pageSizes := newTemplateServer(t, 620)

	var m tea.Model = NewTableModel(client)
	m, _ = m.Update(m.Init()())
	assert.Contains(t, m.View(), "620 exercise(s)")

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnd})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	selected := m.(TableModel).GetResult().Selected
	require.NotNil(t, selected, "the last template is selectable")
	assert.Equal(t, "T620", selected.ID)
	assert.Equal(t, []int{100, 100, 100, 100, 100, 100, 100}, *pageSizes)
}

// HEV-137, HEV-163: titles are cut by visible characters, so a cut never leaves half an
// accented letter or emoji, and only titles over 38 columns are cut.
func TestTableModelCutsLongTitlesByCharacter(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  string
	}{
		{"accented, 39 characters", strings.Repeat("é", 39), strings.Repeat("é", 35) + "..."},
		{"emoji at the cut", strings.Repeat("a", 33) + "💪💪💪💪💪", strings.Repeat("a", 33) + "💪..."},
		{"flag at the cut", strings.Repeat("a", 34) + "🇨🇦🇨🇦🇨🇦", strings.Repeat("a", 34) + "..."},
		{"separate accents that fit", strings.Repeat("e\u0301", 38), strings.Repeat("e\u0301", 38)},
		{"double-width characters", strings.Repeat("腕", 38), strings.Repeat("腕", 17) + "..."},
		{"accented, 38 characters", strings.Repeat("é", 38), strings.Repeat("é", 38)},
		{"ASCII, 39 characters", strings.Repeat("a", 39), strings.Repeat("a", 35) + "..."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m tea.Model = NewTableModel(nil)
			m, _ = m.Update(tableExercisesLoadedMsg{exercises: []api.ExerciseTemplate{{ID: "T1", Title: tt.title}}})
			// The trailing space is the column's padding: nothing follows the title.
			assert.Contains(t, m.View(), " "+tt.want+" ")
		})
	}
}

// HEV-200: when the exercises cannot be loaded, leaving the table must report
// that error. Its API error decides the exit code, so it has to stay in the chain.
func TestRunTableReturnsLoadError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)
	client := api.NewClient("k", api.WithBaseURL(srv.URL))

	stdin, keys := io.Pipe()
	t.Cleanup(func() { _ = keys.Close() })
	terminal := &escOnError{keys: keys}

	result, err := RunTable(client, tea.WithInput(stdin), tea.WithOutput(terminal))

	assert.Nil(t, result.Selected)
	require.Error(t, err, "the load error is returned after esc")
	var apiErr *api.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, api.ExitAuthError, apiErr.ExitCode())
}

// HEV-91: text from the account must not reach the terminal as an escape
// sequence. The selected exercise itself keeps its stored text.
func TestTableModelReplacesControlCharacters(t *testing.T) {
	var m tea.Model = NewTableModel(nil)
	m, _ = m.Update(tableExercisesLoadedMsg{exercises: []api.ExerciseTemplate{hostileTemplate()}})

	assert.Contains(t, m.View(), "Leg [2Jday 31m end")
	assert.Contains(t, m.View(), "quads [1Aup")
	assert.Contains(t, m.View(), "bar bell")

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	selected := m.(TableModel).GetResult().Selected
	require.NotNil(t, selected)
	assert.Equal(t, hostileTemplate(), *selected)
}

// HEV-282: changing or clearing the search puts the cursor on the first match,
// on screen, so enter selects the row the user sees highlighted.
func TestTableModelSearchMovesCursorToFirstMatch(t *testing.T) {
	press := func(key tea.KeyType, times int) []tea.KeyMsg {
		keys := make([]tea.KeyMsg, times)
		for i := range keys {
			keys[i] = tea.KeyMsg{Type: key}
		}
		return keys
	}
	// search opens the search box, types the text and leaves the box.
	search := func(text string) []tea.KeyMsg {
		return []tea.KeyMsg{
			{Type: tea.KeyRunes, Runes: []rune("/")},
			{Type: tea.KeyRunes, Runes: []rune(text)},
			{Type: tea.KeyEnter},
		}
	}
	tests := []struct {
		name string
		keys [][]tea.KeyMsg
		want string
	}{
		{"one match", [][]tea.KeyMsg{press(tea.KeyDown, 5), search("Exercise 300")}, "Exercise 300"},
		{"several matches", [][]tea.KeyMsg{press(tea.KeyDown, 3), search("Exercise 30")}, "Exercise 30"},
		{"scrolled down before the search", [][]tea.KeyMsg{press(tea.KeyDown, 50), search("Exercise 3")}, "Exercise 3"},
		{"at the end before the search", [][]tea.KeyMsg{press(tea.KeyEnd, 1), search("Exercise 3")}, "Exercise 3"},
		{"search cleared", [][]tea.KeyMsg{search("Exercise 3"), press(tea.KeyDown, 50), press(tea.KeyEsc, 1)}, "Exercise 1"},
		{"search without a match cleared", [][]tea.KeyMsg{search("no such exercise"), press(tea.KeyEsc, 1)}, "Exercise 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exercises := make([]api.ExerciseTemplate, 620)
			for i := range exercises {
				exercises[i] = api.ExerciseTemplate{ID: fmt.Sprintf("T%d", i+1), Title: fmt.Sprintf("Exercise %d", i+1)}
			}
			var m tea.Model = NewTableModel(nil)
			m, _ = m.Update(tableExercisesLoadedMsg{exercises: exercises})
			for _, keys := range tt.keys {
				for _, key := range keys {
					m, _ = m.Update(key)
				}
			}

			var visible bool
			for _, line := range strings.Split(m.View(), "\n") {
				visible = visible || strings.HasPrefix(strings.TrimSpace(line), tt.want+" ")
			}
			assert.True(t, visible, "the first match is on screen:\n%s", m.View())

			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			selected := m.(TableModel).GetResult().Selected
			require.NotNil(t, selected, "enter selects an exercise")
			assert.Equal(t, tt.want, selected.Title)
		})
	}
}

// HEV-346: ctrl+c quits the table while the search box has focus. Text that the
// user types there, q and the letters "ctrl+c" included, only searches.
func TestTableModelCtrlCQuitsWhileSearching(t *testing.T) {
	text := func(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }
	ctrlC := tea.KeyMsg{Type: tea.KeyCtrlC}
	loaded := tableExercisesLoadedMsg{exercises: []api.ExerciseTemplate{{ID: "T1", Title: "Squat"}}}
	tests := []struct {
		name     string
		msgs     []tea.Msg
		wantQuit bool
	}{
		{"empty search box", []tea.Msg{loaded, text("/"), ctrlC}, true},
		{"text in the search box", []tea.Msg{loaded, text("/"), text("squat"), ctrlC}, true},
		{"exercises still loading", []tea.Msg{text("/"), ctrlC}, true},
		{"typing q", []tea.Msg{loaded, text("/"), text("q")}, false},
		{"text spelling ctrl+c", []tea.Msg{loaded, text("/"), text("ctrl+c")}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m tea.Model = NewTableModel(nil)
			var cmd tea.Cmd
			for _, msg := range tt.msgs {
				m, cmd = m.Update(msg)
			}

			if !tt.wantQuit {
				typed := tt.msgs[len(tt.msgs)-1].(tea.KeyMsg)
				assert.Contains(t, m.View(), "> "+string(typed.Runes), "the key types into the search box")
				assert.False(t, m.(TableModel).quitting)
				return
			}
			require.NotNil(t, cmd, "ctrl+c returns a command")
			assert.Equal(t, tea.Quit(), cmd())
			result := m.(TableModel).GetResult()
			assert.True(t, result.Cancelled)
			assert.Nil(t, result.Selected)
		})
	}
}

// HEV-368: several typed letters can arrive as one message, whose name then
// equals a key's. In the search box such text is typed, never obeyed.
func TestTableModelSearchTypesKeyNames(t *testing.T) {
	for _, text := range []string{"esc", "enter", "ctrl+c", "left", "backspace"} {
		t.Run(text, func(t *testing.T) {
			var m tea.Model = NewTableModel(nil)
			m, _ = m.Update(tableExercisesLoadedMsg{exercises: []api.ExerciseTemplate{{ID: "T1", Title: "Squat"}}})
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})

			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)})
			// Lands in the box only while the box still has focus.
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})

			assert.Equal(t, text+"x", m.(TableModel).textInput.Value())
			assert.Contains(t, m.View(), "0 exercise(s)", "the list is filtered by the typed text")
		})
	}
}

// HEV-369: the help line names the keys that work now. In the search box, q and /
// type, the arrows do nothing, and enter and esc only leave the box.
func TestTableModelHelpNamesWorkingKeys(t *testing.T) {
	const tableHelp = "↑/↓ navigate • enter select • / search • esc clear/quit • q quit"
	const searchHelp = "type to search • enter/esc back to table • ctrl+c quit"
	helpLine := func(m tea.Model) string {
		lines := strings.Split(strings.TrimSpace(m.View()), "\n")
		return strings.TrimSpace(lines[len(lines)-1])
	}

	for _, leave := range []tea.KeyType{tea.KeyEnter, tea.KeyEsc} {
		t.Run(leave.String(), func(t *testing.T) {
			var m tea.Model = NewTableModel(nil)
			m, _ = m.Update(tableExercisesLoadedMsg{exercises: []api.ExerciseTemplate{{ID: "T1", Title: "Squat"}}})
			assert.Equal(t, tableHelp, helpLine(m))

			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})
			assert.Equal(t, searchHelp, helpLine(m), "the search box is empty")
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("squat")})
			assert.Equal(t, searchHelp, helpLine(m), "the search box has text")

			m, _ = m.Update(tea.KeyMsg{Type: leave})
			assert.Equal(t, tableHelp, helpLine(m), "back in the table")
		})
	}
}

// HEV-404: without an exercise on screen, the arrows and enter do nothing, so the
// help line offers them only while the table has rows.
func TestTableModelHelpOffersRowKeysOnlyWithRows(t *testing.T) {
	text := func(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }
	enter := tea.KeyMsg{Type: tea.KeyEnter}
	esc := tea.KeyMsg{Type: tea.KeyEsc}
	loaded := tableExercisesLoadedMsg{exercises: []api.ExerciseTemplate{{ID: "T1", Title: "Squat"}}}
	const withRows = "↑/↓ navigate • enter select • / search • esc clear/quit • q quit"
	const withoutRows = "/ search • esc clear/quit • q quit"
	tests := []struct {
		name string
		msgs []tea.Msg
		want string
	}{
		{"loading", nil, withoutRows},
		{"load error", []tea.Msg{tableLoadErrorMsg{err: errors.New("no network")}}, withoutRows},
		{"account without exercises", []tea.Msg{tableExercisesLoadedMsg{}}, withoutRows},
		{"no match", []tea.Msg{loaded, text("/"), text("bench"), enter}, withoutRows},
		{"loaded", []tea.Msg{loaded}, withRows},
		{"search without a match cleared", []tea.Msg{loaded, text("/"), text("bench"), enter, esc}, withRows},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m tea.Model = NewTableModel(nil)
			for _, msg := range tt.msgs {
				m, _ = m.Update(msg)
			}

			lines := strings.Split(strings.TrimSpace(m.View()), "\n")
			assert.Equal(t, tt.want, strings.TrimSpace(lines[len(lines)-1]))

			m, _ = m.Update(enter)
			assert.Equal(t, tt.want == withRows, m.(TableModel).GetResult().Selected != nil,
				"enter selects exactly when the help line offers it")
		})
	}
}

// HEV-390: with the search box closed, several letters that arrive as one message
// and spell a key's name are still text: they neither quit, select, clear the
// search nor move the cursor. Single letters stay shortcuts.
func TestTableModelTypedKeyNamesAreNotKeys(t *testing.T) {
	text := func(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }
	// openTable shows three exercises that match the query, the second selected.
	openTable := func(query string) tea.Model {
		var m tea.Model = NewTableModel(nil)
		m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
		m, _ = m.Update(tableExercisesLoadedMsg{exercises: []api.ExerciseTemplate{
			{ID: "T1", Title: "Front Squat"}, {ID: "T2", Title: "Back Squat"}, {ID: "T3", Title: "Hack Squat"},
		}})
		if query != "" {
			m, _ = m.Update(text("/"))
			m, _ = m.Update(text(query))
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		}
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
		return m
	}

	for _, query := range []string{"", "squat"} {
		for _, word := range []string{
			"esc", "enter", "ctrl+c", "up", "down", "home", "end", "pgup", "pgdown",
			// Spellings that Bubble Tea does not print.
			"space", "escape", "del", "pagedown", "Esc", "ctrl+space", "ctrl+alt+d", "cmd+g",
			"page down", "spacebar", "win+d", "ctrl-d", "opt+g", "Up Arrow",
		} {
			t.Run(word+" with search "+strconv.Quote(query), func(t *testing.T) {
				m := openTable(query)
				before := m.View()

				m, cmd := m.Update(text(word))

				assert.Nil(t, cmd, "the text starts nothing")
				assert.Equal(t, before, m.View(), "the text changes nothing on screen")
				m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
				result := m.(TableModel).GetResult()
				require.NotNil(t, result.Selected)
				assert.Equal(t, "T2", result.Selected.ID, "the second exercise is still selected")
			})
		}
	}

	t.Run("q still quits", func(t *testing.T) {
		m, cmd := openTable("").Update(text("q"))
		require.NotNil(t, cmd)
		assert.Equal(t, tea.Quit(), cmd())
		assert.True(t, m.(TableModel).GetResult().Cancelled)
	})
	t.Run("j still moves down", func(t *testing.T) {
		m, _ := openTable("").Update(text("j"))
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		require.NotNil(t, m.(TableModel).GetResult().Selected)
		assert.Equal(t, "T3", m.(TableModel).GetResult().Selected.ID)
	})
}

// HEV-427: keys pressed while the exercises load count once they are there. The
// list matches the text in the search box, and enter selects its first row.
func TestTableModelAppliesKeysPressedWhileLoading(t *testing.T) {
	text := func(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }
	enter := tea.KeyMsg{Type: tea.KeyEnter}
	esc := tea.KeyMsg{Type: tea.KeyEsc}
	loaded := tableExercisesLoadedMsg{exercises: []api.ExerciseTemplate{
		{ID: "T1", Title: "Squat"}, {ID: "T2", Title: "Bench Press"}, {ID: "T3", Title: "Bench Dip"},
	}}
	tests := []struct {
		name string
		msgs []tea.Msg
		want []string
	}{
		{"search left before the exercises load", []tea.Msg{text("/"), text("bench"), enter, loaded}, []string{"Bench Press", "Bench Dip"}},
		{"search box still open", []tea.Msg{text("/"), text("bench"), loaded, enter}, []string{"Bench Press", "Bench Dip"}},
		{"search without a match", []tea.Msg{text("/"), text("deadlift"), enter, loaded}, nil},
		{"search cleared", []tea.Msg{text("/"), text("bench"), enter, esc, loaded}, []string{"Squat", "Bench Press", "Bench Dip"}},
		{"arrow key", []tea.Msg{tea.KeyMsg{Type: tea.KeyDown}, loaded}, []string{"Squat", "Bench Press", "Bench Dip"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m tea.Model = NewTableModel(nil)
			for _, msg := range tt.msgs {
				m, _ = m.Update(msg)
			}

			view := m.View()
			assert.Contains(t, view, fmt.Sprintf("%d exercise(s)", len(tt.want)))
			for _, ex := range loaded.exercises {
				if slices.Contains(tt.want, ex.Title) {
					assert.Contains(t, view, ex.Title)
				} else {
					assert.NotContains(t, view, ex.Title)
				}
			}

			m, _ = m.Update(enter)
			selected := m.(TableModel).GetResult().Selected
			if len(tt.want) == 0 {
				assert.Nil(t, selected)
				return
			}
			require.NotNil(t, selected, "enter selects an exercise")
			assert.Equal(t, tt.want[0], selected.Title)
		})
	}
}

// HEV-443: keys pressed quickly, or one held down, can arrive as one message. With
// the search box closed, each letter of it acts as its own key press.
func TestTableModelObeysEachLetterThatArrivesTogether(t *testing.T) {
	text := func(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }
	// openTable shows five exercises that all match "squat", the third selected.
	openTable := func() tea.Model {
		var m tea.Model = NewTableModel(nil)
		m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
		exercises := make([]api.ExerciseTemplate, 5)
		for i := range exercises {
			exercises[i] = api.ExerciseTemplate{ID: fmt.Sprintf("T%d", i+1), Title: fmt.Sprintf("Squat %d", i+1)}
		}
		m, _ = m.Update(tableExercisesLoadedMsg{exercises: exercises})
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
		return m
	}
	selectedID := func(t *testing.T, m tea.Model) string {
		t.Helper()
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		selected := m.(TableModel).GetResult().Selected
		require.NotNil(t, selected, "enter selects an exercise")
		return selected.ID
	}

	for _, tt := range []struct{ keys, want string }{
		{"jj", "T5"}, {"kk", "T1"}, {"jk", "T3"}, {"gj", "T2"}, {"Gk", "T4"},
	} {
		t.Run(tt.keys+" moves the cursor", func(t *testing.T) {
			m, _ := openTable().Update(text(tt.keys))
			assert.Equal(t, tt.want, selectedID(t, m))
		})
	}

	t.Run("letters after / are typed into the search box", func(t *testing.T) {
		// Moving first, then searching for text that has shortcuts in it.
		m, _ := openTable().Update(text("j/jq"))
		assert.True(t, m.(TableModel).searchFocus)
		assert.Equal(t, "jq", m.(TableModel).textInput.Value())
		assert.False(t, m.(TableModel).quitting)
	})

	t.Run("q after another key quits", func(t *testing.T) {
		m, cmd := openTable().Update(text("jq"))
		require.NotNil(t, cmd)
		assert.Equal(t, tea.Quit(), cmd())
		assert.True(t, m.(TableModel).GetResult().Cancelled)
	})

	t.Run("pasted letters do nothing", func(t *testing.T) {
		for _, s := range []string{"j", "jj", "jq", "/j"} {
			m := openTable()
			before := m.View()
			m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s), Paste: true})
			assert.Nil(t, cmd, s)
			assert.Equal(t, before, m.View(), s)
			assert.Equal(t, "T3", selectedID(t, m), s)
		}
	})

	// Each of these has a letter that is a shortcut of the table.
	t.Run("names of keys the table does not use do nothing", func(t *testing.T) {
		for _, name := range []string{"tab", "shift+tab", "left", "delete", "backspace", "ctrl+u", "ctrl+d", "ctrl+k", "f1"} {
			m := openTable()
			before := m.View()
			m, cmd := m.Update(text(name))
			assert.Nil(t, cmd, name)
			assert.Equal(t, before, m.View(), name)
			assert.Equal(t, "T3", selectedID(t, m), name)
		}
	})

	// HEV-472: neither do names with alt+ in front.
	for _, name := range []string{"alt+d", "alt+u", "alt+j", "alt+q", "alt+/", "alt+up", "alt+backspace", "alt+ctrl+k"} {
		t.Run("typed "+name+" does nothing", func(t *testing.T) {
			m := openTable()
			before := m.View()
			m, cmd := m.Update(text(name))
			assert.Nil(t, cmd, "the text starts nothing")
			assert.Equal(t, before, m.View(), "the text changes nothing on screen")
			assert.Equal(t, "T3", selectedID(t, m), "the third exercise is still selected")
		})
	}
}
