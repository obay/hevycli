package workout

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

func workoutAt(id string, start time.Time) api.Workout {
	return api.Workout{ID: id, StartTime: start, EndTime: start.Add(time.Hour)}
}

func ids(ws []api.Workout) []string {
	out := []string{}
	for _, w := range ws {
		out = append(out, w.ID)
	}
	return out
}

// HEV-21: the Date column shows the local day, so --since must start at local
// midnight. In Tokyo, 2026-12-16 23:30Z is 08:30 on 2026-12-17.
func TestListSince_UsesLocalDay(t *testing.T) {
	withLocal(t, time.FixedZone("JST", 9*60*60))

	workouts := []api.Workout{
		workoutAt("morning-17th-local", time.Date(2026, 12, 16, 23, 30, 0, 0, time.UTC)),
		workoutAt("evening-16th-local", time.Date(2026, 12, 16, 14, 0, 0, 0, time.UTC)),
	}

	since, until, err := parseDateRange("2026-12-17", "")
	require.NoError(t, err)

	assert.Equal(t, []string{"morning-17th-local"}, ids(filterByDate(workouts, since, until)))
}

// HEV-21: west of UTC, an evening workout belongs to the local day it is shown on.
// In UTC-8, 2026-12-18 03:00Z is 19:00 on 2026-12-17.
func TestListUntil_UsesLocalDay(t *testing.T) {
	withLocal(t, time.FixedZone("PST", -8*60*60))

	workouts := []api.Workout{
		workoutAt("evening-17th-local", time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)),
		workoutAt("early-18th-local", time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)),
		workoutAt("midnight-18th-local", time.Date(2026, 12, 18, 8, 0, 0, 0, time.UTC)),
	}

	since, until, err := parseDateRange("", "2026-12-17")
	require.NoError(t, err)

	assert.Equal(t, []string{"evening-17th-local"}, ids(filterByDate(workouts, since, until)))
}

// HEV-21: --until covers the whole local day even when that day is 25 hours
// long (end of daylight saving time in Toronto, 2026-11-01).
func TestListUntil_CoversWholeLocalDayAcrossDST(t *testing.T) {
	loc, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Skipf("tz database unavailable: %v", err)
	}
	withLocal(t, loc)

	late := time.Date(2026, 11, 1, 23, 30, 0, 0, loc) // 2026-11-02 04:30Z
	workouts := []api.Workout{workoutAt("late-1st-local", late)}

	since, until, err := parseDateRange("", "2026-11-01")
	require.NoError(t, err)

	assert.Equal(t, []string{"late-1st-local"}, ids(filterByDate(workouts, since, until)))
}

// HEV-21: an unparsable --since or --until is an error, not a silently
// ignored filter.
func TestParseDateRange_RejectsBadDates(t *testing.T) {
	_, _, err := parseDateRange("2026-13-01", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--since")

	_, _, err = parseDateRange("", "17/12/2026")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--until")
}

// HEV-21: workout events --since starts at local midnight; the instant sent
// to the API is that local midnight, expressed in UTC.
func TestEventsSince_UsesLocalMidnight(t *testing.T) {
	withLocal(t, time.FixedZone("JST", 9*60*60))

	got, err := parseLocalDate("since", "2026-12-17")
	require.NoError(t, err)

	assert.True(t, got.Equal(time.Date(2026, 12, 16, 15, 0, 0, 0, time.UTC)), "got %s", got.UTC())
}

func TestEventsSince_RejectsBadDate(t *testing.T) {
	_, err := parseLocalDate("since", "yesterday")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--since")
}
