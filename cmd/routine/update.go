package routine

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
)

var (
	routineUpdateTitle string
)

var updateCmd = &cobra.Command{
	Use:   "update <routine-id>",
	Short: "Update an existing routine",
	Long: `Update an existing routine from a JSON file.

The JSON file should contain the updated routine data in the following format:
{
  "routine": {
    "title": "Updated Routine Title",
    "notes": "Updated notes",
    "exercises": [...]
  }
}

Fields:
  title                     text, required
  folder_id                 whole number: moves the routine to that folder; without it, the
                            routine stays where it is
  notes                     text; "routine get" cannot print it, so add it again
  exercises                 list, required ([] for none); each exercise has:
    exercise_template_id    ID from "hevycli exercise search <query>"; required
    superset_id             whole number, the same for all exercises of a superset
    rest_seconds            whole number: rest between sets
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
      rep_range             instead of reps, a range:
        start               number
        end                 number

The file can also hold the routine alone, without the outer "routine" key, as
"hevycli routine get <routine-id> -o json" prints it. A workout is refused.

An exercise's "pinned_notes" is a list of its notes, in order:
  "pinned_notes": [{"content": "Elbows tucked"}, {"content": "Pause on the chest"}]
Hevy then ignores the older "notes" field, which holds a single note. An empty
list removes the exercise's notes.

"routine get" prints both fields. To change the notes, edit "pinned_notes" and remove
"notes". When a file has both and their text differs, the update stops and sends
nothing.

The update replaces the whole routine, so start from what "routine get" prints: every
exercise and set that should stay must be in the file. Its id, index and other fields that
are not above are ignored.

The Hevy API takes 20 routines in 5 minutes.`,
	Example: `  hevycli routine update <routine-id> --file routine.json      # Update from a JSON file
  hevycli routine update <routine-id> --file - < routine.json  # Read standard input`,
	Args: cmdutil.RequireArgs(1, "<routine-id>"),
	RunE: runRoutineUpdate,
}

func init() {
	updateCmd.Flags().StringP("file", "f", "", "JSON file with routine data, or - for standard input (required)")
	updateCmd.Flags().StringVar(&routineUpdateTitle, "title", "", "Update routine title (overrides file)")
	cobra.CheckErr(updateCmd.MarkFlagRequired("file"))
}

func runRoutineUpdate(cmd *cobra.Command, args []string) error {
	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	routineID := args[0]
	if err := cmdutil.CheckID("routine", routineID); err != nil {
		return err
	}

	printer := cmdutil.NewPrinter(cmd, cfg)

	// Read routine data from file
	data, err := cmdutil.ReadInputFile(cmd)
	if err != nil {
		return err
	}

	var req api.UpdateRoutineRequest
	if err := cmdutil.ParseRecord("routine", data, &req, &req.Routine); err != nil {
		return err
	}

	// Override title if provided
	if routineUpdateTitle != "" {
		req.Routine.Title = routineUpdateTitle
	}

	req.Routine.Title, err = cmdutil.CleanTitle("routine", req.Routine.Title)
	if err != nil {
		return err
	}

	for i, e := range req.Routine.Exercises {
		if err := cmdutil.CheckNotes(i, e.Notes, e.PinnedNotes); err != nil {
			return err
		}
	}

	// Update the routine
	routine, err := client.UpdateRoutine(routineID, &req)
	if err != nil {
		return fmt.Errorf("failed to update routine: %w", err)
	}

	if printer.Structured() {
		return printer.PrintSaved("routine", routine.ID, routine)
	}

	output.Println("Routine updated successfully!")
	printSavedRoutine(routine, printer)

	return printer.Saved("routine", routine.ID)
}
