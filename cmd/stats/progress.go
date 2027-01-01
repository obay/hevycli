package stats

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
)

var (
	progressMetric string
	progressPeriod string
)

var progressCmd = &cobra.Command{
	Use:   "progress <exercise-name>",
	Short: "Track progress on a specific exercise",
	Long: `Analyze your progress on a specific exercise over time.

The name matches every exercise with it in its title, in any capitals: "squat" also takes
"Front Squat (Barbell)".

Metrics:
  weight   - Max weight used (default)
  volume   - Total volume (weight × reps)
  reps     - Most reps at the heaviest weight of the day
  1rm      - Estimated one-rep max (Brzycki formula)

Periods, in whole local days:
  week     - Today and the 7 days before it
  month    - From the same date last month
  year     - From the same date last year
  all      - All time (default)

If that month does not have the date, the period starts on the month's last day:
on March 31, month starts on February 28 or 29.

A workout without a start time is left out, because its day is unknown.`,
	Example: `  hevycli stats progress "Bench Press"                             # Heaviest weight of each day
  hevycli stats progress "Squat" --metric 1rm
  hevycli stats progress "Deadlift" --metric volume --period year`,
	Args: cmdutil.RequireArgs(1, "<exercise-name>"),
	RunE: runProgress,
}

func init() {
	progressCmd.Flags().StringVar(&progressMetric, "metric", "weight",
		"metric to track: weight, volume, reps, 1rm")
	progressCmd.Flags().StringVar(&progressPeriod, "period", "all",
		"time period: week, month, year, all")
}

// ProgressData holds exercise progress data
type ProgressData struct {
	Exercise   string           `json:"exercise"`
	Metric     string           `json:"metric"`
	Unit       string           `json:"unit"`
	DataPoints []ProgressPoint  `json:"data_points"`
	Analysis   ProgressAnalysis `json:"analysis"`
}

// ProgressPoint is a single data point
type ProgressPoint struct {
	Date  string  `json:"date"`
	Value float64 `json:"value"`
}

// ProgressAnalysis contains trend analysis
type ProgressAnalysis struct {
	StartingValue  float64 `json:"starting_value"`
	CurrentValue   float64 `json:"current_value"`
	AbsoluteChange float64 `json:"absolute_change"`
	PercentChange  float64 `json:"percent_change"`
	Trend          string  `json:"trend"`
}

func runProgress(cmd *cobra.Command, args []string) error {
	switch progressMetric {
	case "weight", "volume", "reps", "1rm":
	default:
		return cmdutil.InvalidInputf("invalid --metric %q: must be weight, volume, reps or 1rm", progressMetric)
	}

	now := time.Now()
	startDate, err := periodStart(progressPeriod, now)
	if err != nil {
		return err
	}

	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	exerciseName := args[0]

	printer := cmdutil.NewPrinter(cmd, cfg)

	// Fetch all workouts
	allWorkouts, err := fetchAllWorkouts(cmd, client, printer)
	if err != nil {
		return err
	}

	// Find matching exercises and compute metric
	progressData := computeProgress(allWorkouts, exerciseName, progressMetric, startDate, now)

	if len(progressData.DataPoints) == 0 {
		return cmdutil.WithNext(fmt.Errorf("no data found for exercise '%s'", exerciseName),
			cmdutil.Step(cmd, "stats records", nil, "--limit 100"),
			cmdutil.Step(cmd, "exercise search", []string{cmdutil.Quote(exerciseName)}))
	}

	if printer.Structured() {
		return printer.Print(progressData)
	}

	printProgressTable(progressData, printer)

	return nil
}

