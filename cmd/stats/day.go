package stats

import "time"

// localDay returns the calendar day t falls on in the user's local timezone,
// as YYYY-MM-DD. Workouts are bucketed, dated and counted in streaks by this
// day, not by the UTC day the API timestamps carry.
func localDay(t time.Time) string {
	return t.Local().Format("2006-01-02")
}

// localNoon returns 12:00 on t's local calendar day. Step from day to day with
// AddDate from here, not from t: where clocks go forward at midnight, a time
// shortly after midnight does not exist on that day, and AddDate can return one
// on the day before, which skips the day.
func localNoon(t time.Time) time.Time {
	y, m, d := t.Local().Date()
	return time.Date(y, m, d, 12, 0, 0, 0, time.Local)
}
