package cmd

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-201: with --quiet, the table is the whole output. The count or page line
// under it is for a person, who still gets it without --quiet.
func TestQuietPrintsOnlyTheTable(t *testing.T) {
	const events = `{"page":1,"page_count":1,"events":[` +
		`{"type":"updated","workout":{"id":"W1","title":"Leg day","updated_at":"2026-12-01T10:00:00Z"}}]}`

	tests := []struct {
		name     string
		args     []string
		response string
		row      string // text the table must hold
		lastLine string // what --quiet leaves out
	}{
		{
			name:     "workout list",
			args:     []string{"workout", "list"},
			response: `{"page":1,"page_count":1,"workouts":[{"id":"W1","title":"Leg day"}]}`,
			row:      "Leg day",
			lastLine: "\nShowing 1 workout(s)\n",
		},
		{
			name:     "routine list",
			args:     []string{"routine", "list"},
			response: `{"page":1,"page_count":1,"routines":[{"id":"R1","title":"Push"}]}`,
			row:      "Push",
			lastLine: "\nShowing 1 routine(s)\n",
		},
		{
			name:     "folder list",
			args:     []string{"folder", "list"},
			response: `{"page":1,"page_count":1,"routine_folders":[{"id":7,"title":"Strength"}]}`,
			row:      "Strength",
			lastLine: "\nShowing 1 folder(s)\n",
		},
		{
			name:     "exercise list",
			args:     []string{"exercise", "list"},
			response: `{"page":1,"page_count":1,"exercise_templates":[{"id":"T1","title":"Squat"}]}`,
			row:      "Squat",
			lastLine: "\nShowing 1 exercise(s)\n",
		},
		{
			name:     "workout events, one page",
			args:     []string{"workout", "events", "--page", "1"},
			response: events,
			row:      "Leg day",
			lastLine: "\nPage 1 of 1\n",
		},
		{
			name:     "workout events, all pages",
			args:     []string{"workout", "events", "--all"},
			response: events,
			row:      "Leg day",
			lastLine: "\nAll 1 page(s), 1 event(s)\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, tt.response))
			c := newCLI(t, server.URL)
			args := append(tt.args, "-o", "table")

			normal := c.run(args...)
			require.Equal(t, api.ExitSuccess, normal.exitCode, "stderr: %s", normal.stderr)
			table, found := strings.CutSuffix(normal.stdout, tt.lastLine)
			require.True(t, found, "stdout: %s", normal.stdout)
			require.Contains(t, table, tt.row)

			quiet := c.run(append(args, "--quiet")...)
			require.Equal(t, api.ExitSuccess, quiet.exitCode, "stderr: %s", quiet.stderr)
			assert.Equal(t, table, quiet.stdout)
			assert.Empty(t, quiet.stderr)
		})
	}
}
