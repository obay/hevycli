package stats

import "time"

// localDay returns the calendar day t falls on in the user's local timezone,
// as YYYY-MM-DD. Workouts are bucketed, dated and counted in streaks by this
// day, not by the UTC day the API timestamps carry.
func localDay(t time.Time) string {
	return t.Local().Format("2006-01-02")
}
