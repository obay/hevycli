package workout

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-291: the API's notes field joins an exercise's notes into one string and
// saves a sent string as one note, so a workout started from a routine must send
// the routine's pinned_notes to keep the notes separate.
func TestStartFromRoutineKeepsNotesSeparate(t *testing.T) {
	tests := []struct {
		name       string
		notes      string // the routine exercise's note fields
		wantPinned any    // nil when pinned_notes must be left out
		wantNotes  any    // nil when notes must be left out
	}{
		{
			"several notes, in order",
			`"notes":"Elbows tucked\nPause on the chest","pinned_notes":[
				{"id":"n1","content":"Elbows tucked","created_at":"2026-12-01T09:00:00Z"},
				{"id":"n2","content":"Pause on the chest","created_at":"2026-12-02T09:00:00Z"}],`,
			[]any{map[string]any{"content": "Elbows tucked"}, map[string]any{"content": "Pause on the chest"}},
			nil,
		},
		{"only the joined notes", `"notes":"Elbows tucked",`, nil, "Elbows tucked"},
		{"no notes", `"notes":"","pinned_notes":[],`, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sent := saveWorkoutFromRoutine(t, `
				{"index":0,"title":"Bench Press","exercise_template_id":"79D0BB3A",`+tt.notes+`
				"sets":[{"index":0,"type":"normal"}]}`, "\r")

			require.Len(t, sent, 1)
			assert.Equal(t, tt.wantPinned, sent[0]["pinned_notes"])
			assert.Equal(t, tt.wantNotes, sent[0]["notes"])
		})
	}
}

// HEV-347: a workout started from a routine must keep the routine's supersets.
// An ID of 0 is a superset, not a missing value.
func TestStartFromRoutineKeepsSupersets(t *testing.T) {
	sent := saveWorkoutFromRoutine(t, `
		{"index":0,"title":"Bench Press","exercise_template_id":"A","superset_id":0,"sets":[{"index":0,"type":"normal"}]},
		{"index":1,"title":"Row","exercise_template_id":"B","superset_id":0,"sets":[{"index":0,"type":"normal"}]},
		{"index":2,"title":"Curl","exercise_template_id":"C","superset_id":1,"sets":[{"index":0,"type":"normal"}]},
		{"index":3,"title":"Dip","exercise_template_id":"D","superset_id":1,"sets":[{"index":0,"type":"normal"}]},
		{"index":4,"title":"Plank","exercise_template_id":"E","superset_id":null,"sets":[{"index":0,"type":"normal"}]}`, strings.Repeat("\r", 5))

	require.Len(t, sent, 5)
	for i, want := range []any{0.0, 0.0, 1.0, 1.0, nil} { // nil when superset_id must be left out
		assert.Equal(t, want, sent[i]["superset_id"], "exercise %d", i)
	}
}

// saveWorkoutFromRoutine starts a workout from a routine with the given exercises
// JSON, types keys into the session, finishes and saves it, and returns the
// exercises that were sent. Each Enter ("\r") in keys completes a set and moves to
// the next one. An exercise template's type is its ID; the template "deleted" does
// not exist.
func saveWorkoutFromRoutine(t *testing.T, exercises, keys string) []map[string]any {
	t.Helper()
	var sent struct {
		Workout struct {
			Exercises []map[string]any `json:"exercises"`
		} `json:"workout"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&sent))
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"id":"w1","title":"Push Day"}`)
			return
		}
		if id, ok := strings.CutPrefix(r.URL.Path, "/exercise_templates/"); ok {
			if id == "deleted" {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = io.WriteString(w, `{"id":"`+id+`","title":"Exercise","type":"`+id+`"}`)
			return
		}
		_, _ = io.WriteString(w, `{"routine":{"id":"r1","title":"Push Day","exercises":[`+exercises+`]}}`)
	}))
	defer srv.Close()
	client := api.NewClient("k", api.WithBaseURL(srv.URL))

	// f finishes the workout.
	result, err := runRoutineSession(client, "r1",
		tea.WithInput(strings.NewReader(keys+"f")), tea.WithOutput(io.Discard))
	require.NoError(t, err)
	require.True(t, result.Finished)
	_, err = saveWorkoutToHevy(client, result)
	require.NoError(t, err)
	return sent.Workout.Exercises
}
