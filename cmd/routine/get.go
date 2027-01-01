package routine

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
)

var getCmd = &cobra.Command{
	Use:   "get <routine-id>",
	Short: "Get routine details",
	Long: `Get detailed information about a specific workout routine.

With -o json it is the file that "routine update" takes.`,
	Example: `  hevycli routine get <routine-id>                         # Get routine by ID
  hevycli routine get <routine-id> -o json > routine.json  # A file to edit and send back`,
	Args: cmdutil.RequireArgs(1, "<routine-id>"),
	RunE: runGet,
}

func runGet(cmd *cobra.Command, args []string) error {
	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	routineID := args[0]
	if err := cmdutil.CheckID("routine", routineID); err != nil {
		return err
	}

	routine, err := client.GetRoutine(routineID)
	if err != nil {
		return fmt.Errorf("failed to fetch routine: %w", err)
	}

	printer := cmdutil.NewPrinter(cmd, cfg)

	if printer.Structured() {
		return printer.PrintRecord("routine", routine)
	}

	printRoutineDetails(routine, printer)

	return nil
}

func printRoutineDetails(r *api.Routine, printer cmdutil.Printer) {
	output.Printf("Routine: %s\n", output.Sanitize(r.Title))
	output.Printf("ID: %s\n", output.Sanitize(r.ID))

	if r.FolderID != nil {
		output.Printf("Folder: %d\n", *r.FolderID)
	}

	output.Printf("Created: %s\n", printer.Day(r.CreatedAt))
	output.Printf("Updated: %s\n", printer.Day(r.UpdatedAt))

	output.Printf("\nExercises (%d):\n", len(r.Exercises))
	output.Println(strings.Repeat("-", 60))
	printer.PrintExercises(r.Exercises, true)
}

// printSavedRoutine prints a routine that Hevy has just saved.
func printSavedRoutine(r *api.Routine, printer cmdutil.Printer) {
	output.Printf("ID: %s\n", output.Sanitize(r.ID))
	output.Printf("Title: %s\n", output.Sanitize(r.Title))
	if r.FolderID != nil {
		printer.PrintText("Folder", strconv.Itoa(*r.FolderID))
	}
	printer.PrintTime("Created", r.CreatedAt)
	printer.PrintTime("Updated", r.UpdatedAt)
	output.Printf("Exercises: %d\n", len(r.Exercises))
	if printer.Human() {
		printer.PrintExercises(r.Exercises, true)
	}
}
