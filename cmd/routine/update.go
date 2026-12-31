package routine

import (
	"fmt"
	"os"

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

The file can also hold the routine alone, without the outer "routine" key, as
"hevycli routine get <routine-id> -o json" prints it. A workout is refused.

An exercise's "pinned_notes" is a list of its notes, in order:
  "pinned_notes": [{"content": "Elbows tucked"}, {"content": "Pause on the chest"}]
Hevy then ignores the older "notes" field, which holds a single note. An empty
list removes the exercise's notes.

"routine get" prints both fields. To change the notes, edit "pinned_notes" and remove
"notes". When a file has both and their text differs, the update stops and sends
nothing.

Examples:
  hevycli routine update <id> --file routine.json          # Update from JSON file
  hevycli routine update <id> --file - < routine.json      # Read standard input
  hevycli routine update <id> --file routine.json -o json  # Output as JSON`,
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

	// Format output
	if outputFmt == "json" {
		out, err := formatter.Format(routine)
		if err != nil {
			return err
		}
		fmt.Println(out)
	} else {
		fmt.Println("Routine updated successfully!")
		fmt.Printf("ID: %s\n", output.Sanitize(routine.ID))
		fmt.Printf("Title: %s\n", output.Sanitize(routine.Title))
		fmt.Printf("Exercises: %d\n", len(routine.Exercises))
	}

	return nil
}
