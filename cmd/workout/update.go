package workout

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
)

var (
	updateTitle string
)

var updateCmd = &cobra.Command{
	Use:   "update <workout-id>",
	Short: "Update an existing workout",
	Long: `Update an existing workout from a JSON file.

The JSON file should contain the updated workout data in the following format:
{
  "workout": {
    "title": "Updated Workout Title",
    "description": "Updated description",
    "start_time": "2024-01-15T09:00:00Z",
    "end_time": "2024-01-15T10:30:00Z",
    "is_private": false,
    "exercises": [...]
  }
}

"is_private" is required. The Hevy API makes a workout public when it is
omitted, and "workout get" does not return it, so set it explicitly.

The file can also hold the workout alone, without the outer "workout" key, as
"hevycli workout get <workout-id> -o json" prints it.
It then needs "start_time" and "end_time", and "is_private" as above. A routine is refused.

An exercise's "pinned_notes" is a list of its notes, in order:
  "pinned_notes": [{"content": "Elbows tucked"}, {"content": "Pause on the chest"}]
Hevy then ignores the older "notes" field, which holds a single note. An empty
list removes the exercise's notes.

"workout get" prints both fields. To change the notes, edit "pinned_notes" and remove
"notes". When a file has both and their text differs, the update stops and sends
nothing.

Examples:
  hevycli workout update <id> --file workout.json          # Update from JSON file
  hevycli workout update <id> --file - < workout.json      # Read standard input
  hevycli workout update <id> --file workout.json -o json  # Output as JSON`,
	Args: cmdutil.RequireArgs(1, "<workout-id>"),
	RunE: runUpdate,
}

func init() {
	updateCmd.Flags().StringP("file", "f", "", "JSON file with workout data, or - for standard input (required)")
	updateCmd.Flags().StringVar(&updateTitle, "title", "", "Update workout title (overrides file)")
	cobra.CheckErr(updateCmd.MarkFlagRequired("file"))
}

func runUpdate(cmd *cobra.Command, args []string) error {
	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	workoutID := args[0]
	if err := cmdutil.CheckID("workout", workoutID); err != nil {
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

	// Read workout data from file
	data, err := cmdutil.ReadInputFile(cmd)
	if err != nil {
		return err
	}

	var req api.UpdateWorkoutRequest
	if err := cmdutil.ParseRecord("workout", data, &req, &req.Workout); err != nil {
		return err
	}
	if err := validateWorkoutUpdate(&req); err != nil {
		return err
	}

	// Override title if provided
	if updateTitle != "" {
		req.Workout.Title = updateTitle
	}

	req.Workout.Title, err = cmdutil.CleanTitle("workout", req.Workout.Title)
	if err != nil {
		return err
	}

	for i, e := range req.Workout.Exercises {
		if err := cmdutil.CheckNotes(i, e.Notes, e.PinnedNotes); err != nil {
			return err
		}
	}

	// Update the workout
	workout, err := client.UpdateWorkout(workoutID, &req)
	if err != nil {
		return fmt.Errorf("failed to update workout: %w", err)
	}

	// Format output
	if outputFmt == "json" {
		out, err := formatter.Format(workout)
		if err != nil {
			return err
		}
		fmt.Println(out)
	} else {
		fmt.Println("Workout updated successfully!")
		fmt.Printf("ID: %s\n", output.Sanitize(workout.ID))
		fmt.Printf("Title: %s\n", output.Sanitize(workout.Title))
		fmt.Printf("Start: %s\n", output.LocalDate(workout.StartTime, time.RFC3339))
		fmt.Printf("End: %s\n", output.LocalDate(workout.EndTime, time.RFC3339))
		fmt.Printf("Exercises: %d\n", len(workout.Exercises))
	}

	return nil
}

// validateWorkoutUpdate rejects an update that would change the workout's
// privacy by accident. The API defaults an omitted is_private to false, so a
// private workout would silently become public.
func validateWorkoutUpdate(req *api.UpdateWorkoutRequest) error {
	if req.Workout.IsPrivate == nil {
		return cmdutil.InvalidInputf(`"is_private" is required in the workout file: set it to true or false (the API makes the workout public when it is omitted)`)
	}
	return nil
}
