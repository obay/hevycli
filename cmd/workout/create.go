package workout

import (
	"fmt"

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

Fields:
  title                     text, required
  description               text
  start_time                time such as 2024-01-15T09:00:00Z, required
  end_time                  as start_time, required
  is_private                true or false; without it Hevy makes the workout public
  exercises                 list, required ([] for none); each exercise has:
    exercise_template_id    ID from "hevycli exercise search <query>"; required
    superset_id             whole number, the same for all exercises of a superset
    notes                   text; Hevy ignores it when pinned_notes is there
    pinned_notes            list of notes, which replaces all notes of the exercise:
      content               text of 1 to 10,000 characters
    sets                    list, required; each set has:
      type                  normal, warmup, failure or dropset; required
      weight_kg             kilograms, whatever the units setting
      reps                  whole number
      distance_meters       whole number
      duration_seconds      whole number
      custom_metric         number of floors or steps
      rpe                   6, 7, 7.5, 8, 8.5, 9, 9.5 or 10

The file can also hold the workout alone, without the outer "workout" key, as
"hevycli workout get <workout-id> -o json" prints it.
It then needs "start_time" and "end_time". A routine is refused.

An exercise's "pinned_notes" is a list of its notes, in order:
  "pinned_notes": [{"content": "Elbows tucked"}, {"content": "Pause on the chest"}]
Hevy then ignores the older "notes" field, which holds a single note.

"workout get" prints both fields. To change the notes, edit "pinned_notes" and remove
"notes". When a file has both and their text differs, the command stops and sends
nothing.

The Hevy API takes 1,000 workouts in 24 hours, and cannot delete one.`,
	Example: `  hevycli workout create --file workout.json            # Create from a JSON file
  hevycli workout create --file workout.json --private  # Make it private
  hevycli workout create --file - < workout.json        # Read standard input`,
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

	printer := cmdutil.NewPrinter(cmd, cfg)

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

	steps := []string{cmdutil.Step(cmd, "workout get", []string{cmdutil.Quote(workout.ID)})}
	if printer.Structured() {
		return printer.PrintSaved("workout", workout.ID, workout, steps...)
	}

	output.Println("Workout created successfully!")
	printSavedWorkout(workout, printer)

	printer.Next(steps)
	return printer.Saved("workout", workout.ID)
}
