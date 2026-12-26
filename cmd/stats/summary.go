package stats

import (
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
)

var (
	summaryPeriod string
)

var summaryCmd = &cobra.Command{
	Use:   "summary",
	Short: "Show workout summary statistics",
	Long: `Display summary statistics for your workouts over a specified period.

Periods, in whole local days:
  week    - Today and the 7 days before it
  month   - From the same date last month (default)
  year    - From the same date last year
  all     - From your first workout

If that month does not have the date, the period starts on the month's last day:
on March 31, month starts on February 28 or 29.

A streak counts in full when any of its days is in the period, even if it
started earlier.

A workout without a start or an end time counts as a workout, but not in the
average duration or the total time. Without a start time its day is unknown: it
counts only with --period all, and never in a streak.

Examples:
  hevycli stats summary                # Since this date last month
  hevycli stats summary --period week  # Today and the 7 days before it
  hevycli stats summary --period all   # All time statistics`,
	RunE: runSummary,
}

func init() {
	summaryCmd.Flags().StringVar(&summaryPeriod, "period", "month",
		"time period: week, month, year, all")
}

// SummaryStats holds computed statistics
type SummaryStats struct {
	Period struct {
		Start string `json:"start"`
		End   string `json:"end"`
	} `json:"period"`
	Workouts struct {
		Total                  int     `json:"total"`
		AverageDurationMinutes float64 `json:"average_duration_minutes"`
		TotalDurationHours     float64 `json:"total_duration_hours"`

		// unknownDuration is set when there are workouts, but none has a known
		// duration. JSON then has 0 for the average and the total.
		unknownDuration bool
	} `json:"workouts"`
	Volume struct {
		TotalKg           float64 `json:"total_kg"`
		AveragePerWorkout float64 `json:"average_per_workout_kg"`
	} `json:"volume"`
	Exercises struct {
		UniqueCount  int                 `json:"unique_count"`
		TotalSets    int                 `json:"total_sets"`
		MostFrequent []ExerciseFrequency `json:"most_frequent"`
	} `json:"exercises"`
	Consistency struct {
		WorkoutsPerWeek   float64 `json:"workouts_per_week"`
		LongestStreakDays int     `json:"longest_streak_days"`
		CurrentStreakDays int     `json:"current_streak_days"`
	} `json:"consistency"`
}

// ExerciseFrequency tracks exercise usage
type ExerciseFrequency struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

func runSummary(cmd *cobra.Command, args []string) error {
	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	// Determine output format
	outputFmt := cfg.Display.OutputFormat
	if cmd.Flags().Changed("output") {
		outputFmt, _ = cmd.Flags().GetString("output")
	}

	formatter := output.NewFormatter(output.Options{
		Format:  output.FormatType(outputFmt),
		NoColor: !cfg.Display.Color,
		Writer:  os.Stdout,
	})

	// Calculate date range based on period
	now := time.Now()
	startDate, err := periodStart(summaryPeriod, now)
	if err != nil {
		return err
	}

	// Fetch all workouts
	allWorkouts, err := fetchAllWorkouts(cmd, client, outputFmt)
	if err != nil {
		return err
	}

	// Compute statistics
	stats := computeSummaryStats(allWorkouts, startDate, now)

	// Format output
	if outputFmt == "json" {
		out, err := formatter.Format(stats)
		if err != nil {
			return err
		}
		fmt.Println(out)
	} else {
		printSummaryTable(stats, formatter)
	}

	return nil
}

// computeSummaryStats summarizes the workouts from start's local day, all of it,
// up to end. A zero start means the day of the first workout, or end's day when
// there is none. It takes the whole history, because a streak in the period can
// start before it.
//
// A workout without a start time has no known day: it counts only when start is
// zero, and moves neither the first day nor a streak.
func computeSummaryStats(history []api.Workout, start, end time.Time) SummaryStats {
	var workouts []api.Workout
	historyDates := make(map[string]bool)
	for _, w := range history {
		if w.StartTime.After(end) {
			continue
		}
		if !w.StartTime.IsZero() {
			historyDates[localDay(w.StartTime)] = true
		}
		if inPeriod(w.StartTime, start, end) {
			workouts = append(workouts, w)
		}
	}

	if start.IsZero() {
		start = end
		for _, w := range workouts {
			if !w.StartTime.IsZero() && w.StartTime.Before(start) {
				start = w.StartTime
			}
		}
	}

	var stats SummaryStats
	stats.Period.Start = localDay(start)
	stats.Period.End = localDay(end)
	stats.Workouts.Total = len(workouts)
	stats.Exercises.MostFrequent = []ExerciseFrequency{} // [] in JSON, not null

	if len(workouts) == 0 {
		return stats
	}

	// Calculate durations and volume
	var totalDurationMinutes float64
	var knownDurations int
	var totalVolumeKg float64
	exerciseCount := make(map[string]int)
	periodDates := make(map[string]bool)

	for _, w := range workouts {
		// Without a start or an end time the duration is unknown
		if !w.StartTime.IsZero() && !w.EndTime.IsZero() {
			totalDurationMinutes += w.Duration().Minutes()
			knownDurations++
		}

		// Track workout dates for streak calculation
		if !w.StartTime.IsZero() {
			periodDates[localDay(w.StartTime)] = true
		}

		// Process exercises
		for _, ex := range w.Exercises {
			exerciseCount[ex.Title]++
			stats.Exercises.TotalSets += len(ex.Sets)

			// Calculate volume (weight × reps)
			for _, set := range ex.Sets {
				if set.WeightKg != nil && set.Reps != nil {
					totalVolumeKg += *set.WeightKg * float64(*set.Reps)
				}
			}
		}
	}

	// Workout stats
	if knownDurations > 0 {
		stats.Workouts.AverageDurationMinutes = totalDurationMinutes / float64(knownDurations)
		stats.Workouts.TotalDurationHours = totalDurationMinutes / 60
	} else {
		stats.Workouts.unknownDuration = true
	}

	// Volume stats
	stats.Volume.TotalKg = totalVolumeKg
	stats.Volume.AveragePerWorkout = totalVolumeKg / float64(len(workouts))

	// Exercise stats
	stats.Exercises.UniqueCount = len(exerciseCount)

	// Most frequent exercises
	type kv struct {
		Name  string
		Count int
	}
	var sorted []kv
	for name, count := range exerciseCount {
		sorted = append(sorted, kv{name, count})
	}
	// Highest count first, ties by exercise name: map order is random.
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Count != sorted[j].Count {
			return sorted[i].Count > sorted[j].Count
		}
		return sorted[i].Name < sorted[j].Name
	})
	limit := 5
	if len(sorted) < limit {
		limit = len(sorted)
	}
	for i := 0; i < limit; i++ {
		stats.Exercises.MostFrequent = append(stats.Exercises.MostFrequent, ExerciseFrequency{
			Name:  sorted[i].Name,
			Count: sorted[i].Count,
		})
	}

	// Consistency stats
	// Count at least one week: a first workout today is 1 a week, not 7.
	weeks := max(float64(periodDays(start, end))/7, 1)
	stats.Consistency.WorkoutsPerWeek = float64(len(workouts)) / weeks

	// Calculate streaks
	stats.Consistency.LongestStreakDays, stats.Consistency.CurrentStreakDays = calculateStreaks(historyDates, periodDates, end)

	return stats
}

