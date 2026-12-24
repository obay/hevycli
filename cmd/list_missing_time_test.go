package cmd

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-236: a reply can leave out a workout's start time or the updated time of
// a routine or folder. The list then shows "-", not a date in the year 0 or 1.
// Noon UTC is the same day in most time zones, so the rows with a time do not
// depend on where the test runs.
func TestListShowsDashForMissingTime(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		response string
		want     string
	}{
		{
			name: "workout list",
			args: []string{"workout", "list"},
			response: `{"page":1,"page_count":1,"workouts":[` +
				`{"id":"W1","title":"Absent"},` +
				`{"id":"W2","title":"Null","start_time":null,"end_time":null},` +
				`{"id":"W3","title":"Known","start_time":"2026-12-01T12:00:00Z","end_time":"2026-12-01T12:30:00Z"}]}`,
			want: "W1|Absent|-|0m|0\nW2|Null|-|0m|0\nW3|Known|2026-12-01|30m|0\n",
		},
		{
			name: "routine list",
			args: []string{"routine", "list"},
			response: `{"page":1,"page_count":1,"routines":[` +
				`{"id":"R1","title":"Absent"},` +
				`{"id":"R2","title":"Null","updated_at":null},` +
				`{"id":"R3","title":"Known","updated_at":"2026-12-01T12:00:00Z"}]}`,
			want: "R1|Absent|0|-|-\nR2|Null|0|-|-\nR3|Known|0|-|2026-12-01\n",
		},
		{
			name: "folder list",
			args: []string{"folder", "list"},
			response: `{"page":1,"page_count":1,"routine_folders":[` +
				`{"id":1,"index":0,"title":"Absent"},` +
				`{"id":2,"index":1,"title":"Null","updated_at":null},` +
				`{"id":3,"index":2,"title":"Known","updated_at":"2026-12-01T12:00:00Z"}]}`,
			want: "1|Absent|0|-\n2|Null|1|-\n3|Known|2|2026-12-01\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, tt.response))
			c := newCLI(t, server.URL)

			res := c.run(append(tt.args, "-o", "plain")...)

			require.Equal(t, api.ExitSuccess, res.exitCode, "stderr: %s", res.stderr)
			assert.Equal(t, tt.want, res.stdout)
		})
	}
}
