package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// workout list shows local dates, so --since and --until must select by them.
func TestWorkoutListDateFlagsUseLocalDays(t *testing.T) {
	tests := []struct {
		zone string
		day  string
		// starts, newest first, are just after, at the end of, at the start of
		// and just before the local day.
		starts [4]string
	}{
		{"Asia/Tokyo", "2026-12-17", // UTC+9
			[4]string{"2026-12-17T15:00:00Z", "2026-12-17T14:59:59Z", "2026-12-16T15:00:00Z", "2026-12-16T14:59:59Z"}},
		{"America/Los_Angeles", "2026-12-17", // UTC-8
			[4]string{"2026-12-18T08:00:00Z", "2026-12-18T07:59:59Z", "2026-12-17T08:00:00Z", "2026-12-17T07:59:59Z"}},
		{"America/Toronto", "2026-11-01", // 25 hours long: UTC-4, then UTC-5
			[4]string{"2026-11-02T05:00:00Z", "2026-11-02T04:59:59Z", "2026-11-01T04:00:00Z", "2026-11-01T03:59:59Z"}},
	}
	for _, tt := range tests {
		t.Run(tt.zone, func(t *testing.T) {
			t.Parallel()
			type workout struct {
				ID        string `json:"id"`
				StartTime string `json:"start_time"`
				EndTime   string `json:"end_time"`
			}
			var workouts []workout
			for i, id := range []string{"after", "last second", "first second", "before"} {
				workouts = append(workouts, workout{id, tt.starts[i], tt.starts[i]})
			}
			body, err := json.Marshal(map[string]any{"page": 1, "page_count": 1, "workouts": workouts})
			require.NoError(t, err)
			server := newFakeAPI(t, respond(http.StatusOK, string(body)))
			c := newCLI(t, server.URL)
			c.env = []string{"TZ=" + tt.zone}

			res := c.run("workout", "list", "--since", tt.day, "--until", tt.day, "-o", "json")

			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			var got struct {
				Workouts []workout `json:"workouts"`
			}
			require.NoError(t, json.Unmarshal([]byte(res.stdout), &got))
			var ids []string
			for _, w := range got.Workouts {
				ids = append(ids, w.ID)
			}
			assert.Equal(t, []string{"last second", "first second"}, ids)
		})
	}
}

// workout events sends --since to the API, as local midnight in UTC.
func TestWorkoutEventsSinceIsLocalMidnight(t *testing.T) {
	for zone, want := range map[string]string{
		"Asia/Tokyo":          "2026-12-16T15:00:00Z",
		"America/Los_Angeles": "2026-12-17T08:00:00Z",
	} {
		t.Run(zone, func(t *testing.T) {
			t.Parallel()
			since := make(chan string, 1)
			server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
				since <- r.URL.Query().Get("since")
				respond(http.StatusOK, `{"page":1,"page_count":1,"events":[]}`)(w, r)
			})
			c := newCLI(t, server.URL)
			c.env = []string{"TZ=" + zone}

			res := c.run("workout", "events", "--since", "2026-12-17", "-o", "json")

			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			assert.Equal(t, want, <-since)
		})
	}
}