// calculateStreaks returns the longest streak with a day in periodDates, and
// the current streak. Both are counted over workoutDates, the days of the whole
// history, so neither is cut off where the period starts.
func calculateStreaks(workoutDates, periodDates map[string]bool, endDate time.Time) (longest, current int) {
	if len(workoutDates) == 0 {
		return 0, 0
	}

	// Convert to sorted slice of dates
	var dates []time.Time
	for dateStr := range workoutDates {
		t, err := time.Parse("2006-01-02", dateStr)
		if err == nil {
			dates = append(dates, t)
		}
	}
	sort.Slice(dates, func(i, j int) bool {
		return dates[i].Before(dates[j])
	})

	// Calculate longest streak
	streak := 0
	inPeriod := false
	longestStreak := 0

	for i, date := range dates {
		if i > 0 && date.Sub(dates[i-1]).Hours()/24 > 1 {
			streak = 0
			inPeriod = false
		}
		streak++
		inPeriod = inPeriod || periodDates[date.Format("2006-01-02")]
		if inPeriod && streak > longestStreak {
			longestStreak = streak
		}
	}

	// Calculate current streak (from today going back)
	noon := localNoon(endDate)
	today := localDay(noon)
	yesterday := localDay(noon.AddDate(0, 0, -1))

	if !workoutDates[today] && !workoutDates[yesterday] {
		return longestStreak, 0
	}

	// Not having trained yet today does not end a streak: count from yesterday.
	currentActiveStreak := 0
	checkDate := noon
	if !workoutDates[today] {
		checkDate = noon.AddDate(0, 0, -1)
	}
	for {
		dateStr := localDay(checkDate)
		if workoutDates[dateStr] {
			currentActiveStreak++
			checkDate = checkDate.AddDate(0, 0, -1)
		} else {
			break
		}
	}

	return longestStreak, currentActiveStreak
}

func printSummaryTable(stats SummaryStats, formatter output.Formatter) {
	fmt.Printf("\n📊 Workout Summary (%s to %s)\n\n", stats.Period.Start, stats.Period.End)

	// Workouts section
	fmt.Println("📅 Workouts")
	fmt.Printf("   Total workouts:      %d\n", stats.Workouts.Total)
	if stats.Workouts.unknownDuration {
		fmt.Println("   Average duration:    -")
		fmt.Println("   Total time:          -")
	} else {
		fmt.Printf("   Average duration:    %.0f min\n", stats.Workouts.AverageDurationMinutes)
		fmt.Printf("   Total time:          %.1f hours\n", stats.Workouts.TotalDurationHours)
	}

	// Volume section
	fmt.Println("\n💪 Volume")
	fmt.Printf("   Total volume:        %.0f kg\n", stats.Volume.TotalKg)
	fmt.Printf("   Avg per workout:     %.0f kg\n", stats.Volume.AveragePerWorkout)

	// Exercises section
	fmt.Println("\n🏋️ Exercises")
	fmt.Printf("   Unique exercises:    %d\n", stats.Exercises.UniqueCount)
	fmt.Printf("   Total sets:          %d\n", stats.Exercises.TotalSets)
	if len(stats.Exercises.MostFrequent) > 0 {
		fmt.Println("   Most frequent:")
		for i, ex := range stats.Exercises.MostFrequent {
			fmt.Printf("     %d. %s (%d)\n", i+1, output.Sanitize(ex.Name), ex.Count)
		}
	}

	// Consistency section
	fmt.Println("\n📈 Consistency")
	fmt.Printf("   Workouts/week:       %.1f\n", stats.Consistency.WorkoutsPerWeek)
	fmt.Printf("   Longest streak:      %d days\n", stats.Consistency.LongestStreakDays)
	fmt.Printf("   Current streak:      %d days\n", stats.Consistency.CurrentStreakDays)
	fmt.Println()
}
