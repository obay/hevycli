package stats

import (
	"fmt"
	"time"
)

// periodStart returns where the period named by --period starts, for a command
// that runs at now.
func periodStart(period string, now time.Time) (time.Time, error) {
	switch period {
	case "week":
		return now.AddDate(0, 0, -7), nil
	case "month":
		return now.AddDate(0, -1, 0), nil
	case "year":
		return now.AddDate(-1, 0, 0), nil
	case "all":
		return time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local), nil
	default:
		return time.Time{}, fmt.Errorf("invalid period: %s (use week, month, year, or all)", period)
	}
}
