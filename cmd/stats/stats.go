package stats

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
)

// Cmd is the stats command
var Cmd = &cobra.Command{
	Use:   "stats",
	Short: "View workout analytics and statistics",
	Long: `Analyze your workout data with summary statistics, progress tracking, and personal records.

Examples:
  hevycli stats summary                    # Monthly workout summary
  hevycli stats summary --period week      # Weekly summary
  hevycli stats progress "Bench Press"     # Track bench press progress
  hevycli stats records                    # View personal records`,
}

func init() {
	Cmd.AddCommand(summaryCmd)
	Cmd.AddCommand(progressCmd)
	Cmd.AddCommand(recordsCmd)
}

// fetchAllWorkouts returns every workout. That can take a while, so it first
// says so on stderr, except with --quiet, or with JSON output, where stderr
// must hold nothing but the JSON error if the request fails.
func fetchAllWorkouts(cmd *cobra.Command, client *api.Client, outputFmt string) ([]api.Workout, error) {
	quiet, _ := cmd.Flags().GetBool("quiet")
	if !quiet && outputFmt != "json" {
		fmt.Fprintln(os.Stderr, "Fetching workout data...")
	}

	workouts, err := client.GetAllWorkouts()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch workouts: %w", err)
	}
	return workouts, nil
}
