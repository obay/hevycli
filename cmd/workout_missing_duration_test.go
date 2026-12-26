package cmd

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-288: a reply can leave out a workout's start time, its end time or both.
// The duration is then unknown and shows as "-", not as 2562047h 47m, a
// negative time or 0m.
func TestWorkoutShowsDashForUnknownDuration(t *testing.T) {
	tests := []struct {
		name     string
		times    string // JSON fields that follow the title
		wantDate string
		want     string
	}{
		{"only end time", `,"end_time":"2026-12-01T12:30:00Z"`, "-", "-"},
		{"only start time", `,"start_time":"2026-12-01T12:00:00Z"`, "2026-12-01", "-"},
		{"null start time", `,"start_time":null,"end_time":"2026-12-01T12:30:00Z"`, "-", "-"},
		{"null end time", `,"start_time":"2026-12-01T12:00:00Z","end_time":null`, "2026-12-01", "-"},
		{"no times", ``, "-", "-"},
		{"both times", `,"start_time":"2026-12-01T12:00:00Z","end_time":"2026-12-01T13:05:00Z"`, "2026-12-01", "1h 5m"},
		{"equal times", `,"start_time":"2026-12-01T12:00:00Z","end_time":"2026-12-01T12:00:00Z"`, "2026-12-01", "0m"},
	}

	for _, tt := range tests {
		workout := `{"id":"W1","title":"Legs"` + tt.times + `}`

		t.Run("list/"+tt.name, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, `{"page":1,"page_count":1,"workouts":[`+workout+`]}`))
			c := newCLI(t, server.URL)
			c.env = []string{"TZ=UTC"} // the list shows local dates

			res := c.run("workout", "list", "-o", "plain")

			require.Equal(t, api.ExitSuccess, res.exitCode, "stderr: %s", res.stderr)
			assert.Equal(t, "W1|Legs|"+tt.wantDate+"|"+tt.want+"|0\n", res.stdout)
		})

		t.Run("get/"+tt.name, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, workout))
			c := newCLI(t, server.URL)

			res := c.run("workout", "get", "W1", "-o", "plain")

			require.Equal(t, api.ExitSuccess, res.exitCode, "stderr: %s", res.stderr)
			assert.Contains(t, res.stdout, "\nDuration: "+tt.want+"\n")
		})
	}
}
