package routine

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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

// The builder must let the user add the last template, however many the
// account has, in the fewest requests the API allows.
func TestBuilderAddsTemplateOnLastPage(t *testing.T) {
	client, pageSizes := newTemplateServer(t, 620)

	var m tea.Model = NewBuilderModel(client)
	m = typeText(m, "Push day")
	m, _ = m.Update(loadTemplates(client)())
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	assert.Contains(t, m.View(), "620 exercises found")

	for range 619 {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	exercises := m.(BuilderModel).exercises
	require.Len(t, exercises, 1)
	assert.Equal(t, "T620", exercises[0].Template.ID, "the last template can be added")
	assert.Equal(t, []int{100, 100, 100, 100, 100, 100, 100}, *pageSizes)
}

// typeText sends text one key at a time, as a terminal does.
func typeText(m tea.Model, text string) tea.Model {
	for _, r := range text {
		key := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
		if r == ' ' {
			key.Type = tea.KeySpace
		}
		m, _ = m.Update(key)
	}
	return m
}

// press sends one special key, times times.
func press(m tea.Model, key tea.KeyType, times int) tea.Model {
	for range times {
		m, _ = m.Update(tea.KeyMsg{Type: key})
	}
	return m
}

// newBuilder returns a builder that has loaded the given template titles, with
// IDs T1, T2 and so on, and has no server behind it.
func newBuilder(titles ...string) tea.Model {
	var templates []api.ExerciseTemplate
	for i, title := range titles {
		templates = append(templates, api.ExerciseTemplate{ID: fmt.Sprintf("T%d", i+1), Title: title})
	}
	var m tea.Model = NewBuilderModel(api.NewClient("k", api.WithBaseURL("http://127.0.0.1:0")))
	m, _ = m.Update(templatesLoadedMsg{templates: templates})
	return m
}

// A routine must be buildable with the keyboard alone, from the empty title to
// the create request. Every text holds the shortcut letters a, d and s.
func TestBuilderCreatesRoutineFromTypedKeys(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost && r.URL.Path == "/routines" {
			raw, _ := io.ReadAll(r.Body)
			body = string(raw)
			fmt.Fprint(w, `{"routine": {"id": "R1", "title": "Leg day basics"}}`)
			return
		}
		fmt.Fprint(w, `{"page": 1, "page_count": 1, "exercise_templates": [
			{"id": "T1", "title": "Bench Press"},
			{"id": "T2", "title": "Dead Bug"},
			{"id": "T3", "title": "Standing Leg Curl"}]}`)
	}))
	t.Cleanup(srv.Close)
	client := api.NewClient("k", api.WithBaseURL(srv.URL))

	var m tea.Model = NewBuilderModel(client)
	m, _ = m.Update(loadTemplates(client)())

	m = typeText(m, "Leg day basicsx")
	m = press(m, tea.KeyBackspace, 1)
	m = press(m, tea.KeyEnter, 1)

	m = typeText(m, "a")
	m = typeText(m, "standing")
	assert.Contains(t, m.View(), "1 exercises found")
	m = press(m, tea.KeyEnter, 1)

	m = press(m, tea.KeyEnter, 1) // edit the exercise
	m = press(m, tea.KeyBackspace, 1)
	m = typeText(m, "5")
	m = press(m, tea.KeyTab, 1)
	m = press(m, tea.KeyBackspace, 2)
	m = typeText(m, "120")
	m = press(m, tea.KeyTab, 1)
	m = typeText(m, "add a slow descent")
	m = press(m, tea.KeyEnter, 1)

	m = typeText(m, "s")
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	require.NotNil(t, cmd, "the builder must send the create request")
	require.IsType(t, routineCreatedMsg{}, cmd())

	assert.JSONEq(t, `{"routine": {
		"title": "Leg day basics",
		"folder_id": null,
		"exercises": [{
			"exercise_template_id": "T3",
			"rest_seconds": 120,
			"notes": "add a slow descent",
			"sets": [{"type": "normal"}, {"type": "normal"}, {"type": "normal"}, {"type": "normal"}, {"type": "normal"}]
		}]
	}}`, body)
}

// Search text goes to the search only. The template list has its own letter
// keys (j and k move, q quits), which must not react to it.
func TestBuilderSearchTextDoesNotDriveTemplateList(t *testing.T) {
	m := newBuilder("Squat Jump", "Squat Jump Burpee", "Plank")
	m = typeText(m, "Legs")
	m = press(m, tea.KeyEnter, 1)
	m = typeText(m, "a")
	for _, r := range "squat j" {
		var cmd tea.Cmd
		m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		if cmd != nil {
			assert.NotEqual(t, tea.QuitMsg{}, cmd(), "%q must not quit", r)
		}
	}
	m = press(m, tea.KeyEnter, 1)

	exercises := m.(BuilderModel).exercises
	require.Len(t, exercises, 1)
	assert.Equal(t, "T1", exercises[0].Template.ID, "the first match stays selected")
}

// A search made after scrolling down must select its first match, not keep a
// position past the end of the shorter list.
func TestBuilderSearchAfterScrollingSelectsFirstMatch(t *testing.T) {
	m := newBuilder("Bench Press", "Dead Bug", "Plank", "Squat", "Standing Leg Curl")
	// Tall enough to show every template on one page; on shorter pages the list
	// moves back to the first row by itself.
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	m = typeText(m, "Legs")
	m = press(m, tea.KeyEnter, 1)
	m = typeText(m, "a")
	m = press(m, tea.KeyDown, 4)
	m = typeText(m, "dead")
	m = press(m, tea.KeyEnter, 1)

	exercises := m.(BuilderModel).exercises
	require.Len(t, exercises, 1)
	assert.Equal(t, "T2", exercises[0].Template.ID)
}

