package stats

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/obay/hevycli/internal/api"
)

// withLocal pins time.Local for the duration of a test, so day bucketing does
// not depend on the machine's timezone.
func withLocal(t *testing.T, loc *time.Location) {
	t.Helper()
	orig := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = orig })
}

var (
	vancouver = time.FixedZone("UTC-8", -8*60*60)
	tokyo     = time.FixedZone("UTC+9", 9*60*60)
)

// workoutJSON is a workout in the shape GET /v1/workouts returns: times are
// RFC3339 in UTC.
func workoutJSON(id, start, end string) string {
	return `{
  "id": "` + id + `",
  "title": "Push",
  "description": "",
  "start_time": "` + start + `",
  "end_time": "` + end + `",
  "updated_at": "` + end + `",
  "created_at": "` + end + `",
  "exercises": [
    {
      "index": 0,
      "title": "Bench Press (Barbell)",
      "notes": "",
      "exercise_template_id": "79D0BB3A",
      "superset_id": null,
      "sets": [
        {"index": 0, "type": "normal", "weight_kg": 100, "reps": 5, "distance_meters": null, "duration_seconds": null, "rpe": null}
      ]
    }
  ]
}`
}

func decodeWorkouts(t *testing.T, raw ...string) []api.Workout {
	t.Helper()
	body := "["
	for i, r := range raw {
		if i > 0 {
			body += ","
		}
		body += r
	}
	body += "]"
	var ws []api.Workout
	if err := json.Unmarshal([]byte(body), &ws); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	return ws
}

// An evening workout west of UTC is already the next day in UTC; it must be
// bucketed on the user's local day.
func TestComputeProgress_BucketsByLocalDay(t *testing.T) {
	withLocal(t, vancouver)
	// 2024-12-18 03:30 UTC is 2024-12-17 19:30 in UTC-8.
	ws := decodeWorkouts(t, workoutJSON("w1", "2024-12-18T03:30:00Z", "2024-12-18T04:30:00Z"))

	start := time.Date(2024, 12, 1, 0, 0, 0, 0, vancouver)
	end := time.Date(2024, 12, 31, 0, 0, 0, 0, vancouver)
	got := computeProgress(ws, "bench", "weight", start, end)

	if len(got.DataPoints) != 1 {
		t.Fatalf("data points = %d, want 1", len(got.DataPoints))
	}
	if got.DataPoints[0].Date != "2024-12-17" {
		t.Errorf("data point date = %q, want local day 2024-12-17", got.DataPoints[0].Date)
	}
}

// An early-morning workout east of UTC is still the previous day in UTC; the
// PR date must be the user's local day.
func TestComputeRecords_DatesByLocalDay(t *testing.T) {
	withLocal(t, tokyo)
	// 2024-12-17 22:30 UTC is 2024-12-18 07:30 in UTC+9.
	ws := decodeWorkouts(t, workoutJSON("w1", "2024-12-17T22:30:00Z", "2024-12-17T23:30:00Z"))

	got := computeRecords(ws, "", 10)

	if len(got.PersonalRecords) == 0 {
		t.Fatal("no personal records")
	}
	for _, pr := range got.PersonalRecords {
		if pr.Date == nil || *pr.Date != "2024-12-18" {
			t.Errorf("%s record date is not the local day 2024-12-18: %+v", pr.RecordType, pr)
		}
	}
}

// Two workouts on consecutive local evenings fall on non-consecutive UTC days.
// The streaks must count local days, and "today" is the local today.
func TestComputeSummaryStats_StreaksByLocalDay(t *testing.T) {
	withLocal(t, vancouver)
	ws := decodeWorkouts(t,
		// 2024-12-15 15:00 local (UTC day 2024-12-15)
		workoutJSON("w1", "2024-12-15T23:00:00Z", "2024-12-16T00:00:00Z"),
		// 2024-12-16 20:00 local (UTC day 2024-12-17)
		workoutJSON("w2", "2024-12-17T04:00:00Z", "2024-12-17T05:00:00Z"),
	)

	start := time.Date(2024, 12, 9, 21, 0, 0, 0, vancouver)
	end := time.Date(2024, 12, 16, 21, 0, 0, 0, vancouver) // "now", local
	got := computeSummaryStats(ws, start, end)

	if got.Consistency.LongestStreakDays != 2 {
		t.Errorf("longest streak = %d, want 2 (local days 15 and 16)", got.Consistency.LongestStreakDays)
	}
	if got.Consistency.CurrentStreakDays != 2 {
		t.Errorf("current streak = %d, want 2 (local days 15 and 16)", got.Consistency.CurrentStreakDays)
	}
}

