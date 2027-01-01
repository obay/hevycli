package cmd

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-66: the commands that fetch pages check their flags before they call
// the API. The checks have unit tests; these prove that each command runs them.
func TestInvalidFetchFlagsSendNoRequest(t *testing.T) {
	const (
		page         = "must be a positive integer"
		emptyAccount = `{"page":1,"page_count":1,"workouts":[],"routines":[],` +
			`"routine_folders":[],"exercise_templates":[],"events":[]}`
	)
	tests := []struct {
		args string
		want string
	}{
		{"workout list --limit 11", "invalid --limit 11: must be between 1 and 10"},
		{"workout list --page 0", "invalid --page 0: " + page},
		{"routine list --limit 11", "invalid --limit 11: must be between 1 and 10"},
		{"routine list --page 0", "invalid --page 0: " + page},
		{"routine list --folder 0", "invalid folder ID 0: " + page},
		{"folder list --limit 11", "invalid --limit 11: must be between 1 and 10"},
		{"folder list --page 0", "invalid --page 0: " + page},
		{"exercise list --limit 101", "invalid --limit 101: must be between 1 and 100"},
		{"exercise list --page 0", "invalid --page 0: " + page},
		{"workout events --limit 11", "invalid --limit 11: must be between 1 and 10"},
		{"workout events --page 0", "invalid --page 0: " + page},
		{"workout events --all --type update", `invalid --type "update": must be "updated" or "deleted"`},
		// HEV-252: an unset variable in a script must not fetch the whole history.
		{"workout events --since=", `invalid --since "": use YYYY-MM-DD`},
		{"workout events --since yesterday", `invalid --since "yesterday": use YYYY-MM-DD`},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			t.Parallel()
			server := newFakeAPI(t, respond(http.StatusOK, emptyAccount))

			res := newCLI(t, server.URL).run(strings.Fields(tt.args)...)

			assert.Equal(t, 1, res.exitCode)
			assert.Equal(t, "Error: "+tt.want+"\n", res.errorText())
			assert.Empty(t, res.stdout)
			assert.Empty(t, server.requestKeys(), "the command called the API")
		})
	}
}

// Every page of the feed is fetched, and a workout that changed while the
// pages were being read is listed at the place its latest event has. Here w2
// is on page 1 and again, with a newer event, on page 2.
func TestWorkoutEventsFetchesEveryPageNewestFirst(t *testing.T) {
	pages := map[string]string{
		"1": `{"page":1,"page_count":2,"events":[
			{"type":"deleted","id":"w1","deleted_at":"2026-12-05T08:00:00Z"},
			{"type":"deleted","id":"w2","deleted_at":"2026-12-04T08:00:00Z"}]}`,
		"2": `{"page":2,"page_count":2,"events":[
			{"type":"deleted","id":"w2","deleted_at":"2026-12-06T08:00:00Z"},
			{"type":"deleted","id":"w3","deleted_at":"2026-12-03T08:00:00Z"}]}`,
	}
	for _, mode := range []string{"--since 2026-12-01", "--all"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			var mu sync.Mutex
			var requested []string
			server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
				page := r.URL.Query().Get("page")
				mu.Lock()
				requested = append(requested, page)
				mu.Unlock()
				respond(http.StatusOK, pages[page])(w, r)
			})

			res := newCLI(t, server.URL).run(strings.Fields("workout events -o json " + mode)...)

			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			var got struct {
				Events []struct {
					ID string `json:"id"`
				} `json:"events"`
			}
			require.NoError(t, json.Unmarshal([]byte(res.stdout), &got))
			var ids []string
			for _, e := range got.Events {
				ids = append(ids, e.ID)
			}
			assert.Equal(t, []string{"w2", "w1", "w3"}, ids)
			mu.Lock()
			defer mu.Unlock()
			assert.Equal(t, []string{"1", "2"}, requested)
		})
	}
}
