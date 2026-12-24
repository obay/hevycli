package stats

import (
	"testing"
	"time"

	"github.com/obay/hevycli/internal/api"
)

// workoutAt is a one-hour workout that starts at the given time.
func workoutAt(start time.Time) string {
	start = start.UTC()
	return workoutJSON("w"+start.Format("0102T1504"), start.Format(time.RFC3339), start.Add(time.Hour).Format(time.RFC3339))
}

func mustPeriodStart(t *testing.T, period string, now time.Time) time.Time {
	t.Helper()
	start, err := periodStart(period, now)
	if err != nil {
		t.Fatalf("periodStart(%q): %v", period, err)
	}
	return start
}

// firstDays is the first day of each period for a run on 2026-12-23.
var firstDays = map[string]time.Time{
	"week":  time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC),
	"month": time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC),
	"year":  time.Date(2025, 12, 23, 0, 0, 0, 0, time.UTC),
}

// firstDayHistory holds workouts at both ends of the first local day of a
// period, and one a minute before that day.
func firstDayHistory(t *testing.T, first time.Time) []api.Workout {
	t.Helper()
	y, m, d := first.Date()
	return decodeWorkouts(t,
		workoutAt(time.Date(y, m, d-1, 23, 59, 0, 0, time.Local)),
		workoutAt(time.Date(y, m, d, 0, 0, 0, 0, time.Local)),
		workoutAt(time.Date(y, m, d, 9, 0, 0, 0, time.Local)),
		workoutAt(time.Date(y, m, d, 21, 0, 0, 0, time.Local)),
	)
}

// HEV-116: the header shows whole days, so every workout on the first day
// counts, whatever the time of day the command runs.
func TestComputeSummaryStats_CountsWholeFirstDay(t *testing.T) {
	for _, loc := range []*time.Location{vancouver, tokyo} {
		for period, first := range firstDays {
			for _, hour := range []int{0, 8, 20} {
				now := time.Date(2026, 12, 23, hour, 5, 0, 0, loc)
				t.Run(loc.String()+"/"+period+"/"+now.Format("15:04"), func(t *testing.T) {
					withLocal(t, loc)
					got := computeSummaryStats(firstDayHistory(t, first), mustPeriodStart(t, period, now), now)

					if want := first.Format("2006-01-02"); got.Period.Start != want {
						t.Errorf("period start = %s, want %s", got.Period.Start, want)
					}
					if got.Workouts.Total != 3 {
						t.Errorf("total workouts = %d, want the 3 on the first day", got.Workouts.Total)
					}
				})
			}
		}
	}
}

// HEV-116: a streak whose last day is the first day of the period counts.
func TestComputeSummaryStats_LongestStreakEndingOnFirstDay(t *testing.T) {
	withLocal(t, vancouver)
	var raw []string
	for d := 14; d <= 16; d++ {
		raw = append(raw, workoutAt(time.Date(2026, 12, d, 9, 0, 0, 0, vancouver)))
	}
	now := time.Date(2026, 12, 23, 20, 0, 0, 0, vancouver)

	got := computeSummaryStats(decodeWorkouts(t, raw...), mustPeriodStart(t, "week", now), now)

	if got.Consistency.LongestStreakDays != 3 {
		t.Errorf("longest streak = %d, want 3 (December 14 to 16)", got.Consistency.LongestStreakDays)
	}
}

// HEV-116: the weekly average is over the days the header shows, first and last
// included. Daily training is 7 workouts a week.
func TestComputeSummaryStats_WorkoutsPerWeekOverWholeDays(t *testing.T) {
	withLocal(t, vancouver)
	var raw []string
	for d := 16; d <= 23; d++ {
		raw = append(raw, workoutAt(time.Date(2026, 12, d, 6, 0, 0, 0, vancouver)))
	}
	for _, hour := range []int{8, 20} {
		now := time.Date(2026, 12, 23, hour, 0, 0, 0, vancouver)
		got := computeSummaryStats(decodeWorkouts(t, raw...), mustPeriodStart(t, "week", now), now)
		if got.Consistency.WorkoutsPerWeek != 7 {
			t.Errorf("at %d:00: workouts per week = %v, want 7", hour, got.Consistency.WorkoutsPerWeek)
		}
	}
}

// HEV-116: stats progress uses the same periods as stats summary.
func TestComputeProgress_CountsWholeFirstDay(t *testing.T) {
	withLocal(t, vancouver)
	now := time.Date(2026, 12, 23, 20, 0, 0, 0, vancouver)
	for period, first := range firstDays {
		t.Run(period, func(t *testing.T) {
			y, m, d := first.Date()
			ws := decodeWorkouts(t,
				workoutAt(time.Date(y, m, d-1, 23, 59, 0, 0, vancouver)),
				workoutAt(time.Date(y, m, d, 9, 0, 0, 0, vancouver)),
			)

			got := computeProgress(ws, "bench", "weight", mustPeriodStart(t, period, now), now)

			if len(got.DataPoints) != 1 || got.DataPoints[0].Date != first.Format("2006-01-02") {
				t.Errorf("data points = %+v, want only %s", got.DataPoints, first.Format("2006-01-02"))
			}
		})
	}
}

