package cmd

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// quoteJSON returns s as a JSON string.
func quoteJSON(t *testing.T, s string) string {
	t.Helper()
	b, err := json.Marshal(s)
	require.NoError(t, err)
	return string(b)
}

// updateCommands are the commands that replace a record with the one in a file, each
// with the start of its file, up to the first exercise, and the API's reply to get.
var updateCommands = []struct {
	kind   string
	before string
	reply  func(exercises string) string
}{
	{"workout", `{"workout":{"title":"Leg Day","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","is_private":true,"exercises":[`,
		func(exercises string) string {
			return `{"id":"x1","title":"Leg Day","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","exercises":[` + exercises + `]}`
		}},
	{"routine", `{"routine":{"title":"Push Day","exercises":[`,
		func(exercises string) string {
			return `{"routine":{"id":"x1","title":"Push Day","exercises":[` + exercises + `]}}`
		}},
}

// The API ignores notes when pinned_notes is sent. So when the two disagree, an edit
// made only to notes would be lost: update must stop, and send nothing.
func TestUpdateStopsWhenNotesDisagree(t *testing.T) {
	const two = `"pinned_notes":[{"content":"Elbows tucked"},{"content":"Pause on the chest"}]`
	tests := []struct {
		name   string
		fields string
		agree  bool
	}{
		{"joined with a line break", `"notes":"Elbows tucked\nPause on the chest",` + two, true},
		{"joined with other white space", `"notes":" Elbows tucked\r\n\n  Pause on the chest\n",` + two, true},
		{"white space around a pinned note", `"notes":"Elbows tucked",` + `"pinned_notes":[{"content":"Elbows tucked\n"}]`, true},
		{"a note of several lines", `"notes":"Warm up\n\nElbows tucked",` + `"pinned_notes":[{"content":"Warm up\n\nElbows tucked"}]`, true},
		{"both empty", `"notes":"","pinned_notes":[]`, true},
		{"only notes", `"notes":"Elbows tucked"`, true},
		{"only pinned_notes", two, true},
		{"null pinned_notes", `"notes":"Elbows tucked","pinned_notes":null`, true},
		{"null notes", `"notes":null,` + two, true},

		{"a changed word", `"notes":"Elbows flared\nPause on the chest",` + two, false},
		{"a word added at the end", `"notes":"Elbows tucked\nPause on the chest again",` + two, false},
		{"text added between", `"notes":"Elbows tucked\n- Pause on the chest",` + two, false},
		{"text added before", `"notes":"New. Elbows tucked\nPause on the chest",` + two, false},
		{"a note missing", `"notes":"Elbows tucked",` + two, false},
		{"another order", `"notes":"Pause on the chest\nElbows tucked",` + two, false},
		{"notes emptied", `"notes":"",` + two, false},
		{"pinned_notes emptied", `"notes":"Elbows tucked","pinned_notes":[]`, false},
	}
	for _, cmd := range updateCommands {
		for _, tt := range tests {
			t.Run(cmd.kind+"/"+tt.name, func(t *testing.T) {
				// The second exercise is the one that is checked, so its number is too.
				file := inputFile(t, cmd.before+`{"exercise_template_id":"D04AC939","sets":[]},`+
					`{"exercise_template_id":"79D0BB3A",`+tt.fields+`,"sets":[]}]}}`)
				requests := make(chan string, 10)
				server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
					requests <- r.Method
					respond(http.StatusOK, cmd.reply(""))(w, r)
				})

				res := newCLI(t, server.URL).run(cmd.kind, "update", "x1", "--file", file, "-o", "json")

				if tt.agree {
					assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
					assert.Len(t, requests, 1)
					return
				}
				assert.Empty(t, requests, "nothing may be sent")
				assert.Equal(t, 1, res.exitCode)
				assert.Empty(t, res.stdout)
				assert.Contains(t, res.stderr, `"INVALID_INPUT"`)
				for _, want := range []string{"exercise 2", "pinned_notes", "nothing was sent"} {
					assert.Contains(t, res.stderr, want)
				}
			})
		}
	}
}

// The output of get, sent back with update: as it is, and with an edit that Hevy
// would ignore.
func TestGetEditNotesUpdate(t *testing.T) {
	const exercise = `{"index":0,"title":"Bench Press","exercise_template_id":"79D0BB3A",` +
		`"notes":"Elbows tucked\nPause on the chest","pinned_notes":[` +
		`{"id":"n1","content":"Elbows tucked","created_at":"2026-12-01T09:00:00Z"},` +
		`{"id":"n2","content":"Pause on the chest","created_at":"2026-12-02T09:00:00Z"}],"sets":[]}`
	for _, cmd := range updateCommands {
		t.Run(cmd.kind, func(t *testing.T) {
			var writes []string // the CLI has ended before this is read
			server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writes = append(writes, r.Method)
				}
				respond(http.StatusOK, cmd.reply(exercise))(w, r)
			})
			c := newCLI(t, server.URL)
			got := c.run(cmd.kind, "get", "x1", "-o", "json")
			require.Equal(t, 0, got.exitCode, "stderr: %s", got.stderr)
			record := strings.TrimSpace(got.stdout)
			if cmd.kind == "workout" {
				// Required by update, not returned by get.
				record = strings.Replace(record, "{", `{"is_private":true,`, 1)
			}
			file := `{"` + cmd.kind + `":` + record + `}`
			edited := strings.Replace(file, `"notes": "Elbows tucked`, `"notes": "Elbows flared`, 1)
			require.NotEqual(t, file, edited)

			res := c.run(cmd.kind, "update", "x1", "--file", inputFile(t, edited))
			assert.Equal(t, 1, res.exitCode)
			assert.Contains(t, res.stderr, "pinned_notes")
			assert.Empty(t, writes, "nothing may be sent")

			res = c.run(cmd.kind, "update", "x1", "--file", inputFile(t, file))
			assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			assert.Equal(t, []string{http.MethodPut}, writes)
		})
	}
}
