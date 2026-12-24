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

// dailyWorkouts returns a GET /v1/workouts body with one workout a day, for
// each [newest, oldest] range of days ago.
func dailyWorkouts(ranges ...[2]int) string {
	// A minute ago, so that today's workout is already in the past. Should
	// midnight pass during the test, it becomes yesterday's and the streak holds.
	now := time.Now().UTC()
	latest := now.Add(-time.Minute)
	if midnight := now.Truncate(24 * time.Hour); latest.Before(midnight) {
		latest = midnight // still today, in the first minute of the day
	}
	var workouts []string
	for _, r := range ranges {
		for ago := r[0]; ago <= r[1]; ago++ {
			start := latest.Add(-time.Duration(ago) * 24 * time.Hour)
			workouts = append(workouts, fmt.Sprintf(
				`{"id":"w%d","title":"Push","start_time":%q,"end_time":%q,"exercises":[]}`,
				ago, start.Format(time.RFC3339), start.Add(time.Second).Format(time.RFC3339)))
		}
	}
	return `{"page":1,"page_count":1,"workouts":[` + strings.Join(workouts, ",") + `]}`
}

// HEV-69: --period chooses which streaks count, and never shortens one. A
// streak with a day in the period counts in full, also its days before it.
func TestStatsSummaryStreaksAreNotCutAtThePeriod(t *testing.T) {
	unbroken := [][2]int{{0, 59}}                    // 60 days up to today
	broken := [][2]int{{0, 2}, {20, 39}, {100, 129}} // 3, 20 and 30 days
	lapsed := [][2]int{{20, 39}}                     // 20 days, over by now
	const month, week, year, all = "month", "week", "year", "all"

	tests := []struct {
		name             string
		days             [][2]int
		period           string // "" is the default
		longest, current int
	}{
		{"current streak older than a month, default period", unbroken, "", 60, 60},
		{"current streak older than a week", unbroken, week, 60, 60},
		{"current streak within a year", unbroken, year, 60, 60},
		{"current streak, all time", unbroken, all, 60, 60},
		{"longest streak reaches into the month", broken, month, 20, 3},
		{"longer streaks before the week do not count", broken, week, 3, 3},
		{"longest streak within the year", broken, year, 30, 3},
		{"past streak reaches into the month", lapsed, month, 20, 0},
		{"no workout in the week", lapsed, week, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := newCLI(t, newFakeAPI(t, respond(http.StatusOK, dailyWorkouts(tt.days...))).URL)
			c.env = []string{"TZ=UTC"}
			args := []string{"stats", "summary", "-o", "json"}
			if tt.period != "" {
				args = append(args, "--period", tt.period)
			}

			res := c.run(args...)

			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			var got struct {
				Consistency struct {
					Longest int `json:"longest_streak_days"`
					Current int `json:"current_streak_days"`
				} `json:"consistency"`
			}
			require.NoError(t, json.Unmarshal([]byte(res.stdout), &got))
			assert.Equal(t, tt.longest, got.Consistency.Longest, "longest streak")
			assert.Equal(t, tt.current, got.Consistency.Current, "current streak")
		})
	}
}

// Only the streaks look past the period; every other number stays inside it. A
// week is today and the 7 days before it, all of each day (HEV-116).
func TestStatsSummaryTotalsStayInsideThePeriod(t *testing.T) {
	c := newCLI(t, newFakeAPI(t, respond(http.StatusOK, dailyWorkouts([2]int{0, 59}))).URL)
	c.env = []string{"TZ=UTC"}

	res := c.run("stats", "summary", "--period", "week")

	require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	assert.Contains(t, res.stdout, "Total workouts:      8\n")
	assert.Contains(t, res.stdout, "Workouts/week:       7.0\n")
}
