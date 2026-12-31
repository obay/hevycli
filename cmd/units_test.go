package cmd

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The API always sends kilograms, so the weight column must follow the units setting.
func TestGetShowsWeightInConfiguredUnits(t *testing.T) {
	const exercises = `"exercises":[{"index":0,"title":"Squat","exercise_template_id":"D04AC939",` +
		`"sets":[{"index":0,"type":"normal","weight_kg":100,"reps":5}]}]`
	tests := []struct {
		kind string
		body string
		want map[string]string // units -> the set's line in plain output
	}{
		{"workout", `{"id":"x1","title":"Leg Day","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z",` + exercises + `}`,
			map[string]string{"metric": "1|normal|100.0 kg|5|-", "imperial": "1|normal|220.5 lbs|5|-"}},
		{"routine", `{"routine":{"id":"x1","title":"Leg Day",` + exercises + `}}`,
			map[string]string{"metric": "1|normal|100.0 kg|5", "imperial": "1|normal|220.5 lbs|5"}},
	}
	for _, tt := range tests {
		for units, want := range tt.want {
			t.Run(tt.kind+"/"+units, func(t *testing.T) {
				server := newFakeAPI(t, respond(http.StatusOK, tt.body))
				c := newCLI(t, server.URL)
				set := c.run("config", "set", "units", units)
				require.Equal(t, 0, set.exitCode, "stderr: %s", set.stderr)

				res := c.run(tt.kind, "get", "x1", "-o", "plain")

				assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
				assert.Contains(t, res.stdout, "   "+want+"\n")
			})
		}
	}
}
