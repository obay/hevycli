package stats

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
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

// workoutsPageSize is the largest pageSize GET /workouts accepts.
const workoutsPageSize = 10

// fetchAllWorkouts returns every workout, each one once. That can take a while,
// so it first says so on stderr, except with --quiet, or with output for programs,
// where stderr must hold nothing but an error in JSON if the request fails.
func fetchAllWorkouts(cmd *cobra.Command, client *api.Client, printer cmdutil.Printer) ([]api.Workout, error) {
	quiet, _ := cmd.Flags().GetBool("quiet")
	if !quiet && !printer.Structured() {
		fmt.Fprintln(os.Stderr, "Fetching workout data...")
	}

	workouts, err := cmdutil.FetchAllPages(func(page int) ([]api.Workout, int, int, error) {
		resp, err := client.GetWorkouts(page, workoutsPageSize)
		if err != nil {
			return nil, 0, 0, err
		}
		return resp.Workouts, resp.Page, resp.PageCount, nil
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch workouts: %w", err)
	}
	// A workout saved between requests can shift one onto the next page.
	return cmdutil.DedupByID(workouts, func(w api.Workout) string { return w.ID }), nil
}