func computeProgress(workouts []api.Workout, exerciseName, metric string, start, end time.Time) ProgressData {
	var data ProgressData
	data.Metric = metric

	switch metric {
	case "1rm":
		data.Unit = "kg (estimated)"
	case "volume":
		data.Unit = "kg"
	case "reps":
		data.Unit = "reps"
	default:
		data.Unit = "kg"
	}

	// Collect data points by date
	dateValues := make(map[string]float64)
	heaviest := make(map[string]float64) // for reps: the weight behind each date's value
	var matchedExercise string

	for _, w := range workouts {
		// Without a start time the day is unknown, so there is no point to plot
		if w.StartTime.IsZero() || !inPeriod(w.StartTime, start, end) {
			continue
		}

		dateStr := localDay(w.StartTime)

		for _, ex := range w.Exercises {
			// Case-insensitive partial match
			if !strings.Contains(strings.ToLower(ex.Title), strings.ToLower(exerciseName)) {
				continue
			}

			if matchedExercise == "" {
				matchedExercise = ex.Title
			}

			var value float64
			switch metric {
			case "weight":
				value = computeMaxWeight(ex.Sets)
			case "volume":
				value = computeVolume(ex.Sets)
			case "reps":
				var weight float64
				value, weight = computeRepsAtHeaviest(ex.Sets)
				if value == 0 || weight < heaviest[dateStr] {
					continue
				}
				if weight > heaviest[dateStr] {
					// A heavier set replaces the date's value, even with fewer reps
					heaviest[dateStr] = weight
					dateValues[dateStr] = value
				}
			case "1rm":
				value = computeEstimated1RM(ex.Sets)
			}

			// Keep the best value for each date
			if value > dateValues[dateStr] {
				dateValues[dateStr] = value
			}
		}
	}

	data.Exercise = matchedExercise
	if data.Exercise == "" {
		data.Exercise = exerciseName
	}

	// Convert to sorted data points
	var dates []string
	for date := range dateValues {
		dates = append(dates, date)
	}
	sort.Strings(dates)

	for _, date := range dates {
		data.DataPoints = append(data.DataPoints, ProgressPoint{
			Date:  date,
			Value: math.Round(dateValues[date]*100) / 100,
		})
	}

	// Compute analysis
	if len(data.DataPoints) >= 2 {
		first := data.DataPoints[0].Value
		last := data.DataPoints[len(data.DataPoints)-1].Value

		data.Analysis.StartingValue = first
		data.Analysis.CurrentValue = last
		data.Analysis.AbsoluteChange = math.Round((last-first)*100) / 100

		if first > 0 {
			data.Analysis.PercentChange = math.Round((last-first)/first*10000) / 100
		}

		if last > first {
			data.Analysis.Trend = "increasing"
		} else if last < first {
			data.Analysis.Trend = "decreasing"
		} else {
			data.Analysis.Trend = "stable"
		}
	} else if len(data.DataPoints) == 1 {
		data.Analysis.StartingValue = data.DataPoints[0].Value
		data.Analysis.CurrentValue = data.DataPoints[0].Value
		data.Analysis.Trend = "insufficient_data"
	}

	return data
}

func computeMaxWeight(sets []api.Set) float64 {
	var maxWeight float64
	for _, set := range sets {
		if set.WeightKg != nil && *set.WeightKg > maxWeight {
			maxWeight = *set.WeightKg
		}
	}
	return maxWeight
}

func computeVolume(sets []api.Set) float64 {
	var volume float64
	for _, set := range sets {
		if set.WeightKg != nil && set.Reps != nil {
			volume += *set.WeightKg * float64(*set.Reps)
		}
	}
	return volume
}

// computeRepsAtHeaviest returns the most reps done at the heaviest weight, and
// that weight. A set without a weight, as in a bodyweight exercise, counts as
// 0 kg. A set without reps does not count.
func computeRepsAtHeaviest(sets []api.Set) (reps, weight float64) {
	for _, set := range sets {
		if set.Reps == nil || *set.Reps == 0 {
			continue
		}
		var w float64
		if set.WeightKg != nil {
			w = *set.WeightKg
		}
		r := float64(*set.Reps)
		if w > weight {
			reps, weight = r, w
		} else if w == weight {
			reps = max(reps, r)
		}
	}
	return reps, weight
}

// computeEstimated1RM uses the Brzycki formula: 1RM = weight × (36 / (37 - reps))
func computeEstimated1RM(sets []api.Set) float64 {
	var max1RM float64
	for _, set := range sets {
		if set.WeightKg == nil || set.Reps == nil || *set.Reps == 0 {
			continue
		}
		weight := *set.WeightKg
		reps := *set.Reps

		// Brzycki formula works best for reps <= 10
		if reps > 10 {
			continue
		}

		estimated := weight * (36.0 / (37.0 - float64(reps)))
		if estimated > max1RM {
			max1RM = estimated
		}
	}
	return max1RM
}

func printProgressTable(data ProgressData, printer cmdutil.Printer) {
	output.Printf("\n📈 Progress: %s\n", output.Sanitize(data.Exercise))
	output.Printf("   Metric: %s (%s)\n\n", data.Metric, data.Unit)

	// Show data points
	output.Println("   Date         Value")
	output.Println("   ──────────────────────")
	for _, dp := range data.DataPoints {
		output.Printf("   %s    %s\n", dp.Date, printer.Decimal(dp.Value))
	}

	// Show analysis
	onePoint := data.Analysis.Trend == "insufficient_data"
	if printer.Human() || !onePoint {
		output.Println("\n   📊 Analysis")
		output.Printf("   Starting:    %s %s\n", printer.Decimal(data.Analysis.StartingValue), data.Unit)
		output.Printf("   Current:     %s %s\n", printer.Decimal(data.Analysis.CurrentValue), data.Unit)

		changeSign := ""
		if data.Analysis.AbsoluteChange > 0 {
			changeSign = "+"
		}
		output.Printf("   Change:      %s%s (%s%s%%)\n",
			changeSign, printer.Decimal(data.Analysis.AbsoluteChange),
			changeSign, printer.Decimal(data.Analysis.PercentChange))

		trendEmoji := "➡️"
		switch data.Analysis.Trend {
		case "increasing":
			trendEmoji = "📈"
		case "decreasing":
			trendEmoji = "📉"
		}
		output.Printf("   Trend:       %s %s\n", trendEmoji, strings.ReplaceAll(data.Analysis.Trend, "_", " "))
	}
	output.Println()
}
