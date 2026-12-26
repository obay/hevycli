package routine

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
	"github.com/obay/hevycli/internal/tui/prompt"
)

var (
	routineUpdateFile  string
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

An exercise's "pinned_notes" is a list of its notes, in order:
  "pinned_notes": [{"content": "Elbows tucked"}, {"content": "Pause on the chest"}]
Hevy then ignores the older "notes" field, which holds a single note. An empty
list removes the exercise's notes.

Examples:
  hevycli routine update <id> --file routine.json           # Update from JSON file
  hevycli routine update <id> --file routine.json -o json   # Output as JSON`,
	Args: cmdutil.RequireArgs(1, "<routine-id>"),
	RunE: runRoutineUpdate,
}

func init() {
	updateCmd.Flags().StringVarP(&routineUpdateFile, "file", "f", "", "JSON file with routine data (required)")
	updateCmd.Flags().StringVar(&routineUpdateTitle, "title", "", "Update routine title (overrides file)")
	updateCmd.MarkFlagRequired("file")
}

func runRoutineUpdate(cmd *cobra.Command, args []string) error {
	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	var routineID string
	if len(args) > 0 {
		routineID = args[0]
	} else {
		// Interactive mode - let user select from routines
		selected, err := prompt.SearchSelect(prompt.SearchSelectConfig{
			Title:       "Select Routine to Update",
			Placeholder: "Search routines...",
			Help:        "Type to filter by routine title",
			LoadFunc: func() ([]prompt.SelectOption, error) {
				return loadRoutineOptions(client)
			},
		})
		if err != nil {
			return err
		}
		routineID = selected.ID
	}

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
	data, err := os.ReadFile(routineUpdateFile)
	if err != nil {
		return cmdutil.InvalidInputf("failed to read file: %w", err)
	}

	var req api.UpdateRoutineRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return cmdutil.InvalidInputf("failed to parse JSON: %w", err)
	}

	// Override title if provided
	if routineUpdateTitle != "" {
		req.Routine.Title = routineUpdateTitle
	}

	req.Routine.Title, err = cmdutil.CleanTitle("routine", req.Routine.Title)
	if err != nil {
		return err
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
