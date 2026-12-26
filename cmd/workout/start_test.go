package workout

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/iotest"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
	tuiWorkout "github.com/obay/hevycli/internal/tui/workout"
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

// HEV-348: a set is logged and sent with the measurements its exercise's type
// uses, and a field nobody entered is left out instead of sent as 0.
func TestStartFromRoutineSendsWhatTheExerciseMeasures(t *testing.T) {
	tests := []struct {
		name         string
		exerciseType string
		keys         string
		want         map[string]any
	}{
		{"duration as m:ss", "duration", "1:30\r", map[string]any{"duration_seconds": 90.0}},
		{"duration as h:mm:ss", "duration", "1:02:03\r", map[string]any{"duration_seconds": 3723.0}},
		{"duration in seconds", "duration", "45\r", map[string]any{"duration_seconds": 45.0}},
		{"distance and duration", "distance_duration", "5000\t25:00\r", map[string]any{"distance_meters": 5000.0, "duration_seconds": 1500.0}},
		{"only the distance entered", "distance_duration", "5000\r", map[string]any{"distance_meters": 5000.0}},
		{"weight and duration", "weight_duration", "20\t0:40\r", map[string]any{"weight_kg": 20.0, "duration_seconds": 40.0}},
		{"weight and distance", "short_distance_weight", "32.5\t40\r", map[string]any{"weight_kg": 32.5, "distance_meters": 40.0}},
		{"floors", "floors_duration", "50\t10:00\r", map[string]any{"custom_metric": 50.0, "duration_seconds": 600.0}},
		{"steps", "steps_duration", "800\t10:00\r", map[string]any{"custom_metric": 800.0, "duration_seconds": 600.0}},
		{"weight and reps", "weight_reps", "61.25\t8\r", map[string]any{"weight_kg": 61.25, "reps": 8.0}},
		{"only the reps entered", "reps_only", "\t12\r", map[string]any{"reps": 12.0}},
		{"an entered 0", "weight_reps", "0\t5\r", map[string]any{"weight_kg": 0.0, "reps": 5.0}},
		{"nothing entered", "weight_reps", "\r", map[string]any{}},
		{"template no longer exists", "deleted", "60\t8\r", map[string]any{"weight_kg": 60.0, "reps": 8.0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sent := saveWorkoutFromRoutine(t, `
				{"index":0,"title":"Exercise","exercise_template_id":"`+tt.exerciseType+`","sets":[{"index":0,"type":"normal"}]}`, tt.keys)

			tt.want["type"] = "normal"
			require.Len(t, sent, 1)
			assert.Equal(t, []any{tt.want}, sent[0]["sets"])
		})
	}
}

// HEV-348: exercises of different types in one routine each keep their own fields.
func TestStartFromRoutineMixesExerciseTypes(t *testing.T) {
	sent := saveWorkoutFromRoutine(t, `
		{"index":0,"title":"Bench Press","exercise_template_id":"weight_reps","sets":[{"index":0,"type":"warmup"}]},
		{"index":1,"title":"Plank","exercise_template_id":"duration","sets":[{"index":0,"type":"normal"},{"index":1,"type":"normal"}]},
		{"index":2,"title":"Running","exercise_template_id":"distance_duration","sets":[{"index":0,"type":"normal"}]}`,
		"60\t8\r"+"1:00\r"+"45\r"+"3000\t15:00\r")

	require.Len(t, sent, 3)
	assert.Equal(t, []any{map[string]any{"type": "warmup", "weight_kg": 60.0, "reps": 8.0}}, sent[0]["sets"])
	assert.Equal(t, []any{
		map[string]any{"type": "normal", "duration_seconds": 60.0},
		map[string]any{"type": "normal", "duration_seconds": 45.0},
	}, sent[1]["sets"])
	assert.Equal(t, []any{map[string]any{"type": "normal", "distance_meters": 3000.0, "duration_seconds": 900.0}}, sent[2]["sets"])
}

