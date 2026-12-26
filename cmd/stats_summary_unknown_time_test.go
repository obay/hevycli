package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// workoutWithTimes returns a workout as the API sends it, with one set of
// 100 kg for 5 reps. A time that is "" is left out of the JSON.
func workoutWithTimes(id, start, end string) string {
	times := ""
	if start != "" {
		times += fmt.Sprintf(`"start_time":%q,`, start)
	}
	if end != "" {
		times += fmt.Sprintf(`"end_time":%q,`, end)
	}
	return fmt.Sprintf(`{"id":%q,"title":"Push",%s"exercises":[{"title":"Squat","sets":[{"weight_kg":100,"reps":5}]}]}`, id, times)
}

// HEV-325: a workout without a start or an end time has an unknown duration.
// It counts as a workout, but not in the average or the total duration. Without
// a start time its day is unknown too, so it moves neither the start of the
// period nor a streak.
func TestStatsSummaryWithUnknownWorkoutTimes(t *testing.T) {
	now := time.Now().UTC()
	at := func(daysAgo int, plus time.Duration) string {
		return now.AddDate(0, 0, -daysAgo).Add(plus).Format(time.RFC3339)
	}
	firstDay := now.AddDate(0, 0, -5).Format("2006-01-02")
	const endDay = "the day it ends" // not today's date: midnight can pass during the test

	timed := workoutWithTimes("timed", at(5, 0), at(5, time.Hour))
	startOnly := workoutWithTimes("start-only", at(4, 0), "")
	endOnly := workoutWithTimes("end-only", "", at(3, 0))
	noTimes := workoutWithTimes("no-times", "", "")

	tests := []struct {
		name           string
		workouts       []string
		period         string
		total          int
		minutes, hours float64
		start          string // "" is not checked
		longest        int
		volume         float64
		human          []string
	}{
		{"start only, month", []string{startOnly, timed}, "month", 2, 60, 1, "", 2, 1000,
			[]string{"Average duration:    60 min\n", "Total time:          1.0 hours\n"}},
		{"start only, all", []string{startOnly, timed}, "all", 2, 60, 1, firstDay, 2, 1000,
			[]string{"Average duration:    60 min\n", "Total time:          1.0 hours\n"}},
		{"end only, all", []string{endOnly, timed}, "all", 2, 60, 1, firstDay, 1, 1000,
			[]string{"Average duration:    60 min\n", "Total time:          1.0 hours\n"}},
		{"no times, all", []string{noTimes, timed}, "all", 2, 60, 1, firstDay, 1, 1000,
			[]string{"Average duration:    60 min\n", "Total time:          1.0 hours\n"}},
		{"end only, month", []string{endOnly, timed}, "month", 1, 60, 1, "", 1, 500,
			[]string{"Total workouts:      1\n"}},
		{"no known duration", []string{startOnly}, "month", 1, 0, 0, "", 1, 500,
			[]string{"Average duration:    -\n", "Total time:          -\n"}},
		{"no known day", []string{endOnly, noTimes}, "all", 2, 0, 0, endDay, 0, 1000,
			[]string{"Average duration:    -\n", "Total time:          -\n", "Longest streak:      0 days\n"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			body := `{"page":1,"page_count":1,"workouts":[` + strings.Join(tt.workouts, ",") + `]}`
			c := newCLI(t, newFakeAPI(t, respond(http.StatusOK, body)).URL)
			c.env = []string{"TZ=UTC"}

			res := c.run("stats", "summary", "--period", tt.period, "-o", "json")

			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			var got struct {
				Period struct {
					Start string `json:"start"`
					End   string `json:"end"`
				} `json:"period"`
				Workouts struct {
					Total   int     `json:"total"`
					Average float64 `json:"average_duration_minutes"`
					Hours   float64 `json:"total_duration_hours"`
				} `json:"workouts"`
				Volume struct {
					Total float64 `json:"total_kg"`
				} `json:"volume"`
				Consistency struct {
					Longest int `json:"longest_streak_days"`
				} `json:"consistency"`
			}
			require.NoError(t, json.Unmarshal([]byte(res.stdout), &got))
			assert.Equal(t, tt.total, got.Workouts.Total, "total workouts")
			assert.InDelta(t, tt.minutes, got.Workouts.Average, 0.001, "average duration")
			assert.InDelta(t, tt.hours, got.Workouts.Hours, 0.001, "total duration")
			assert.InDelta(t, tt.volume, got.Volume.Total, 0.001, "volume")
			assert.Equal(t, tt.longest, got.Consistency.Longest, "longest streak")
			switch tt.start {
			case "":
			case endDay:
				assert.Equal(t, got.Period.End, got.Period.Start, "period start")
			default:
				assert.Equal(t, tt.start, got.Period.Start, "period start")
			}

			res = c.run("stats", "summary", "--period", tt.period, "-o", "table")

			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			for _, line := range tt.human {
				assert.Contains(t, res.stdout, line)
			}
		})
	}
}
