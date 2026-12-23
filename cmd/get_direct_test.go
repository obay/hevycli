package cmd

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/obay/hevycli/internal/api"
)

// HEV-54: folder get and exercise get ask for the one record instead of paging
// the whole list, which took about 45 requests for a late exercise.
func TestGetCommandsFetchOneRecord(t *testing.T) {
	tests := []struct {
		args       []string
		path       string
		body       string
		wantOutput string
		wantJSON   string
	}{
		{
			args:       []string{"folder", "get", "42"},
			path:       "/routine_folders/42",
			body:       `{"id":42,"index":1,"title":"Push","created_at":"2026-07-31T22:15:00Z","updated_at":"2026-08-31T23:30:00Z"}`,
			wantOutput: "Folder: Push\nID: 42\n",
			wantJSON:   `{"id":42,"index":1,"title":"Push","created_at":"2026-07-31T22:15:00Z","updated_at":"2026-08-31T23:30:00Z"}`,
		},
		{
			args:       []string{"exercise", "get", "79D0BB3A"},
			path:       "/exercise_templates/79D0BB3A",
			body:       `{"id":"79D0BB3A","title":"Bench Press","type":"weight_reps","primary_muscle_group":"chest","secondary_muscle_groups":["triceps"],"equipment":"barbell","is_custom":false}`,
			wantOutput: "Exercise: Bench Press\nID: 79D0BB3A\n",
			wantJSON:   `{"id":"79D0BB3A","title":"Bench Press","type":"weight_reps","primary_muscle_group":"chest","secondary_muscle_groups":["triceps"],"equipment":"barbell","is_custom":false}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.args[0], func(t *testing.T) {
			server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tt.path {
					respond(http.StatusNotFound, `{}`)(w, r)
					return
				}
				respond(http.StatusOK, tt.body)(w, r)
			})
			c := newCLI(t, server.URL)

			res := c.run(append(tt.args, "-o", "table")...)
			assert.Equal(t, api.ExitSuccess, res.exitCode, "stderr: %s", res.stderr)
			assert.Contains(t, res.stdout, tt.wantOutput)
			assert.Len(t, server.requestKeys(), 1, "requests")

			res = c.run(append(tt.args, "-o", "json")...)
			assert.Equal(t, api.ExitSuccess, res.exitCode, "stderr: %s", res.stderr)
			assert.JSONEq(t, tt.wantJSON, res.stdout)
		})
	}
}

// An unknown ID exits with 6 and NOT_FOUND, as the README documents. The list
// endpoints answer normally, as they do on the real API.
func TestGetCommandsReportNotFound(t *testing.T) {
	lists := map[string]string{
		"/routine_folders":    `{"page":1,"page_count":1,"routine_folders":[]}`,
		"/exercise_templates": `{"page":1,"page_count":1,"exercise_templates":[]}`,
	}
	for _, args := range [][]string{{"folder", "get", "1"}, {"exercise", "get", "missing"}} {
		t.Run(args[0], func(t *testing.T) {
			server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
				if body, ok := lists[r.URL.Path]; ok {
					respond(http.StatusOK, body)(w, r)
					return
				}
				respond(http.StatusNotFound, `{}`)(w, r)
			})

			res := newCLI(t, server.URL).run(append(args, "-o", "json")...)

			assert.Equal(t, api.ExitNotFound, res.exitCode, "stderr: %s", res.stderr)
			assert.Contains(t, res.stderr, `"NOT_FOUND"`)
			assert.Empty(t, res.stdout)
		})
	}
}
