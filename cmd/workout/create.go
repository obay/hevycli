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
	createTitle   string
	createPrivate bool
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new workout",
	Long: `Create a new workout from a JSON file.

The JSON file should contain the workout data in the following format:
{
  "workout": {
    "title": "Morning Workout",
    "description": "Optional description",
    "start_time": "2024-01-15T09:00:00Z",
    "end_time": "2024-01-15T10:00:00Z",
    "is_private": false,
    "exercises": [
      {
        "exercise_template_id": "D04AC939",
        "notes": "Felt strong today",
        "sets": [
          {"type": "warmup", "weight_kg": 60, "reps": 10},
          {"type": "normal", "weight_kg": 100, "reps": 8}
        ]
      }
    ]
  }
}

The file can also hold the workout alone, without the outer "workout" key, as
"hevycli workout get <workout-id> -o json" prints it.
It then needs "start_time" and "end_time". A routine is refused.

An exercise's "pinned_notes" is a list of its notes, in order:
  "pinned_notes": [{"content": "Elbows tucked"}, {"content": "Pause on the chest"}]
Hevy then ignores the older "notes" field, which holds a single note.

"workout get" prints both fields. To change the notes, edit "pinned_notes" and remove
"notes". When a file has both and their text differs, the command stops and sends
nothing.

Examples:
  hevycli workout create --file workout.json          # Create from JSON file
  hevycli workout create --file - < workout.json      # Read standard input
  hevycli workout create --file workout.json -o json  # Output as JSON`,
	RunE: runCreate,
}

func init() {
	createCmd.Flags().StringP("file", "f", "", "JSON file with workout data, or - for standard input (required)")
	createCmd.Flags().StringVar(&createTitle, "title", "", "Workout title (overrides file)")
	createCmd.Flags().BoolVar(&createPrivate, "private", false, "Make workout private")
	cobra.CheckErr(createCmd.MarkFlagRequired("file"))
}

func runCreate(cmd *cobra.Command, args []string) error {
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

	// Read workout data from file
	data, err := cmdutil.ReadInputFile(cmd)
	if err != nil {
		return err
	}

	var req api.CreateWorkoutRequest
	if err := cmdutil.ParseRecord("workout", data, &req, &req.Workout); err != nil {
		return err
	}

	// Override title if provided
	if createTitle != "" {
		req.Workout.Title = createTitle
	}

	req.Workout.Title, err = cmdutil.CleanTitle("workout", req.Workout.Title)
	if err != nil {
		return err
	}

	// Override privacy if flag is set
	if cmd.Flags().Changed("private") {
		req.Workout.IsPrivate = createPrivate
	}

	for i, e := range req.Workout.Exercises {
		if err := cmdutil.CheckNotes(i, e.Notes, e.PinnedNotes); err != nil {
			return err
		}
	}

	// Create the workout
	workout, err := client.CreateWorkout(&req)
	if err != nil {
		return fmt.Errorf("failed to create workout: %w", err)
	}

	// Format output
	if outputFmt == "json" {
		out, err := formatter.Format(workout)
		if err != nil {
			return err
		}
		fmt.Println(out)
	} else {
		fmt.Println("Workout created successfully!")
		fmt.Printf("ID: %s\n", output.Sanitize(workout.ID))
		fmt.Printf("Title: %s\n", output.Sanitize(workout.Title))
		fmt.Printf("Start: %s\n", output.LocalDate(workout.StartTime, time.RFC3339))
		fmt.Printf("End: %s\n", output.LocalDate(workout.EndTime, time.RFC3339))
		fmt.Printf("Exercises: %d\n", len(workout.Exercises))
	}

	return nil
}