// Leaving the edit screen from the notes field and opening it again must focus
// the sets field alone, or one key would land in two fields.
func TestBuilderReopenedEditScreenTypesIntoOneField(t *testing.T) {
	m := newBuilder("Bench Press")
	m = typeText(m, "Push")
	m = press(m, tea.KeyEnter, 1)
	m = typeText(m, "a")
	m = press(m, tea.KeyEnter, 2) // add the exercise, then edit it
	m = press(m, tea.KeyTab, 2)   // to the notes
	m = press(m, tea.KeyEsc, 1)   // back to the exercise list
	m = press(m, tea.KeyEnter, 1) // edit again
	m = press(m, tea.KeyBackspace, 1)
	m = typeText(m, "7")
	m = press(m, tea.KeyEnter, 1)

	exercises := m.(BuilderModel).exercises
	require.Len(t, exercises, 1)
	assert.Equal(t, 7, exercises[0].Sets)
	assert.Equal(t, 90, exercises[0].RestSeconds)
	assert.Empty(t, exercises[0].Notes)
}

// A terminal may deliver several typed letters as one key message. Text that
// spells a key name is still text.
func TestBuilderTextSpellingAKeyNameIsText(t *testing.T) {
	for _, word := range []string{"tab", "up", "down", "enter", "esc"} {
		t.Run(word, func(t *testing.T) {
			m := newBuilder("Bench Press")
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(word)})
			m = press(m, tea.KeyEnter, 1)
			assert.Equal(t, word, m.(BuilderModel).title)
		})
	}
}

// A search typed while the templates still load must apply once they arrive.
func TestBuilderSearchTypedWhileLoadingApplies(t *testing.T) {
	var m tea.Model = NewBuilderModel(api.NewClient("k"))
	m = typeText(m, "Legs")
	m = press(m, tea.KeyEnter, 1)
	m = typeText(m, "a")
	m = typeText(m, "dead")
	m, _ = m.Update(templatesLoadedMsg{templates: []api.ExerciseTemplate{
		{ID: "T1", Title: "Bench Press"},
		{ID: "T2", Title: "Dead Bug"},
	}})
	assert.Contains(t, m.View(), "1 exercises found")
}

// A title of nothing but spaces is no title: Enter must stay on the title
// screen, and a real title typed after it must still work.
func TestBuilderRefusesBlankTitle(t *testing.T) {
	m := newBuilder("Bench Press")
	m = typeText(m, "  ")
	m = press(m, tea.KeyEnter, 1)
	assert.Contains(t, m.View(), "enter continue", "the title screen stays open")
	assert.Empty(t, m.(BuilderModel).title)

	m = typeText(m, "Legs")
	m = press(m, tea.KeyEnter, 1)
	assert.Contains(t, m.View(), "[a] add exercise")
}

// Spaces around the title are dropped; spaces inside it are kept.
func TestBuilderTrimsTitle(t *testing.T) {
	m := newBuilder("Bench Press")
	m = typeText(m, "  Leg  day ")
	m = press(m, tea.KeyEnter, 1)
	assert.Equal(t, "Leg  day", m.(BuilderModel).title)
}

// Keys work while the exercises load, so every screen they reach must show.
func TestBuilderShowsScreensWhileLoading(t *testing.T) {
	var m tea.Model = NewBuilderModel(api.NewClient("k"))
	assert.Contains(t, m.View(), "enter continue", "the title screen shows from the start")

	m = typeText(m, "Legs")
	assert.Contains(t, m.View(), "Legs", "the typed title shows")

	m = press(m, tea.KeyEnter, 1)
	assert.Contains(t, m.View(), "[a] add exercise")

	m = typeText(m, "a")
	m = typeText(m, "dead")
	assert.Contains(t, m.View(), "Search: ")
	assert.Contains(t, m.View(), "dead", "the typed search shows")
	assert.Contains(t, m.View(), "Loading exercises...")
	assert.NotContains(t, m.View(), "0 exercises found", "nothing has been searched yet")

	m, _ = m.Update(templatesLoadedMsg{templates: []api.ExerciseTemplate{{ID: "T1", Title: "Dead Bug"}}})
	assert.Contains(t, m.View(), "1 exercises found")
	assert.NotContains(t, m.View(), "Loading")
}

// While the routine is saved the screen says so; if saving fails, the confirm
// screen comes back with the error, so that the user can try again.
func TestBuilderShowsConfirmScreenAgainAfterFailedSave(t *testing.T) {
	m := newBuilder("Bench Press")
	m = typeText(m, "Push")
	m = press(m, tea.KeyEnter, 1)
	m = typeText(m, "a")
	m = press(m, tea.KeyEnter, 1)
	m = typeText(m, "s")
	assert.Contains(t, m.View(), "Save Routine?")

	m = press(m, tea.KeyEnter, 1)
	assert.Contains(t, m.View(), "Loading...")
	assert.NotContains(t, m.View(), "Save Routine?")

	m, _ = m.Update(errMsg{err: fmt.Errorf("no network")})
	assert.Contains(t, m.View(), "Error: no network")
	assert.Contains(t, m.View(), "Save Routine?")
}

// The error of a failed save must not show while the save is tried again, or
// the retry looks failed before it has an answer. A new failure shows again.
func TestBuilderClearsOldErrorWhenSaveIsTriedAgain(t *testing.T) {
	m, _ := savingBuilder(t, api.NewClient("k"))
	m, _ = m.Update(errMsg{err: fmt.Errorf("no network")})
	require.Contains(t, m.View(), "Error: no network")

	m = press(m, tea.KeyEnter, 1)
	assert.Contains(t, m.View(), "Loading...")
	assert.NotContains(t, m.View(), "Error:")

	m, _ = m.Update(errMsg{err: fmt.Errorf("server down")})
	assert.Contains(t, m.View(), "Error: server down")
	assert.NotContains(t, m.View(), "no network")
}

// The error of a failed save belongs to the confirm screen: once the user goes
// back to change the routine, it must not follow them to the other screens.
func TestBuilderClearsSaveErrorWhenLeavingConfirmScreen(t *testing.T) {
	m, _ := savingBuilder(t, api.NewClient("k"))
	m, _ = m.Update(errMsg{err: fmt.Errorf("no network")})
	require.Contains(t, m.View(), "Error: no network")

	m = press(m, tea.KeyEsc, 1)
	assert.Contains(t, m.View(), "[s] save")
	assert.NotContains(t, m.View(), "Error:")

	m = typeText(m, "s")
	assert.Contains(t, m.View(), "Save Routine?")
	assert.NotContains(t, m.View(), "Error:")
}

