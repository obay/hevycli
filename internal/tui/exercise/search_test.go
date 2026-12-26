package exercise

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// newTemplateServer serves total exercise templates, titled "Exercise 1" and
// so on, paged like the API. It records the pageSize of every request.
func newTemplateServer(t *testing.T, total int) (*api.Client, *[]int) {
	t.Helper()
	var pageSizes []int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		size, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
		pageSizes = append(pageSizes, size)
		if page < 1 || size < 1 || size > 100 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var items []string
		for i := (page-1)*size + 1; i <= min(page*size, total); i++ {
			items = append(items, fmt.Sprintf(`{"id": "T%d", "title": "Exercise %d", "primary_muscle_group": "chest", "equipment": "barbell"}`, i, i))
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"page": %d, "page_count": %d, "exercise_templates": [%s]}`, page, (total+size-1)/size, strings.Join(items, ","))
	}))
	t.Cleanup(srv.Close)
	return api.NewClient("k", api.WithBaseURL(srv.URL)), &pageSizes
}

// The browser must let the user pick the last template, however many the
// account has, in the fewest requests the API allows.
func TestSearchModelSelectsTemplateOnLastPage(t *testing.T) {
	client, pageSizes := newTemplateServer(t, 620)

	var m tea.Model = NewSearchModel(client)
	m, _ = m.Update(loadExercises(client)())
	assert.Contains(t, m.View(), "620 exercises found")

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Exercise 620")})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	selected := m.(SearchModel).Selected()
	require.NotNil(t, selected, "the last template is selectable")
	assert.Equal(t, "T620", selected.ID)
	assert.Equal(t, []int{100, 100, 100, 100, 100, 100, 100}, *pageSizes)
}

// Text typed while the exercises load must filter the list once they arrive, so
// that Enter selects a match and not the first exercise of the full list.
func TestSearchModelAppliesTextTypedWhileLoading(t *testing.T) {
	client, _ := newTemplateServer(t, 620)

	var m tea.Model = NewSearchModel(client)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Exercise 300")})
	m, _ = m.Update(loadExercises(client)())
	assert.Contains(t, m.View(), "1 exercises found")

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	selected := m.(SearchModel).Selected()
	require.NotNil(t, selected, "the match is selectable")
	assert.Equal(t, "T300", selected.ID)
}

// Changing the search text must put the cursor on the first match, wherever it
// was before, so that Enter selects that match.
func TestSearchModelMovesCursorToFirstMatchWhenSearchChanges(t *testing.T) {
	client, _ := newTemplateServer(t, 620)
	loaded := loadExercises(client)()

	tests := []struct {
		name  string
		downs int
		query string
		want  string
	}{
		{"fewer matches than the cursor position", 5, "Exercise 300", "T300"},
		{"more matches than the cursor position", 3, "Exercise 30", "T30"},
		{"cursor on a later page", 30, "Exercise 30", "T30"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m tea.Model = NewSearchModel(client)
			m, _ = m.Update(loaded)
			for range tt.downs {
				m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
			}
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tt.query)})
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})

			selected := m.(SearchModel).Selected()
			require.NotNil(t, selected, "the first match is selectable")
			assert.Equal(t, tt.want, selected.ID)
		})
	}

	t.Run("search text deleted", func(t *testing.T) {
		var m tea.Model = NewSearchModel(client)
		m, _ = m.Update(loaded)
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")})
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})

		selected := m.(SearchModel).Selected()
		require.NotNil(t, selected)
		assert.Equal(t, "T1", selected.ID)
	})
}

// escOnError is a terminal that presses esc once the program shows an error.
type escOnError struct {
	keys    *io.PipeWriter
	screen  bytes.Buffer
	pressed bool
}

func (e *escOnError) Write(p []byte) (int, error) {
	e.screen.Write(p)
	if !e.pressed && bytes.Contains(e.screen.Bytes(), []byte("Error:")) {
		e.pressed = true
		go func() { _, _ = e.keys.Write([]byte("\x1b")) }()
	}
	return len(p), nil
}

// When the exercises cannot be loaded, leaving the browser must report that
// error. Its API error decides the exit code, so it has to stay in the chain.
func TestRunReturnsLoadError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)
	client := api.NewClient("k", api.WithBaseURL(srv.URL))

	stdin, keys := io.Pipe()
	t.Cleanup(func() { _ = keys.Close() })
	terminal := &escOnError{keys: keys}

	selected, err := Run(client, tea.WithInput(stdin), tea.WithOutput(terminal))

	assert.Nil(t, selected)
	require.Error(t, err, "the load error is returned after esc")
	var apiErr *api.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, api.ExitAuthError, apiErr.ExitCode())
}

// hostileTemplate has terminal escape sequences in every text field a row
// shows: ESC, the one-character CSI (U+009B), a line break and a bell.
func hostileTemplate() api.ExerciseTemplate {
	return api.ExerciseTemplate{
		ID:                 "T1",
		Title:              "Leg\x1b[2Jday\u009b31m\nend",
		PrimaryMuscleGroup: "quads\x1b[1Aup",
		Equipment:          "bar\x07bell",
	}
}

// HEV-91: text from the account must not reach the terminal as an escape
// sequence, neither in the list nor in the line shown after a selection. The
// selected exercise itself keeps its stored text.
func TestSearchModelReplacesControlCharacters(t *testing.T) {
	var m tea.Model = NewSearchModel(nil)
	m, _ = m.Update(exercisesLoadedMsg{exercises: []api.ExerciseTemplate{hostileTemplate()}})

	assert.Contains(t, m.View(), "Leg [2Jday 31m end")
	assert.Contains(t, m.View(), "quads [1Aup • bar bell")

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	assert.Contains(t, m.View(), "Selected: Leg [2Jday 31m end")

	selected := m.(SearchModel).Selected()
	require.NotNil(t, selected)
	assert.Equal(t, hostileTemplate(), *selected)
}

// HEV-323: every key but up, down, enter, esc and Ctrl+C types into the search
// field, so the screen must not offer the list's own keys, such as q and ?.
func TestSearchModelShowsNoHelpForDeadKeys(t *testing.T) {
	client, _ := newTemplateServer(t, 3)

	var m tea.Model = NewSearchModel(client)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	m, _ = m.Update(loadExercises(client)())

	view := m.View()
	assert.Contains(t, view, "Exercise 1")
	assert.Contains(t, view, "↑/↓ navigate • enter select • esc quit")
	for _, dead := range []string{"q quit", "? more", "↑/k up", "↓/j down"} {
		assert.NotContains(t, view, dead)
	}
}

// HEV-426: without an exercise on screen, the arrows and enter do nothing, so the
// help line offers them only while the list has rows.
func TestSearchModelHelpOffersRowKeysOnlyWithRows(t *testing.T) {
	text := func(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }
	enter := tea.KeyMsg{Type: tea.KeyEnter}
	backspace := tea.KeyMsg{Type: tea.KeyBackspace}
	exercises := []api.ExerciseTemplate{{ID: "T1", Title: "Squat"}}
	loaded := exercisesLoadedMsg{exercises: exercises}
	const rowKeys = "↑/↓ navigate • enter select • "
	tests := []struct {
		name  string
		model SearchModel
		msgs  []tea.Msg
		want  string
	}{
		{"loading", NewSearchModel(nil), nil, "esc quit"},
		{"text typed while loading", NewSearchModel(nil), []tea.Msg{text("squat")}, "esc quit"},
		{"load error", NewSearchModel(nil), []tea.Msg{errMsg{err: errors.New("no network")}}, "esc quit"},
		{"account without exercises", NewSearchModel(nil), []tea.Msg{exercisesLoadedMsg{}}, "esc quit"},
		{"no match", NewSearchModel(nil), []tea.Msg{loaded, text("x")}, "esc quit"},
		{"loaded", NewSearchModel(nil), []tea.Msg{loaded}, rowKeys + "esc quit"},
		{"search without a match deleted", NewSearchModel(nil), []tea.Msg{loaded, text("x"), backspace}, rowKeys + "esc quit"},
		{"picker", NewPickerModel(exercises, "back"), nil, rowKeys + "esc back"},
		{"picker without a match", NewPickerModel(exercises, "back"), []tea.Msg{text("x")}, "esc back"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m tea.Model = tt.model
			for _, msg := range tt.msgs {
				m, _ = m.Update(msg)
			}

			lines := strings.Split(strings.TrimSpace(m.View()), "\n")
			assert.Equal(t, tt.want, strings.TrimSpace(lines[len(lines)-1]))

			m, _ = m.Update(enter)
			assert.Equal(t, strings.HasPrefix(tt.want, rowKeys), m.(SearchModel).Selected() != nil,
				"enter selects exactly when the help line offers it")
		})
	}
}

// HEV-368: several typed letters can arrive as one message, whose name then
// equals a key's. Such text is typed into the search box, never obeyed.
func TestSearchModelTypesKeyNames(t *testing.T) {
	for _, text := range []string{"esc", "enter", "ctrl+c", "up", "down", "left", "backspace"} {
		t.Run(text, func(t *testing.T) {
			var m tea.Model = NewSearchModel(nil)
			m, _ = m.Update(exercisesLoadedMsg{exercises: []api.ExerciseTemplate{{ID: "T1", Title: "Squat"}}})

			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)})

			assert.Nil(t, m.(SearchModel).Selected())
			assert.False(t, m.(SearchModel).quitting)
			assert.Equal(t, text, m.(SearchModel).textInput.Value())
			assert.Contains(t, m.View(), "0 exercises found", "the list is filtered by the typed text")
		})
	}
}
