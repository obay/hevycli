package workout

import (
	"fmt"
	"time"

	"github.com/obay/hevycli/internal/api"
)

const dateLayout = "2006-01-02"

// parseLocalDate parses a YYYY-MM-DD flag value as midnight in the local
// timezone, the same day the human output shows.
func parseLocalDate(flag, value string) (time.Time, error) {
	t, err := time.ParseInLocation(dateLayout, value, time.Local)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid --%s date %q, use YYYY-MM-DD", flag, value)
	}
	return t, nil
}

// parseDateRange turns --since and --until into [since, until) bounds in
// local time. An empty value leaves its bound zero (unset). until is the
// local midnight after the given day, so the whole day is included even when
// it is not 24 hours long.
func parseDateRange(sinceValue, untilValue string) (since, until time.Time, err error) {
	if sinceValue != "" {
		if since, err = parseLocalDate("since", sinceValue); err != nil {
			return time.Time{}, time.Time{}, err
		}
	}
	if untilValue != "" {
		day, err := parseLocalDate("until", untilValue)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		until = day.AddDate(0, 0, 1)
	}
	return since, until, nil
}

// filterByDate keeps workouts starting in [since, until). A zero bound is unset.
func filterByDate(workouts []api.Workout, since, until time.Time) []api.Workout {
	var filtered []api.Workout
	for _, w := range workouts {
		if !since.IsZero() && w.StartTime.Before(since) {
			continue
		}
		if !until.IsZero() && !w.StartTime.Before(until) {
			continue
		}
		filtered = append(filtered, w)
	}
	return filtered
}