// savingBuilder returns a builder whose create request, cmd, has been asked for
// but not answered yet.
func savingBuilder(t *testing.T, client *api.Client) (m tea.Model, cmd tea.Cmd) {
	t.Helper()
	m = NewBuilderModel(client)
	m, _ = m.Update(templatesLoadedMsg{templates: []api.ExerciseTemplate{{ID: "T1", Title: "Bench Press"}}})
	m = typeText(m, "Push")
	m = press(m, tea.KeyEnter, 1)
	m = typeText(m, "a")
	m = press(m, tea.KeyEnter, 1)
	m = typeText(m, "s")
	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	require.NotNil(t, cmd, "the builder must send the create request")
	require.Contains(t, m.View(), "Loading...")
	return m, cmd
}

// While the routine is saved no screen shows, so keys must change nothing: if
// saving fails, the confirm screen comes back as the user left it.
func TestBuilderIgnoresKeysWhileSaving(t *testing.T) {
	text := func(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }
	esc, enter := tea.KeyMsg{Type: tea.KeyEsc}, tea.KeyMsg{Type: tea.KeyEnter}
	for name, keys := range map[string][]tea.KeyMsg{
		"esc":                     {esc},
		"esc to before the title": {esc, esc, esc},
		"delete the exercise":     {esc, text("d")},
		"add an exercise":         {esc, text("a"), enter},
		"edit the exercise":       {esc, enter, text("7"), enter},
		"change the title":        {esc, esc, text("x"), enter, text("s")},
		"text spelling ctrl+c":    {text("ctrl+c")},
	} {
		t.Run(name, func(t *testing.T) {
			m, _ := savingBuilder(t, api.NewClient("k"))
			for _, key := range keys {
				var cmd tea.Cmd
				m, cmd = m.Update(key)
				assert.Nil(t, cmd, "%q must start nothing", key)
			}
			assert.Contains(t, m.View(), "Loading...")

			m, _ = m.Update(errMsg{err: fmt.Errorf("no network")})
			assert.Contains(t, m.View(), "Save Routine?")
			assert.Contains(t, m.View(), "Title: Push\n")
			assert.Contains(t, m.View(), "Exercises: 1\n")
			assert.Contains(t, m.View(), "1. Bench Press (3 sets)")
		})
	}
}

// Ctrl+C still quits while the routine is saved, or a slow request would trap
// the user.
func TestBuilderQuitsWithCtrlCWhileSaving(t *testing.T) {
	m, _ := savingBuilder(t, api.NewClient("k"))
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	require.NotNil(t, cmd)
	assert.Equal(t, tea.QuitMsg{}, cmd())
}

