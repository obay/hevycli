package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pinnedNotesCommands are the commands that send exercises from a JSON file, each
// with the start of its file, up to the first exercise.
var pinnedNotesCommands = []struct {
	name   string
	record string
	args   []string
	before string
}{
	{"workout create", "workout", []string{"workout", "create"},
		`{"workout":{"title":"Leg Day","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","exercises":[`},
	{"workout update", "workout", []string{"workout", "update", "w1"},
		`{"workout":{"title":"Leg Day","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","is_private":true,"exercises":[`},
	{"routine create", "routine", []string{"routine", "create"},
		`{"routine":{"title":"Push Day","folder_id":null,"exercises":[`},
	{"routine update", "routine", []string{"routine", "update", "r1"},
		`{"routine":{"title":"Push Day","exercises":[`},
}

// sentExercise runs a create or update command and returns the first exercise it sends
// inside the JSON object named record.
func sentExercise(t *testing.T, record string, args ...string) map[string]any {
	t.Helper()
	bodies := make(chan []byte, 1)
	server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		bodies <- body
		// The reply does not matter here, only what was sent.
		w.WriteHeader(http.StatusBadRequest)
	})

	res := newCLI(t, server.URL).run(args...)

	require.Len(t, bodies, 1, "want one request; stderr: %s", res.stderr)
	var sent map[string]struct {
		Exercises []map[string]any `json:"exercises"`
	}
	require.NoError(t, json.Unmarshal(<-bodies, &sent))
	require.Len(t, sent[record].Exercises, 1)
	return sent[record].Exercises[0]
}

// The API ignores notes when pinned_notes is sent, and an empty pinned_notes removes
// an exercise's notes. So an empty list must be sent, and a missing one must not be.
func TestPinnedNotesInFileAreSent(t *testing.T) {
	tests := []struct {
		name  string
		notes string
		field string
		want  any // nil when pinned_notes must be left out
	}{
		{"several notes, in order", "Elbows tucked\nPause on the chest", `"pinned_notes":[{"content":"Elbows tucked"},{"content":"Pause on the chest"}],`,
			[]any{map[string]any{"content": "Elbows tucked"}, map[string]any{"content": "Pause on the chest"}}},
		{"an empty list", "", `"pinned_notes":[],`, []any{}},
		{"no pinned_notes", "Old note", ``, nil},
	}
	for _, cmd := range pinnedNotesCommands {
		for _, tt := range tests {
			t.Run(cmd.name+"/"+tt.name, func(t *testing.T) {
				file := inputFile(t, cmd.before+`{"exercise_template_id":"D04AC939","notes":`+quoteJSON(t, tt.notes)+`,`+tt.field+`"sets":[]}]}}`)

				exercise := sentExercise(t, cmd.record, append(cmd.args, "--file", file)...)

				assert.Equal(t, tt.notes, exercise["notes"])
				if tt.want == nil {
					assert.NotContains(t, exercise, "pinned_notes")
					return
				}
				assert.Equal(t, tt.want, exercise["pinned_notes"])
			})
		}
	}
}

// The API's notes field joins an exercise's notes into one string, so without
// pinned_notes a get-edit-update round trip would merge them.
func TestPinnedNotesAreInGetJSON(t *testing.T) {
	const notes = `[{"id":"n1","content":"Elbows tucked","created_at":"2026-12-01T09:00:00Z"},` +
		`{"id":"n2","content":"Pause on the chest","created_at":"2026-12-02T09:00:00Z"}]`
	const exercises = `"exercises":[
		{"index":0,"title":"Bench Press","exercise_template_id":"79D0BB3A","notes":"Elbows tucked\nPause on the chest","pinned_notes":` + notes + `,"sets":[]},
		{"index":1,"title":"Squat","exercise_template_id":"D04AC939","notes":"","pinned_notes":[],"sets":[]}]`
	tests := []struct {
		kind string
		body string
	}{
		{"workout", `{"id":"x1","title":"Leg Day","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z",` + exercises + `}`},
		{"routine", `{"routine":{"id":"x1","title":"Push Day",` + exercises + `}}`},
	}
	for _, tt := range tests {
		t.Run(tt.kind+" get", func(t *testing.T) {
			server := newFakeAPI(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, tt.body)
			})

			res := newCLI(t, server.URL).run(tt.kind, "get", "x1", "-o", "json")

			var got struct {
				Exercises []map[string]json.RawMessage `json:"exercises"`
			}
			require.NoError(t, json.Unmarshal([]byte(res.stdout), &got), "stderr: %s", res.stderr)
			require.Len(t, got.Exercises, 2)
			assert.JSONEq(t, notes, string(got.Exercises[0]["pinned_notes"]))
			assert.JSONEq(t, `"Elbows tucked\nPause on the chest"`, string(got.Exercises[0]["notes"]))
			assert.NotContains(t, got.Exercises[1], "pinned_notes", "no notes")
		})
	}
}

// The JSON from get, sent back with update, must keep an exercise's notes
// separate.
func TestPinnedNotesSurviveGetThenUpdate(t *testing.T) {
	const exercises = `"exercises":[{"index":0,"title":"Bench Press","exercise_template_id":"79D0BB3A",` +
		`"notes":"Elbows tucked\nPause on the chest","pinned_notes":[` +
		`{"id":"n1","content":"Elbows tucked","created_at":"2026-12-01T09:00:00Z"},` +
		`{"id":"n2","content":"Pause on the chest","created_at":"2026-12-02T09:00:00Z"}],"sets":[]}]`
	tests := []struct {
		kind string
		body string // the API's reply to get
	}{
		{"workout", `{"id":"x1","title":"Leg Day","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z",` + exercises + `}`},
		{"routine", `{"routine":{"id":"x1","title":"Push Day",` + exercises + `}}`},
	}
	for _, tt := range tests {
		t.Run(tt.kind, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, tt.body))
			res := newCLI(t, server.URL).run(tt.kind, "get", "x1", "-o", "json")
			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			var record map[string]any
			require.NoError(t, json.Unmarshal([]byte(res.stdout), &record))
			if tt.kind == "workout" {
				record["is_private"] = true // required by update, not returned by get
			}
			file, err := json.Marshal(map[string]any{tt.kind: record})
			require.NoError(t, err)

			exercise := sentExercise(t, tt.kind, tt.kind, "update", "x1", "--file", inputFile(t, string(file)))

			assert.Equal(t, []any{
				map[string]any{"content": "Elbows tucked"},
				map[string]any{"content": "Pause on the chest"},
			}, exercise["pinned_notes"])
		})
	}
}