// HEV-116: a week after clocks went forward at midnight, the period still
// starts on that day, not on the day before.
func TestPeriodStart_DayWithoutMidnight(t *testing.T) {
	loc, err := time.LoadLocation("America/Havana")
	if err != nil {
		t.Fatalf("load location: %v", err)
	}
	withLocal(t, loc)
	now := time.Date(2022, 3, 20, 0, 5, 0, 0, loc)

	got := computeSummaryStats(nil, mustPeriodStart(t, "week", now), now)

	if got.Period.Start != "2022-03-13" {
		t.Errorf("period start = %s, want 2022-03-13", got.Period.Start)
	}
}

// HEV-174: all time starts at the first workout, wherever it is in the history,
// not at a fixed date long before it.
func TestComputeSummaryStats_AllStartsAtFirstWorkout(t *testing.T) {
	withLocal(t, vancouver)
	now := time.Date(2026, 12, 23, 20, 0, 0, 0, vancouver)
	// 4 workouts a week for the 52 weeks up to today, newest first as the API
	// returns them.
	var raw []string
	for week := 0; week < 52; week++ {
		for _, day := range []int{0, 2, 4, 6} {
			raw = append(raw, workoutAt(time.Date(2026, 12, 23-7*week-day, 18, 0, 0, 0, vancouver)))
		}
	}

	got := computeSummaryStats(decodeWorkouts(t, raw...), mustPeriodStart(t, "all", now), now)

	if got.Period.Start != "2025-12-25" || got.Period.End != "2026-12-23" {
		t.Errorf("period = %s to %s, want 2025-12-25 to 2026-12-23", got.Period.Start, got.Period.End)
	}
	if got.Workouts.Total != 208 {
		t.Errorf("total workouts = %d, want 208", got.Workouts.Total)
	}
	if got.Consistency.WorkoutsPerWeek != 4 {
		t.Errorf("workouts per week = %v, want 4", got.Consistency.WorkoutsPerWeek)
	}
}

// HEV-174: a history shorter than a week is not scaled up: one workout, today,
// is 1 a week and not 7.
func TestComputeSummaryStats_AllInFirstWeek(t *testing.T) {
	withLocal(t, vancouver)
	now := time.Date(2026, 12, 23, 20, 0, 0, 0, vancouver)

	got := computeSummaryStats(decodeWorkouts(t, workoutAt(now.Add(-2*time.Hour))), mustPeriodStart(t, "all", now), now)

	if got.Period.Start != "2026-12-23" {
		t.Errorf("period start = %s, want 2026-12-23", got.Period.Start)
	}
	if got.Consistency.WorkoutsPerWeek != 1 {
		t.Errorf("workouts per week = %v, want 1", got.Consistency.WorkoutsPerWeek)
	}
}

// HEV-174: without a workout, all time is only today.
func TestComputeSummaryStats_AllWithoutWorkouts(t *testing.T) {
	withLocal(t, vancouver)
	now := time.Date(2026, 12, 23, 20, 0, 0, 0, vancouver)

	got := computeSummaryStats(nil, mustPeriodStart(t, "all", now), now)

	if got.Period.Start != "2026-12-23" || got.Period.End != "2026-12-23" {
		t.Errorf("period = %s to %s, want 2026-12-23 for both", got.Period.Start, got.Period.End)
	}
}

// HEV-175: a period from the same date in an earlier month starts on that
// month's last day when the month is too short to have the date, not some days
// into the month after it.
func TestPeriodStart_DateMissingInEarlierMonth(t *testing.T) {
	withLocal(t, vancouver)
	tests := []struct {
		name, period, today, want string
	}{
		{"31st after February", "month", "2026-03-31", "2026-02-28"},
		{"29th after February", "month", "2026-03-29", "2026-02-28"},
		{"31st after a leap February", "month", "2028-03-31", "2028-02-29"},
		{"31st after a month of 30 days", "month", "2026-07-31", "2026-06-30"},
		{"leap day, a year back", "year", "2028-02-29", "2027-02-28"},
		{"last month has the date", "month", "2026-03-28", "2026-02-28"},
		{"across the new year", "month", "2026-01-31", "2025-12-31"},
		{"last year has the date", "year", "2026-03-31", "2025-03-31"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			today, err := time.ParseInLocation("2006-01-02", tt.today, vancouver)
			if err != nil {
				t.Fatal(err)
			}
			first, err := time.ParseInLocation("2006-01-02", tt.want, vancouver)
			if err != nil {
				t.Fatal(err)
			}
			now := today.Add(20 * time.Hour)
			ws := firstDayHistory(t, first)
			start := mustPeriodStart(t, tt.period, now)

			summary := computeSummaryStats(ws, start, now)
			if summary.Period.Start != tt.want {
				t.Errorf("summary starts on %s, want %s", summary.Period.Start, tt.want)
			}
			if summary.Workouts.Total != 3 {
				t.Errorf("summary counts %d workouts, want the 3 on %s", summary.Workouts.Total, tt.want)
			}

			progress := computeProgress(ws, "bench", "weight", start, now)
			if len(progress.DataPoints) == 0 || progress.DataPoints[0].Date != tt.want {
				t.Errorf("progress data points = %+v, want the first on %s", progress.DataPoints, tt.want)
			}
		})
	}
}