// Enter pressed again while the routine is saved must not create it twice, but
// after a failed save it must try again.
func TestBuilderSendsOneCreateRequestPerSave(t *testing.T) {
	posts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		posts++
		w.Header().Set("Content-Type", "application/json")
		if posts == 1 {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"error": "refused"}`)
			return
		}
		fmt.Fprint(w, `{"routine": {"id": "R1", "title": "Push"}}`)
	}))
	t.Cleanup(srv.Close)

	m, save := savingBuilder(t, api.NewClient("k", api.WithBaseURL(srv.URL)))
	m, again := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	assert.Nil(t, again, "a second Enter must not send a second request")

	m, _ = m.Update(save())
	assert.Contains(t, m.View(), "Save Routine?")
	assert.Equal(t, 1, posts)

	m, retry := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	require.NotNil(t, retry, "a failed save can be tried again")
	m, _ = m.Update(retry())
	assert.Equal(t, 2, posts)
	require.NotNil(t, m.(BuilderModel).CreatedRoutine())
	assert.Equal(t, "R1", m.(BuilderModel).CreatedRoutine().ID)
}

// editingBuilder returns a builder whose only exercise has 5 sets, 120 seconds
// of rest and the note "slow", with the edit screen open on the sets field.
func editingBuilder(t *testing.T) tea.Model {
	t.Helper()
	m := newBuilder("Bench Press")
	m = typeText(m, "Push")
	m = press(m, tea.KeyEnter, 1)
	m = typeText(m, "a")
	m = press(m, tea.KeyEnter, 2) // add the exercise, then edit it
	m = retype(m, "5")
	m = press(m, tea.KeyTab, 1)
	m = retype(m, "120")
	m = press(m, tea.KeyTab, 1)
	m = typeText(m, "slow")
	m = press(m, tea.KeyEnter, 1)
	require.Contains(t, m.View(), "5 sets • 120s rest")
	m = press(m, tea.KeyEnter, 1)
	require.Contains(t, m.View(), "Rest (seconds): ")
	return m
}

// retype replaces the text of the focused field.
func retype(m tea.Model, text string) tea.Model {
	return typeText(press(m, tea.KeyBackspace, 10), text)
}

// HEV-127: sets or rest that cannot be used as typed must be refused with a
// message. They used to become other numbers without a word.
func TestBuilderRefusesInvalidSetsAndRest(t *testing.T) {
	const setsError = "Error: sets must be a whole number from 1 to 20"
	const restError = "Error: rest must be a whole number of seconds, 0 or more"
	tests := []struct {
		name, sets, rest string
		want             string
	}{
		{"sets not a number", "x", "120", setsError},
		{"sets empty", "", "120", setsError},
		{"sets with trailing text", "5x", "120", setsError},
		{"sets zero", "0", "120", setsError},
		{"sets above the limit", "21", "120", setsError},
		{"rest not a number", "5", "x", restError},
		{"rest empty", "5", "", restError},
		{"rest with trailing text", "5", "90s", restError},
		{"rest with a fraction", "5", "1.5", restError},
		{"rest negative", "5", "-1", restError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := editingBuilder(t)
			m = retype(m, tt.sets)
			m = press(m, tea.KeyTab, 1)
			m = retype(m, tt.rest)
			m = press(m, tea.KeyTab, 1)
			m = retype(m, "fast")
			m = press(m, tea.KeyEnter, 1)

			assert.Contains(t, m.View(), tt.want)
			assert.Contains(t, m.View(), "Rest (seconds): ", "the edit screen stays open")
			assert.Contains(t, m.View(), "fast", "the typed text is kept")
			ex := m.(BuilderModel).exercises[0]
			assert.Equal(t, 5, ex.Sets)
			assert.Equal(t, 120, ex.RestSeconds)
			assert.Equal(t, "slow", ex.Notes)
		})
	}
}

// After a refusal the wrong field has the focus, so the user can correct it at
// once; saving then works and the message is gone.
func TestBuilderSavesCorrectedSetsAndRest(t *testing.T) {
	m := editingBuilder(t)
	m = retype(m, "x")
	m = press(m, tea.KeyTab, 1)
	m = retype(m, "y")
	m = press(m, tea.KeyTab, 1)

	m = press(m, tea.KeyEnter, 1)
	require.Contains(t, m.View(), "Error: sets")
	m = retype(m, "20")
	m = press(m, tea.KeyEnter, 1)
	require.Contains(t, m.View(), "Error: rest")
	assert.NotContains(t, m.View(), "Error: sets")
	m = retype(m, "0")
	m = press(m, tea.KeyEnter, 1)

	assert.NotContains(t, m.View(), "Error:")
	assert.Contains(t, m.View(), "20 sets • 0s rest")
}

// The message belongs to the edit screen: it must not follow the user out of
// it, nor be there when the screen is opened again.
func TestBuilderDropsInvalidInputErrorWhenEditIsCancelled(t *testing.T) {
	m := editingBuilder(t)
	m = retype(m, "x")
	m = press(m, tea.KeyEnter, 1)
	require.Contains(t, m.View(), "Error: sets")

	m = press(m, tea.KeyEsc, 1)
	assert.NotContains(t, m.View(), "Error:")
	assert.Contains(t, m.View(), "5 sets • 120s rest")
	m = press(m, tea.KeyEnter, 1)
	assert.Contains(t, m.View(), "Rest (seconds): ")
	assert.NotContains(t, m.View(), "Error:")
}

// HEV-96: Esc on the edit screen must return to the routine's exercise list,
// drop what was typed in every field and keep the exercise selected. It used to
// open the add-exercise screen.
func TestBuilderEscCancelsEditAndReturnsToExerciseList(t *testing.T) {
	for _, tt := range []struct {
		name string
		tabs int
	}{
		{"from sets", 0},
		{"from rest", 1},
		{"from notes", 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := builderWithExercises(t, "Bench Press", "Dead Bug")
			m = press(m, tea.KeyDown, 1)
			before := m.View()

			m = press(m, tea.KeyEnter, 1)
			require.Contains(t, m.View(), "Rest (seconds): ")
			m = retype(m, "7")
			m = press(m, tea.KeyTab, 1)
			m = retype(m, "45")
			m = press(m, tea.KeyTab, 1)
			m = typeText(m, "slow")
			m = press(m, tea.KeyTab, 1+tt.tabs) // Tab wraps from the notes to the sets
			m = press(m, tea.KeyEsc, 1)

			assert.Equal(t, before, m.View(), "the exercise list is as it was before the edit")
			for _, ex := range m.(BuilderModel).exercises {
				assert.Equal(t, 3, ex.Sets, ex.Template.Title)
				assert.Equal(t, 90, ex.RestSeconds, ex.Template.Title)
				assert.Empty(t, ex.Notes, ex.Template.Title)
			}

			m = press(m, tea.KeyEnter, 1)
			require.Contains(t, m.View(), "Rest (seconds): ", "Enter edits the exercise again")
			assert.Contains(t, m.View(), "Dead Bug")
			assert.NotContains(t, m.View(), "slow", "the cancelled text is gone")
		})
	}
}

// typist is a terminal that types keys once wait shows on the screen.
type typist struct {
	keys   io.Writer
	wait   string
	then   string
	mu     sync.Mutex
	screen strings.Builder
	done   bool
}

func (w *typist) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.screen.Write(p)
	if !w.done && strings.Contains(w.screen.String(), w.wait) {
		w.done = true
		go func() { _, _ = io.WriteString(w.keys, w.then) }()
	}
	return len(p), nil
}

// HEV-235: the create request may have reached Hevy when the user leaves during
// a save, so Run must say that the routine may exist. Without an error, the
// command reports a cancelled routine, and starting again creates a second one.
func TestRunReportsLeavingDuringSave(t *testing.T) {
	const ctrlC = "\x03"
	tests := []struct {
		name   string
		onQuit tea.Msg // replaces the Ctrl+C key, if set
	}{
		{"ctrl+c", nil},
		{"SIGTERM", tea.QuitMsg{}},
		{"SIGINT", tea.InterruptMsg{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdin, keys := io.Pipe()
			t.Cleanup(func() { _ = keys.Close() })
			left := make(chan struct{})
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPost {
					_, _ = io.WriteString(keys, ctrlC)
					<-left // the reply comes too late
					return
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"page": 1, "page_count": 1, "exercise_templates": [{"id": "T1", "title": "Bench Press"}]}`)
			}))
			t.Cleanup(srv.Close)
			t.Cleanup(func() { close(left) })

			go func() { _, _ = io.WriteString(keys, "Push\ra") }()
			terminal := &typist{keys: keys, wait: "Bench Press", then: "\rs\r"}
			routine, err := Run(api.NewClient("k", api.WithBaseURL(srv.URL)),
				tea.WithInput(stdin), tea.WithOutput(terminal),
				tea.WithFilter(func(_ tea.Model, msg tea.Msg) tea.Msg {
					if key, ok := msg.(tea.KeyMsg); ok && key.Type == tea.KeyCtrlC && tt.onQuit != nil {
						return tt.onQuit
					}
					return msg
				}))

			assert.Nil(t, routine)
			require.Error(t, err, "leaving during a save is not a plain cancel")
			assert.Contains(t, err.Error(), "may have been created")
		})
	}
}

// Leaving before the save sends nothing, so it stays a plain cancel.
func TestRunReturnsNothingWhenLeftBeforeSave(t *testing.T) {
	client, _ := newTemplateServer(t, 1)
	stdin, keys := io.Pipe()
	t.Cleanup(func() { _ = keys.Close() })
	go func() { _, _ = io.WriteString(keys, "Push\ra") }()
	terminal := &typist{keys: keys, wait: "Exercise 1", then: "\rs\x03"}

	routine, err := Run(client, tea.WithInput(stdin), tea.WithOutput(terminal))

	assert.Nil(t, routine)
	assert.NoError(t, err)
}

