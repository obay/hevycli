package cmd

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// squatWorkout returns a workout with one squat set of 5 reps. startTime is the
// JSON of the start_time field with its comma, or "" to leave the field out.
func squatWorkout(id, startTime, weight string) string {
	return `{"id":"` + id + `","title":"Legs",` + startTime +
		`"exercises":[{"title":"Squat","sets":[{"type":"normal","weight_kg":` + weight + `,"reps":5}]}]}`
}

const (
	startAbsent = ``
	startNull   = `"start_time":null,`
	startDec1   = `"start_time":"2026-12-01T12:00:00Z",`
	startDec2   = `"start_time":"2026-12-02T12:00:00Z",`
)

func newStatsCLI(t *testing.T, tz string, workouts ...string) *cli {
	t.Helper()
	server := newFakeAPI(t, respond(http.StatusOK,
		`{"page":1,"page_count":1,"workouts":[`+strings.Join(workouts, ",")+`]}`))
	c := newCLI(t, server.URL)
	c.env = []string{"TZ=" + tz}
	return c
}

// HEV-345: a record from a workout without a start time still counts, but its
// day is unknown: "-" in the table, not a date in the year 0 or 1. HEV-386: JSON
// leaves the date out, as it does every other time the API did not send.
func TestStatsRecordsWithoutStartTimeHaveNoDate(t *testing.T) {
	for name, start := range map[string]string{"absent": startAbsent, "null": startNull} {
		for _, tz := range []string{"UTC", "America/Vancouver"} {
			t.Run(name+", "+tz, func(t *testing.T) {
				t.Parallel()
				c := newStatsCLI(t, tz, squatWorkout("undated", start, "150"), squatWorkout("dated", startDec1, "100"))

				res := c.run("stats", "records", "-o", "json")

				require.Zero(t, res.exitCode, res.stderr)
				var got struct {
					PersonalRecords []map[string]any `json:"personal_records"`
				}
				require.NoError(t, json.Unmarshal([]byte(res.stdout), &got), res.stdout)
				require.Len(t, got.PersonalRecords, 2)
				for _, r := range got.PersonalRecords {
					assert.Equal(t, "undated", r["workout_id"])
					assert.NotContains(t, r, "date")
				}

				res = c.run("stats", "records", "-o", "table")

				require.Zero(t, res.exitCode, res.stderr)
				assert.Contains(t, res.stdout, "150.0 kg × 5  -\n")
				assert.Regexp(t, `(?m)^   Squat +est\. 1RM .* -$`, res.stdout)
			})
		}
	}
}

// HEV-345: a workout without a start time has no place on a timeline. It used to
// sort first, so it became the starting value and turned the trend around.
func TestStatsProgressLeavesOutWorkoutsWithoutStartTime(t *testing.T) {
	for name, start := range map[string]string{"absent": startAbsent, "null": startNull} {
		for _, metric := range []string{"weight", "volume", "reps", "1rm"} {
			t.Run(name+", "+metric, func(t *testing.T) {
				t.Parallel()
				dated := []string{squatWorkout("w2", startDec2, "110"), squatWorkout("w1", startDec1, "100")}
				args := []string{"stats", "progress", "Squat", "--period", "all", "--metric", metric, "-o"}
				want := newStatsCLI(t, "UTC", dated...)
				got := newStatsCLI(t, "UTC", append(dated, squatWorkout("undated", start, "150"))...)

				for _, format := range []string{"json", "table"} {
					wantRes, gotRes := want.run(append(args, format)...), got.run(append(args, format)...)

					require.Zero(t, wantRes.exitCode, wantRes.stderr)
					require.Zero(t, gotRes.exitCode, gotRes.stderr)
					assert.Contains(t, wantRes.stdout, "2026-12-01")
					assert.Equal(t, wantRes.stdout, gotRes.stdout)
				}
			})
		}
	}
}

// HEV-345: when no matching workout has a start time there is nothing to show
// over time: the command says so instead of showing a date in the year 1.
func TestStatsProgressWithOnlyUndatedWorkouts(t *testing.T) {
	c := newStatsCLI(t, "UTC", squatWorkout("undated", startAbsent, "150"))

	res := c.run("stats", "progress", "Squat", "-o", "table")

	assert.Equal(t, 1, res.exitCode)
	assert.Contains(t, res.stderr, "no data found for exercise 'Squat'")
	assert.NotContains(t, res.stdout, "0001-01-01")
}
