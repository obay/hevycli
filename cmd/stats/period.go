package stats

import (
	"math"
	"time"

	"github.com/obay/hevycli/internal/cmdutil"
)

// periodStart returns noon on the first local day of the period named by
// --period, for a command that runs at now. The whole day is in the period:
// compare with inPeriod, not with the time itself. For "all" it returns the zero
// time, which is before every workout.
func periodStart(period string, now time.Time) (time.Time, error) {
	today := localNoon(now)
	switch period {
	case "week":
		return today.AddDate(0, 0, -7), nil
	case "month":
		return today.AddDate(0, -1, 0), nil
	case "year":
		return today.AddDate(-1, 0, 0), nil
	case "all":
		return time.Time{}, nil
	default:
		return time.Time{}, cmdutil.InvalidInputf("invalid period: %s (use week, month, year, or all)", period)
	}
}

// inPeriod reports whether t is in the period from start to end: on start's
// local day or later, and not after end. It compares days, because midnight
// does not exist on every day in every timezone.
func inPeriod(t, start, end time.Time) bool {
	return localDay(t) >= localDay(start) && !t.After(end)
}

// periodDays returns the number of local days from start to end, counting both.
func periodDays(start, end time.Time) int {
	// Round: a day is 23 or 25 hours long where clocks change.
	return int(math.Round(localNoon(end).Sub(localNoon(start)).Hours()/24)) + 1
}