// A save that Hevy answers must return the routine, not the error for leaving
// during a save.
func TestRunReturnsSavedRoutine(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			fmt.Fprint(w, `{"routine": {"id": "R1", "title": "Push"}}`)
			return
		}
		fmt.Fprint(w, `{"page": 1, "page_count": 1, "exercise_templates": [{"id": "T1", "title": "Bench Press"}]}`)
	}))
	t.Cleanup(srv.Close)
	stdin, keys := io.Pipe()
	t.Cleanup(func() { _ = keys.Close() })
	go func() { _, _ = io.WriteString(keys, "Push\ra") }()
	terminal := &typist{keys: keys, wait: "Bench Press", then: "\rs\r"}

	routine, err := Run(api.NewClient("k", api.WithBaseURL(srv.URL)),
		tea.WithInput(stdin), tea.WithOutput(terminal))

	require.NoError(t, err)
	require.NotNil(t, routine)
	assert.Equal(t, "R1", routine.ID)
}

// The lists come with a help line of their own, for keys the builder does not
// pass on to them. Each screen must name only the keys that work on it.
func TestBuilderListsShowNoHelpForDeadKeys(t *testing.T) {
	m := newBuilder("Bench Press", "Squat")
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	m = typeText(m, "Push day")
	m = press(m, tea.KeyEnter, 1)
	m = typeText(m, "a")
	addScreen := m.View()
	m = press(m, tea.KeyEnter, 1)
	exerciseScreen := m.View()

	for _, tt := range []struct{ name, view, item, help string }{
		{"add exercise", addScreen, "Squat", "↑/↓ navigate • enter select • esc cancel"},
		{"exercise list", exerciseScreen, "1. Bench Press", "↑/↓ navigate • [a] add • [enter] edit • [d] delete • [s] save • [esc] back"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assert.Contains(t, tt.view, tt.item)
			assert.Contains(t, tt.view, tt.help)
			for _, dead := range []string{"q quit", "? more", "↑/k up", "↓/j down"} {
				assert.NotContains(t, tt.view, dead)
			}
		})
	}
}

// HEV-440: without an exercise to pick, the arrows and enter do nothing on the
// add-exercise screen, so its help line offers them only while the list has rows.
func TestBuilderAddExerciseHelpOffersRowKeysOnlyWithRows(t *testing.T) {
	loaded := templatesLoadedMsg{templates: []api.ExerciseTemplate{{ID: "T1", Title: "Squat"}}}
	const rowKeys = "↑/↓ navigate • enter select • "
	tests := []struct {
		name   string
		loaded tea.Msg // how the load ended, nil while it runs
		search string
		delete int // characters deleted from the search again
		want   string
	}{
		{"loading", nil, "", 0, "esc cancel"},
		{"text typed while loading", nil, "squat", 0, "esc cancel"},
		{"load error", errMsg{err: errors.New("no network")}, "", 0, "esc cancel"},
		{"account without exercises", templatesLoadedMsg{}, "", 0, "esc cancel"},
		{"no match", loaded, "x", 0, "esc cancel"},
		{"loaded", loaded, "", 0, rowKeys + "esc cancel"},
		{"match", loaded, "squat", 0, rowKeys + "esc cancel"},
		{"search without a match deleted", loaded, "x", 1, rowKeys + "esc cancel"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m tea.Model = NewBuilderModel(api.NewClient("k"))
			m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
			m = typeText(m, "Push")
			m = press(m, tea.KeyEnter, 1)
			m = typeText(m, "a")
			if tt.loaded != nil {
				m, _ = m.Update(tt.loaded)
			}
			m = typeText(m, tt.search)
			m = press(m, tea.KeyBackspace, tt.delete)

			lines := strings.Split(strings.TrimSpace(m.View()), "\n")
			assert.Equal(t, tt.want, strings.TrimSpace(lines[len(lines)-1]))

			m = press(m, tea.KeyEnter, 1)
			assert.Equal(t, strings.HasPrefix(tt.want, rowKeys), len(exerciseTitles(m)) == 1,
				"enter adds an exercise exactly when the help line offers it")
		})
	}
}

// Bubble Tea cuts every line at the terminal width, so a help line wider than
// a standard 80-column terminal hides its last keys.
func TestBuilderExerciseListHelpFitsIn80Columns(t *testing.T) {
	m := builderWithExercises(t, "Bench Press")
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	shown := lipgloss.NewStyle().MaxWidth(80).Render(m.View())
	for _, key := range []string{"↑/↓", "[a]", "[enter]", "[d]", "[s]", "[esc] back", "[K/J] move up/down"} {
		assert.Contains(t, shown, key)
	}
}

// builderWithExercises returns a builder on the exercise list screen, with one
// exercise added for each title.
func builderWithExercises(t *testing.T, titles ...string) tea.Model {
	t.Helper()
	m := newBuilder(titles...)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	m = typeText(m, "Push")
	m = press(m, tea.KeyEnter, 1)
	for i := range titles {
		m = typeText(m, "a")
		m = press(m, tea.KeyDown, i)
		m = press(m, tea.KeyEnter, 1)
	}
	require.Equal(t, titles, exerciseTitles(m))
	return m
}

func exerciseTitles(m tea.Model) []string {
	var titles []string
	for _, ex := range m.(BuilderModel).exercises {
		titles = append(titles, ex.Template.Title)
	}
	return titles
}

