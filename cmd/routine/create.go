package routine

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
)

var (
	routineCreateTitle  string
	routineCreateFolder int
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new routine",
	Long: `Create a new routine from a JSON file.

The JSON file should contain the routine data in the following format:
{
  "routine": {
    "title": "Push Day A",
    "folder_id": null,
    "notes": "Focus on form",
    "exercises": [
      {
        "exercise_template_id": "D04AC939",
        "rest_seconds": 90,
        "notes": "Stay controlled",
        "sets": [
          {"type": "warmup", "weight_kg": 60, "reps": 10},
          {"type": "normal", "weight_kg": 100, "reps": 8},
          {"type": "normal", "weight_kg": 90, "rep_range": {"start": 8, "end": 12}}
        ]
      }
    ]
  }
}

Fields:
  title                     text, required
  folder_id                 whole number: an ID from "hevycli folder list", or null
  notes                     text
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

A folder_id of null is the default "My Routines" folder. --folder overrides it.

The file can also hold the routine alone, without the outer "routine" key, as
"hevycli routine get <routine-id> -o json" prints it. A workout is refused.

An exercise's "pinned_notes" is a list of its notes, in order:
  "pinned_notes": [{"content": "Elbows tucked"}, {"content": "Pause on the chest"}]
Hevy then ignores the older "notes" field, which holds a single note.

"routine get" prints both fields. To change the notes, edit "pinned_notes" and remove
"notes". When a file has both and their text differs, the command stops and sends
nothing.

The Hevy API takes 40 routines in 5 minutes, and cannot delete one. A free account can
have 4 routines.`,
	Example: `  hevycli routine create --file routine.json              # Create from a JSON file
  hevycli routine create --file routine.json --folder 42  # Create in folder 42
  hevycli routine create --file - < routine.json          # Read standard input`,
	RunE: runRoutineCreate,
}

func init() {
	createCmd.Flags().StringP("file", "f", "", "JSON file with routine data, or - for standard input (required)")
	createCmd.Flags().StringVar(&routineCreateTitle, "title", "", "Routine title (overrides file)")
	createCmd.Flags().IntVar(&routineCreateFolder, "folder", 0, "Folder ID to place routine in")
	cobra.CheckErr(createCmd.MarkFlagRequired("file"))
}

func runRoutineCreate(cmd *cobra.Command, args []string) error {
	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	printer := cmdutil.NewPrinter(cmd, cfg)

	// Read routine data from file
	data, err := cmdutil.ReadInputFile(cmd)
	if err != nil {
		return err
	}

	var req api.CreateRoutineRequest
	if err := cmdutil.ParseRecord("routine", data, &req, &req.Routine); err != nil {
		return err
	}

	// Override title if provided
	if routineCreateTitle != "" {
		req.Routine.Title = routineCreateTitle
	}

	req.Routine.Title, err = cmdutil.CleanTitle("routine", req.Routine.Title)
	if err != nil {
		return err
	}

	// Override folder if provided
	if cmd.Flags().Changed("folder") {
		req.Routine.FolderID = &routineCreateFolder
	}

	for i, e := range req.Routine.Exercises {
		if err := cmdutil.CheckNotes(i, e.Notes, e.PinnedNotes); err != nil {
			return err
		}
	}

	// Create the routine
	routine, err := client.CreateRoutine(&req)
	if err != nil {
		return fmt.Errorf("failed to create routine: %w", err)
	}

	steps := []string{
		cmdutil.Step(cmd, "routine get", []string{cmdutil.Quote(routine.ID)}),
		cmdutil.Step(cmd, "routine update", []string{cmdutil.Quote(routine.ID)}, "--file <routine.json>"),
	}
	if printer.Structured() {
		return printer.PrintSaved("routine", routine.ID, routine, steps...)
	}

	output.Println("Routine created successfully!")
	printSavedRoutine(routine, printer)

	printer.Next(steps)
	return printer.Saved("routine", routine.ID)
}