// HEV-348: without the exercise's type the session would log the wrong fields, so
// a failed lookup stops the command before the workout starts.
func TestStartFromRoutineFailsWhenAnExerciseCannotBeLoaded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/exercise_templates/") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"routine":{"id":"r1","title":"Core","exercises":[
			{"index":0,"title":"Plank","exercise_template_id":"A","sets":[{"index":0,"type":"normal"}]}]}}`)
	}))
	defer srv.Close()

	_, err := runRoutineSession(api.NewClient("k", api.WithBaseURL(srv.URL)), "r1",
		tea.WithInput(strings.NewReader("f")), tea.WithOutput(io.Discard))

	require.ErrorIs(t, err, api.ErrInvalidAPIKey)
	assert.ErrorContains(t, err, `failed to load exercise "Plank"`)
}

// HEV-351: a session has no way to add an exercise, so nothing can be logged from a
// routine without any. The command says so instead of opening a session, where
// enter, down and n crashed.
func TestStartFromRoutineRefusesARoutineWithoutExercises(t *testing.T) {
	for name, exercises := range map[string]string{"empty list": `[]`, "null": `null`} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, `{"routine":{"id":"r1","title":"Empty","exercises":`+exercises+`}}`)
			}))
			defer srv.Close()

			var screen bytes.Buffer
			_, err := runRoutineSession(api.NewClient("k", api.WithBaseURL(srv.URL)), "r1",
				tea.WithInput(strings.NewReader("\rf")), tea.WithOutput(&screen))

			var coded interface{ Code() string }
			require.ErrorAs(t, err, &coded)
			assert.Equal(t, "INVALID_INPUT", coded.Code())
			assert.ErrorContains(t, err, `routine "Empty" has no exercises`)
			assert.Empty(t, screen.String(), "the session must not open")
		})
	}
}

// HEV-361, HEV-366: only a --routine that was given is checked; without it the
// workout is blank and starts with the choice of an exercise.
func TestStartWithoutRoutineOpensABlankWorkout(t *testing.T) {
	result, sent := runBlankWorkout(t, "squat\rf")

	assert.True(t, result.Finished)
	assert.Equal(t, "New Workout", result.Title)
	require.Len(t, result.Exercises, 1)
	assert.Equal(t, "SQUAT", result.Exercises[0].Template.ID)
	assert.Empty(t, sent, "no set was completed")
}

// HEV-366: a blank workout had one placeholder exercise without a template ID, so
// everything logged in it was sent with an empty exercise_template_id. Now nothing
// can be logged before an exercise is chosen: these keys end in the search box.
func TestStartBlankNeverSendsAnEmptyExerciseTemplateID(t *testing.T) {
	_, sent := runBlankWorkout(t, "60\t8\rf\x1b")

	for _, ex := range sent {
		assert.NotEmpty(t, ex["exercise_template_id"])
	}
}

// HEV-366: the exercises chosen in a blank workout are saved with their template
// IDs, and each asks for what its type measures.
func TestStartBlankSavesTheChosenExercises(t *testing.T) {
	_, sent := runBlankWorkout(t, "squat\r"+"100\t5\r"+"a"+"plank\r"+"1:30\r"+"f")

	assert.Equal(t, []map[string]any{
		{"exercise_template_id": "SQUAT", "sets": []any{map[string]any{"type": "normal", "weight_kg": 100.0, "reps": 5.0}}},
		{"exercise_template_id": "PLANK", "sets": []any{map[string]any{"type": "normal", "duration_seconds": 90.0}}},
	}, sent)
}

// HEV-366: leaving the choice of a further exercise goes back to the set being
// entered, with what was typed so far.
func TestStartBlankKeepsTheEnteredSetWhenNoExerciseIsAdded(t *testing.T) {
	_, sent := runBlankWorkout(t, "squat\r"+"100"+"a"+"plank\x1b"+"\t5\r"+"f")

	assert.Equal(t, []map[string]any{
		{"exercise_template_id": "SQUAT", "sets": []any{map[string]any{"type": "normal", "weight_kg": 100.0, "reps": 5.0}}},
	}, sent)
}

// HEV-366: leaving the first choice of an exercise cancels the workout, because
// there is nothing to log.
func TestStartBlankIsCancelledWithoutAnExercise(t *testing.T) {
	result, sent := runBlankWorkout(t, "\x1b")

	assert.False(t, result.Finished)
	assert.Empty(t, result.Exercises)
	assert.Empty(t, sent)
}

// HEV-366: without the exercises there is nothing to choose from, so a failed
// fetch stops the command before the session opens.
func TestStartBlankFailsWhenExercisesCannotBeLoaded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	var screen bytes.Buffer
	_, err := startSession(startCmd, api.NewClient("k", api.WithBaseURL(srv.URL)),
		tea.WithInput(strings.NewReader("f")), tea.WithOutput(&screen))

	require.ErrorIs(t, err, api.ErrInvalidAPIKey)
	assert.ErrorContains(t, err, "failed to fetch exercises")
	assert.Empty(t, screen.String(), "the session must not open")
}

// runBlankWorkout starts a blank workout with a squat and a plank to choose from
// and types keys into the session, one key at a time. If a set was completed in a
// finished workout, it saves the workout, as the command does. It returns the
// session's result and the exercises that were sent.
func runBlankWorkout(t *testing.T, keys string) (*tuiWorkout.SessionResult, []map[string]any) {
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
			_, _ = io.WriteString(w, `{"id":"w1","title":"New Workout"}`)
			return
		}
		assert.Equal(t, "/exercise_templates", r.URL.Path)
		_, _ = io.WriteString(w, `{"page":1,"page_count":1,"exercise_templates":[
			{"id":"PLANK","title":"Plank","type":"duration","primary_muscle_group":"abdominals","equipment":"none"},
			{"id":"SQUAT","title":"Squat (Barbell)","type":"weight_reps","primary_muscle_group":"quadriceps","equipment":"barbell"}]}`)
	}))
	defer srv.Close()
	client := api.NewClient("k", api.WithBaseURL(srv.URL))

	result, err := startSession(startCmd, client,
		tea.WithInput(iotest.OneByteReader(strings.NewReader(keys))), tea.WithOutput(io.Discard))
	require.NoError(t, err)
	for _, ex := range result.Exercises {
		if result.Finished && slices.ContainsFunc(ex.Sets, func(s tuiWorkout.SetData) bool { return s.Complete }) {
			_, err = saveWorkoutToHevy(client, result)
			require.NoError(t, err)
			break
		}
	}
	return result, sent.Workout.Exercises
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