// HEV-38: a streak is current while its last workout was today or yesterday,
// in local days. Not having trained yet today must not reset it to 0.
func TestComputeSummaryStats_CurrentStreakTodayOrYesterday(t *testing.T) {
	withLocal(t, vancouver)
	// Workouts at 20:00 local: in UTC each one is already on the next day.
	evening := func(day int) string {
		start := time.Date(2024, 12, day, 20, 0, 0, 0, vancouver).UTC()
		return workoutJSON("w"+start.Format("02"), start.Format(time.RFC3339), start.Add(time.Hour).Format(time.RFC3339))
	}
	now := time.Date(2024, 12, 16, 21, 30, 0, 0, vancouver)

	tests := []struct {
		name string
		days []int // local days in December 2024; today is the 16th
		want int
	}{
		{"today only", []int{16}, 1},
		{"today and yesterday", []int{15, 16}, 2},
		{"yesterday only", []int{15}, 1},
		{"run ending yesterday", []int{13, 14, 15}, 3},
		{"run ending yesterday, after a gap", []int{11, 12, 14, 15}, 2},
		{"last workout two days ago", []int{13, 14}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var raw []string
			for _, d := range tt.days {
				raw = append(raw, evening(d))
			}
			got := computeSummaryStats(decodeWorkouts(t, raw...), now.AddDate(0, 0, -7), now)
			if got.Consistency.CurrentStreakDays != tt.want {
				t.Errorf("current streak = %d, want %d", got.Consistency.CurrentStreakDays, tt.want)
			}
		})
	}
}

// HEV-68: where clocks go forward at midnight, that day has no 00:00 to 01:00.
// A run in the first hour of the next day must still count it in the streak.
func TestComputeSummaryStats_CurrentStreakAcrossSkippedMidnight(t *testing.T) {
	zones := []struct {
		name    string
		skipped time.Time // the day whose midnight does not exist
	}{
		{"America/Havana", time.Date(2022, 3, 13, 0, 0, 0, 0, time.UTC)},
		{"America/Santiago", time.Date(2022, 9, 11, 0, 0, 0, 0, time.UTC)},
		{"America/Asuncion", time.Date(2022, 10, 2, 0, 0, 0, 0, time.UTC)},
	}
	runs := []struct {
		name     string
		days     int // consecutive days with a workout, the last one being lastDay
		lastDay  int // days after the skipped midnight
		todayAgo int // days from lastDay to the day of the run
	}{
		{"only the skipped day, yesterday", 1, 0, 1},
		{"ten days ending on the skipped day, yesterday", 10, 0, 1},
		{"ten days ending today, the day after", 10, 1, 0},
		{"ten days ending yesterday, further on", 10, 3, 1},
	}
	for _, z := range zones {
		loc, err := time.LoadLocation(z.name)
		if err != nil {
			t.Fatalf("load %s: %v", z.name, err)
		}
		y, m, d := z.skipped.Date()
		if h := time.Date(y, m, d, 0, 0, 0, 0, loc); h.Hour() == 0 && h.Day() == d {
			t.Fatalf("%s: midnight of %s exists, the case proves nothing", z.name, z.skipped.Format("2006-01-02"))
		}
		for _, r := range runs {
			t.Run(z.name+"/"+r.name, func(t *testing.T) {
				withLocal(t, loc)
				last := d + r.lastDay
				now := time.Date(y, m, last+r.todayAgo, 0, 5, 0, 0, loc)
				var raw []string
				for i := 0; i < r.days; i++ {
					start := time.Date(y, m, last-i, 18, 0, 0, 0, loc)
					if i == 0 && r.todayAgo == 0 {
						start = now.Add(-4 * time.Minute) // trained just after midnight
					}
					start = start.UTC()
					raw = append(raw, workoutJSON("w"+start.Format("0102"), start.Format(time.RFC3339), start.Add(time.Minute).Format(time.RFC3339)))
				}

				got := computeSummaryStats(decodeWorkouts(t, raw...), now.AddDate(0, -1, 0), now)

				if got.Consistency.CurrentStreakDays != r.days {
					t.Errorf("current streak = %d, want %d", got.Consistency.CurrentStreakDays, r.days)
				}
				if got.Consistency.LongestStreakDays != r.days {
					t.Errorf("longest streak = %d, want %d", got.Consistency.LongestStreakDays, r.days)
				}
			})
		}
	}
}
