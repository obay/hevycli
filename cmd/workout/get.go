package workout

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
)

var getCmd = &cobra.Command{
	Use:   "get <workout-id>",
	Short: "Get workout details",
	Long: `Get detailed information about a specific workout.

With -o json it is the file that "workout update" takes, once "is_private" is added.`,
	Example: `  hevycli workout get <workout-id>                         # Get workout by ID
  hevycli workout get <workout-id> -o json > workout.json  # A file to edit and send back`,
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
	printWorkoutDetails(workout, printer)

	return nil
}

func printWorkoutDetails(w *api.Workout, printer cmdutil.Printer) {
	output.Printf("Workout: %s\n", output.Sanitize(w.Title))
	output.Printf("ID: %s\n", output.Sanitize(w.ID))
	output.Printf("Date: %s\n", printer.Time(w.StartTime))
	output.Printf("Duration: %s\n", workoutDuration(w))
	printer.PrintTime("End", w.EndTime)
	printWorkoutOrigin(w, printer)

	if w.Description != "" {
		output.Printf("Description: %s\n", output.SanitizeLines(w.Description))
	}

	output.Printf("\nExercises (%d):\n", len(w.Exercises))
	output.Println(strings.Repeat("-", 60))
	printer.PrintExercises(w.Exercises, false)
}

// printSavedWorkout prints a workout that Hevy has just saved.
func printSavedWorkout(w *api.Workout, printer cmdutil.Printer) {
	output.Printf("ID: %s\n", output.Sanitize(w.ID))
	output.Printf("Title: %s\n", output.Sanitize(w.Title))
	output.Printf("Start: %s\n", output.LocalDate(w.StartTime, time.RFC3339))
	output.Printf("End: %s\n", output.LocalDate(w.EndTime, time.RFC3339))
	printWorkoutOrigin(w, printer)
	printer.PrintText("Description", w.Description)
	output.Printf("Exercises: %d\n", len(w.Exercises))
	if printer.Human() {
		printer.PrintExercises(w.Exercises, false)
	}
}

func printWorkoutOrigin(w *api.Workout, printer cmdutil.Printer) {
	if w.RoutineID != nil {
		printer.PrintText("Routine", *w.RoutineID)
	}
	printer.PrintTime("Created", w.CreatedAt)
	printer.PrintTime("Updated", w.UpdatedAt)
}