// HEV-95: Up and Down must move the selection in the routine's exercise list,
// across its pages too, and Enter must edit the exercise they select.
func TestBuilderEditsExerciseSelectedWithArrowKeys(t *testing.T) {
	titles := []string{"Bench Press", "Dead Bug", "Plank", "Squat", "Leg Curl"}
	for _, tt := range []struct {
		name     string
		down, up int
		want     int
	}{
		{"first without a key", 0, 0, 0},
		{"down", 1, 0, 1},
		{"down to the last page", 4, 0, 4},
		{"down stops at the last", 9, 0, 4},
		{"down and up", 4, 3, 1},
		{"up stops at the first", 1, 5, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := builderWithExercises(t, titles...)
			m = press(m, tea.KeyDown, tt.down)
			m = press(m, tea.KeyUp, tt.up)
			m = press(m, tea.KeyEnter, 1)
			require.Contains(t, m.View(), titles[tt.want])
			m = retype(m, "7")
			m = press(m, tea.KeyEnter, 1)

			for i, ex := range m.(BuilderModel).exercises {
				want := 3
				if i == tt.want {
					want = 7
				}
				assert.Equal(t, want, ex.Sets, ex.Template.Title)
			}
		})
	}
}

// HEV-95: d must delete the selected exercise and no other.
func TestBuilderDeletesExerciseSelectedWithArrowKeys(t *testing.T) {
	m := builderWithExercises(t, "Bench Press", "Dead Bug", "Plank")
	m = press(m, tea.KeyDown, 1)
	m = typeText(m, "d")
	assert.Equal(t, []string{"Bench Press", "Plank"}, exerciseTitles(m))
}

// HEV-97: K and J must move the selected exercise up and down, across the list's
// pages too. The exercise stays selected, so that Enter still edits it.
func TestBuilderReordersSelectedExercise(t *testing.T) {
	titles := []string{"Bench Press", "Dead Bug", "Plank", "Squat", "Leg Curl"}
	for _, tt := range []struct {
		name  string
		down  int
		keys  string
		want  []string
		moved string
	}{
		{"down", 0, "J", []string{"Dead Bug", "Bench Press", "Plank", "Squat", "Leg Curl"}, "Bench Press"},
		{"up", 2, "K", []string{"Bench Press", "Plank", "Dead Bug", "Squat", "Leg Curl"}, "Plank"},
		{"first to last", 0, "JJJJ", []string{"Dead Bug", "Plank", "Squat", "Leg Curl", "Bench Press"}, "Bench Press"},
		{"last to first", 4, "KKKK", []string{"Leg Curl", "Bench Press", "Dead Bug", "Plank", "Squat"}, "Leg Curl"},
		{"down and back up", 1, "JK", titles, "Dead Bug"},
		{"up stops at the first", 1, "KKK", []string{"Dead Bug", "Bench Press", "Plank", "Squat", "Leg Curl"}, "Dead Bug"},
		{"down stops at the last", 3, "JJJ", []string{"Bench Press", "Dead Bug", "Plank", "Leg Curl", "Squat"}, "Squat"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := builderWithExercises(t, titles...)
			m = press(m, tea.KeyDown, tt.down)
			m = typeText(m, tt.keys)

			assert.Equal(t, tt.want, exerciseTitles(m))
			for i, title := range tt.want {
				if title == tt.moved {
					assert.Contains(t, m.View(), fmt.Sprintf("%d. %s", i+1, title), "the list shows the new position")
				}
			}
			edit := press(m, tea.KeyEnter, 1)
			require.Contains(t, edit.View(), "Rest (seconds): ")
			assert.Contains(t, edit.View(), tt.moved, "the moved exercise stays selected")
		})
	}
}

// HEV-97: K and J have nothing to move in an empty routine.
func TestBuilderReorderKeysDoNothingWithoutExercises(t *testing.T) {
	m := newBuilder("Bench Press")
	m = typeText(m, "Push")
	m = press(m, tea.KeyEnter, 1)
	before := m.View()
	m = typeText(m, "JK")
	assert.Equal(t, before, m.View())
}

