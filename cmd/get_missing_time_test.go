package cmd

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-287: a reply can leave out the times of a workout, routine or folder.
// Commands that show one item then print "-", not a date in the year 0 or 1.
func TestSingleItemShowsDashForMissingTime(t *testing.T) {
	file := filepath.Join(t.TempDir(), "workout.json")
	require.NoError(t, os.WriteFile(file, []byte(`{"workout":{"title":"Legs","is_private":true,"exercises":[]}}`), 0o600))

	const (
		workoutAbsent = `{"id":"w1","title":"Legs"}`
		workoutNull   = `{"id":"w1","title":"Legs","start_time":null,"end_time":null}`
		workoutKnown  = `{"id":"w1","title":"Legs","start_time":"2026-12-01T12:00:00Z","end_time":"2026-12-01T12:30:00Z"}`

		routineAbsent = `{"routine":{"id":"r1","title":"Push"}}`
		routineNull   = `{"routine":{"id":"r1","title":"Push","created_at":null,"updated_at":null}}`
		routineKnown  = `{"routine":{"id":"r1","title":"Push","created_at":"2026-11-30T12:00:00Z","updated_at":"2026-12-01T12:00:00Z"}}`

		folderAbsent = `{"id":1,"index":0,"title":"Gym"}`
		folderNull   = `{"id":1,"index":0,"title":"Gym","created_at":null,"updated_at":null}`
		folderKnown  = `{"id":1,"index":0,"title":"Gym","created_at":"2026-11-30T12:00:00Z","updated_at":"2026-12-01T12:00:00Z"}`
	)
	saved := func(workout string) string { return `{"workout":[` + workout + `]}` }
	workoutGet := []string{"workout", "get", "w1"}
	workoutCreate := []string{"workout", "create", "--file", file}
	workoutUpdate := []string{"workout", "update", "w1", "--file", file}
	routineGet := []string{"routine", "get", "r1"}
	folderGet := []string{"folder", "get", "1"}

	tests := []struct {
		name     string
		args     []string
		response string
		want     []string
	}{
		{"workout get, absent", workoutGet, workoutAbsent, []string{"Date: -"}},
		{"workout get, null", workoutGet, workoutNull, []string{"Date: -"}},
		{"workout get, known", workoutGet, workoutKnown, []string{"Date: 2026-12-01 12:00"}},
		{"workout create, absent", workoutCreate, saved(workoutAbsent), []string{"Start: -", "End: -"}},
		{"workout create, null", workoutCreate, saved(workoutNull), []string{"Start: -", "End: -"}},
		{"workout create, known", workoutCreate, saved(workoutKnown), []string{"Start: 2026-12-01T12:00:00Z", "End: 2026-12-01T12:30:00Z"}},
		{"workout update, absent", workoutUpdate, saved(workoutAbsent), []string{"Start: -", "End: -"}},
		{"workout update, null", workoutUpdate, saved(workoutNull), []string{"Start: -", "End: -"}},
		{"workout update, known", workoutUpdate, saved(workoutKnown), []string{"Start: 2026-12-01T12:00:00Z", "End: 2026-12-01T12:30:00Z"}},
		{"routine get, absent", routineGet, routineAbsent, []string{"Created: -", "Updated: -"}},
		{"routine get, null", routineGet, routineNull, []string{"Created: -", "Updated: -"}},
		{"routine get, known", routineGet, routineKnown, []string{"Created: 2026-11-30", "Updated: 2026-12-01"}},
		{"folder get, absent", folderGet, folderAbsent, []string{"Created: -", "Updated: -"}},
		{"folder get, null", folderGet, folderNull, []string{"Created: -", "Updated: -"}},
		{"folder get, known", folderGet, folderKnown, []string{"Created: 2026-11-30", "Updated: 2026-12-01"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, tt.response))
			c := newCLI(t, server.URL)
			c.env = []string{"TZ=UTC"} // the get commands show local dates

			res := c.run(tt.args...)

			require.Equal(t, api.ExitSuccess, res.exitCode, "stderr: %s", res.stderr)
			lines := strings.Split(res.stdout, "\n")
			for _, want := range tt.want {
				assert.Contains(t, lines, want)
			}
		})
	}
}
