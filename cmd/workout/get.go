package workout

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/config"
	"github.com/obay/hevycli/internal/output"
)

var getCmd = &cobra.Command{
	Use:   "get <workout-id>",
	Short: "Get workout details",
	Long: `Get detailed information about a specific workout.

Examples:
  hevycli workout get abc123-def456    # Get workout by ID
  hevycli workout get abc123 -o json   # Output as JSON`,
	Args: cmdutil.RequireArgs(1, "<workout-id>"),
	RunE: runGet,
}

func runGet(cmd *cobra.Command, args []string) error {
	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	workoutID := args[0]
	if err := cmdutil.CheckID("workout", workoutID); err != nil {
		return err
	}

	workout, err := client.GetWorkout(workoutID)
	if err != nil {
		return fmt.Errorf("failed to fetch workout: %w", err)
	}

	printer := cmdutil.NewPrinter(cmd, cfg)

	if printer.Structured() {
		return printer.PrintRecord("workout", workout)
	}

	// Formatted output
	printWorkoutDetails(workout, cfg, printer.Formatter)

	return nil
}

func printWorkoutDetails(w *api.Workout, cfg *config.Config, formatter output.Formatter) {
	output.Printf("Workout: %s\n", output.Sanitize(w.Title))
	output.Printf("ID: %s\n", output.Sanitize(w.ID))
	output.Printf("Date: %s\n", output.LocalDate(w.StartTime, cfg.Display.DateFormat+" "+cfg.Display.TimeFormat))
	output.Printf("Duration: %s\n", workoutDuration(w))

	if w.Description != "" {
		output.Printf("Description: %s\n", output.SanitizeLines(w.Description))
	}

	output.Printf("\nExercises (%d):\n", len(w.Exercises))
	output.Println(strings.Repeat("-", 60))

	for i, ex := range w.Exercises {
		output.Printf("\n%d. %s\n", i+1, output.Sanitize(ex.Title))

		if ex.Notes != "" {
			output.Printf("   Notes: %s\n", output.SanitizeLines(ex.Notes))
		}

		// Print sets in a table
		table := output.NewSimpleTable([]string{"Set", "Type", "Weight", "Reps", "RPE"})

		for _, set := range ex.Sets {
			setNum := fmt.Sprintf("%d", set.Index+1)
			setType := string(set.SetType)

			weight := output.FormatWeight(set.WeightKg, cfg.Display.Units)

			reps := "-"
			if set.Reps != nil {
				reps = fmt.Sprintf("%d", *set.Reps)
			}

			rpe := "-"
			if set.RPE != nil {
				rpe = fmt.Sprintf("%.1f", *set.RPE)
			}

			table.AddRow(setNum, setType, weight, reps, rpe)
		}

		out, _ := formatter.Format(table)
		// Indent the table
		lines := strings.Split(out, "\n")
		for _, line := range lines {
			output.Printf("   %s\n", line)
		}
	}
}