// HEV-97: the routine must be saved in the new order, each exercise with its
// own settings.
func TestBuilderSavesReorderedExercises(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"routine": {"id": "R1", "title": "Push"}}`)
	}))
	t.Cleanup(srv.Close)

	m := builderWithExercises(t, "Bench Press", "Dead Bug")
	m = press(m, tea.KeyEnter, 1) // edit Bench Press
	m = retype(m, "1")
	m = press(m, tea.KeyEnter, 1)
	m = typeText(m, "J")

	b := m.(BuilderModel)
	require.IsType(t, routineCreatedMsg{}, createRoutine(api.NewClient("k", api.WithBaseURL(srv.URL)), b.title, b.exercises)())
	assert.JSONEq(t, `{"routine": {
		"title": "Push",
		"folder_id": null,
		"exercises": [
			{"exercise_template_id": "T2", "rest_seconds": 90, "sets": [{"type": "normal"}, {"type": "normal"}, {"type": "normal"}]},
			{"exercise_template_id": "T1", "rest_seconds": 90, "sets": [{"type": "normal"}]}
		]
	}}`, body)
}

// Deleting the last exercise must select the one before it. A selection left
// past the end of the list would make d and Enter do nothing.
func TestBuilderSelectsPreviousExerciseAfterDeletingLast(t *testing.T) {
	titles := []string{"Bench Press", "Dead Bug", "Plank", "Squat", "Leg Curl"}
	m := builderWithExercises(t, titles...)
	m = press(m, tea.KeyDown, len(titles)-1)
	for left := len(titles) - 1; left > 0; left-- {
		m = typeText(m, "d")
		require.Equal(t, titles[:left], exerciseTitles(m))

		edit := press(m, tea.KeyEnter, 1)
		require.Contains(t, edit.View(), "Rest (seconds): ", "Enter must edit an exercise")
		assert.Contains(t, edit.View(), titles[left-1])
	}
	m = typeText(m, "d")
	assert.Empty(t, exerciseTitles(m))
	assert.Contains(t, m.View(), "No exercises added yet")
}

// HEV-390: on the screens without a text input, text that spells a key's name does
// nothing: "enter" on the confirm screen would even create the routine.
func TestBuilderTypedKeyNamesAreNotKeysOutsideInputs(t *testing.T) {
	for _, word := range []string{"esc", "enter", "ctrl+c", "up", "down", "tab"} {
		m := newBuilder("Bench Press")
		m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
		m = typeText(m, "Push")
		m = press(m, tea.KeyEnter, 1)
		for range 3 {
			m = typeText(m, "a")
			m = press(m, tea.KeyEnter, 1)
		}
		m = press(m, tea.KeyUp, 3)
		m = press(m, tea.KeyDown, 1) // the second of three exercises

		for _, screen := range []string{"exercise list", "confirm"} {
			t.Run(word+" on the "+screen+" screen", func(t *testing.T) {
				screenModel := m
				if screen == "confirm" {
					screenModel = typeText(m, "s")
					require.Contains(t, screenModel.View(), "Save Routine?")
				}

				after, cmd := screenModel.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(word)})

				assert.Nil(t, cmd, "the text starts nothing")
				assert.Equal(t, screenModel.View(), after.View(), "the text changes nothing on screen")
			})
		}
	}
}

// HEV-469: the names of keys the builder does not use do nothing either. Each of
// these has a letter that is a shortcut of the exercise list.
func TestBuilderTypedNamesOfUnusedKeysDoNothing(t *testing.T) {
	for _, name := range []string{
		"backspace", "delete", "insert", "end", "pgdown", "shift+tab", "shift+up",
		"ctrl+a", "ctrl+d", "ctrl+s", "ctrl+shift+end", "alt+d", "alt+enter",
	} {
		t.Run(name, func(t *testing.T) {
			titles := []string{"Bench Press", "Dead Bug", "Plank"}
			m := builderWithExercises(t, titles...)

			after, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(name)})

			assert.Nil(t, cmd, "the text starts nothing")
			assert.Equal(t, titles, exerciseTitles(after))
			assert.Equal(t, m.View(), after.View(), "the text changes nothing on screen")
		})
	}
}

// HEV-476: nor does a key's name in a spelling that Bubble Tea does not print.
func TestBuilderTypedOtherSpellingsOfKeyNamesDoNothing(t *testing.T) {
	for _, name := range []string{
		"space", "escape", "del", "pagedown", "Esc", "Space",
		"alt+space", "ctrl+space", "shift+a", "shift+enter", "ctrl+alt+d", "cmd+s", "option+a",
		// HEV-489: more names, more modifiers and more ways to join them.
		"spacebar", "Space Bar", "capslock", "Caps Lock", "page down", "page-down", "print screen", "backtab", "down arrow",
		"win+d", "windows+d", "opt+a", "ctl+d", "fn+d", "ctrl-d", "shift-tab", "Ctrl + d", "ctrl d", "ctrl-alt-del",
		"shift", "alt", "cmd",
		// HEV-503: AltGr, and a name followed by the word "key".
		"altgr", "altgr+d", "AltGr+s", "Alt Gr + d", "windows key", "delete key", "delete-key", "ctrl+d key", "d key",
	} {
		t.Run(name, func(t *testing.T) {
			titles := []string{"Bench Press", "Dead Bug", "Plank"}
			m := builderWithExercises(t, titles...)

			after, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(name)})

			assert.Nil(t, cmd, "the text starts nothing")
			assert.Equal(t, titles, exerciseTitles(after))
			assert.Equal(t, m.View(), after.View(), "the text changes nothing on screen")
		})
	}
}

// HEV-424: letters pressed quickly, or a key held down, can arrive as one message.
// Each letter must act as if it had arrived on its own.
func TestBuilderShortcutsArrivingTogetherAllAct(t *testing.T) {
	titles := []string{"Bench Press", "Dead Bug", "Plank"}
	for _, tt := range []struct {
		name, keys string
		down       int
		want       []string
		screen     string
	}{
		{"J twice", "JJ", 0, []string{"Dead Bug", "Plank", "Bench Press"}, "[s] save"},
		{"K twice", "KK", 2, []string{"Plank", "Bench Press", "Dead Bug"}, "[s] save"},
		{"d twice", "dd", 0, []string{"Plank"}, "[s] save"},
		{"different shortcuts", "Jd", 0, []string{"Dead Bug", "Plank"}, "[s] save"},
		{"move, then save", "Js", 0, []string{"Dead Bug", "Bench Press", "Plank"}, "Save Routine?"},
		{"shortcuts after leaving the list", "sdJ", 0, titles, "Save Routine?"},
		{"add, then search", "adead", 0, titles, "1 exercises found"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := builderWithExercises(t, titles...)
			m = press(m, tea.KeyDown, tt.down)
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tt.keys)})

			assert.Equal(t, tt.want, exerciseTitles(m))
			assert.Contains(t, m.View(), tt.screen)
		})
	}
}

// HEV-424: pasted text is not typed, so its letters are no shortcuts.
func TestBuilderPastedTextIsNoShortcut(t *testing.T) {
	for _, text := range []string{"d", "JJ", "dd", "sad"} {
		t.Run(text, func(t *testing.T) {
			m := builderWithExercises(t, "Bench Press", "Dead Bug", "Plank")
			m = press(m, tea.KeyUp, 2)
			after, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text), Paste: true})
			assert.Nil(t, cmd)
			assert.Equal(t, m.View(), after.View())
		})
	}
}

// HEV-99: text from the account can hold terminal escape sequences, which no
// screen may print. The builder itself keeps the text as stored.
func TestBuilderScreensPrintNoControlCharacters(t *testing.T) {
	template := api.ExerciseTemplate{
		ID:                 "T1",
		Title:              "Bench\x1b\a\npress",
		PrimaryMuscleGroup: "che\x1bst",
		Equipment:          "bar\u009bbell",
	}
	const cleanTitle = "Bench   press"

	var m tea.Model = NewBuilderModel(api.NewClient("k", api.WithBaseURL("http://127.0.0.1:0")))
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	m, _ = m.Update(templatesLoadedMsg{templates: []api.ExerciseTemplate{template}})
	m = typeText(m, "Push")
	m = press(m, tea.KeyEnter, 1)
	m = typeText(m, "a")
	add := m.View()
	m = press(m, tea.KeyEnter, 1)
	exercises := m.View()
	edit := press(m, tea.KeyEnter, 1).View()
	m = typeText(m, "s")
	confirm := m.View()
	assert.Equal(t, template, m.(BuilderModel).exercises[0].Template)

	m, _ = m.Update(routineCreatedMsg{routine: &api.Routine{ID: "R\x1b1", Title: "Push\x1b\nday"}})
	saved := m.View()

	tests := []struct {
		name   string
		screen string
		want   []string
	}{
		{"add exercise", add, []string{cleanTitle, "che st • bar bell"}},
		{"exercise list", exercises, []string{"1. " + cleanTitle}},
		{"edit sets", edit, []string{cleanTitle, "Rest (seconds)"}},
		{"confirm", confirm, []string{"Save Routine?", "1. " + cleanTitle + " (3 sets)"}},
		{"saved", saved, []string{"Routine 'Push  day' created", "ID: R 1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, text := range tt.want {
				assert.Contains(t, tt.screen, text)
			}
			for _, r := range tt.screen {
				assert.False(t, unicode.IsControl(r) && r != '\n', "control character %q", r)
			}
		})
	}
}

// confirmingBuilder returns a builder on the confirm screen of a routine named
// "Push" with total exercises, titled "Exercise 1" and so on.
func confirmingBuilder(t *testing.T, total, width, height int) tea.Model {
	t.Helper()
	titles := make([]string, total)
	for i := range titles {
		titles[i] = fmt.Sprintf("Exercise %d", i+1)
	}
	m := builderWithExercises(t, titles...)
	m, _ = m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	m = typeText(m, "s")
	require.Contains(t, m.View(), "Save Routine?")
	return m
}

// assertConfirmScreenFits checks that Bubble Tea has no line to drop, and that
// everything around the exercises is there.
func assertConfirmScreenFits(t *testing.T, m tea.Model, total, height int) {
	t.Helper()
	view := m.View()
	assert.LessOrEqual(t, lipgloss.Height(view), height, "the screen must not be higher than the terminal:\n%s", view)
	for _, text := range []string{"Create Routine", "Save Routine?", "Push", fmt.Sprintf("Exercises: %d", total), "enter confirm", "esc cancel"} {
		assert.Contains(t, view, text)
	}
}

// HEV-493: Bubble Tea drops the top lines of a screen higher than the terminal,
// so the confirm screen must shorten its exercises, and let the user reach all
// of them.
func TestBuilderConfirmScreenFitsTerminal(t *testing.T) {
	for _, tc := range []struct{ total, width, height int }{
		{13, 80, 24},
		{20, 80, 24},
		{50, 80, 24},
		{20, 14, 30}, // every exercise takes two lines
	} {
		t.Run(fmt.Sprintf("%d exercises at %dx%d", tc.total, tc.width, tc.height), func(t *testing.T) {
			m := confirmingBuilder(t, tc.total, tc.width, tc.height)
			assertConfirmScreenFits(t, m, tc.total, tc.height)
			assert.Contains(t, m.View(), " 1. ", "the list starts at the first exercise")
			assert.Contains(t, m.View(), "↓ more")
			assert.NotContains(t, m.View(), "↑ more")

			seen := map[int]bool{}
			for range 2 * tc.total {
				view := m.View() // once: drawing it for each exercise took most of the test
				for i := 1; i <= tc.total; i++ {
					if strings.Contains(view, fmt.Sprintf(" %d. ", i)) {
						seen[i] = true
					}
				}
				m = press(m, tea.KeyDown, 1)
				assertConfirmScreenFits(t, m, tc.total, tc.height)
			}
			assert.Len(t, seen, tc.total, "↓ must reach every exercise")
			assert.Contains(t, m.View(), "↑ more")
			assert.NotContains(t, m.View(), "↓ more")

			// Presses past the end are not counted: one ↑ scrolls back at once.
			end := m.View()
			m = press(m, tea.KeyUp, 1)
			assert.NotEqual(t, end, m.View())
			m = press(m, tea.KeyUp, 2*tc.total)
			assert.Contains(t, m.View(), " 1. ")
			assert.NotContains(t, m.View(), "↑ more")
		})
	}
}

// Exercises that all fit are shown as they are, without an offer to scroll. A
// terminal with no size cuts nothing, so there all of them show.
func TestBuilderConfirmScreenDoesNotScrollWhenAllFits(t *testing.T) {
	for _, tc := range []struct{ total, width, height int }{{12, 80, 24}, {50, 0, 0}} {
		m := confirmingBuilder(t, tc.total, tc.width, tc.height)
		before := m.View()
		assert.Contains(t, before, " 1. Exercise 1 ")
		assert.Contains(t, before, fmt.Sprintf("%d. Exercise %d ", tc.total, tc.total))
		assert.NotContains(t, before, "more")
		assert.NotContains(t, before, "scroll")
		assert.Equal(t, before, press(m, tea.KeyDown, 1).View())
	}
}

// exerciseLines counts the lines of the screen that show an exercise.
func exerciseLines(m tea.Model) int {
	return strings.Count(m.View(), ". Exercise ")
}

// The error of a failed save takes room too, and a resize changes the room.
func TestBuilderConfirmScreenFitsAfterFailedSaveAndResize(t *testing.T) {
	m := confirmingBuilder(t, 20, 80, 24)
	m = press(m, tea.KeyDown, 40)
	m = press(m, tea.KeyEnter, 1)
	m, _ = m.Update(errMsg{err: fmt.Errorf("no network")})
	assert.Contains(t, m.View(), "Error: no network")
	assertConfirmScreenFits(t, m, 20, 24)
	before := exerciseLines(m)
	require.Positive(t, before)

	// HEV-509: the last exercise alone also shows with a gap below it.
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 30})
	assertConfirmScreenFits(t, m, 20, 30)
	assert.Contains(t, m.View(), "20. Exercise 20 ")
	assert.Equal(t, before+6, exerciseLines(m), "6 more rows show 6 more exercises, with no gap below the last one:\n%s", m.View())

	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 60})
	assert.Contains(t, m.View(), " 1. Exercise 1 ")
	assert.NotContains(t, m.View(), "more")
}

// A confirm screen opened again starts at the first exercise.
func TestBuilderConfirmScreenOpensAtFirstExercise(t *testing.T) {
	m := confirmingBuilder(t, 20, 80, 24)
	m = press(m, tea.KeyDown, 40)
	require.NotContains(t, m.View(), " 1. Exercise 1 ")
	m = press(m, tea.KeyEsc, 1)
	m = typeText(m, "s")
	assert.Contains(t, m.View(), " 1. Exercise 1 ")
}
