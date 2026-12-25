package routine

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/config"
	"github.com/obay/hevycli/internal/output"
	"github.com/obay/hevycli/internal/tui/prompt"
)

var getCmd = &cobra.Command{
	Use:   "get <routine-id>",
	Short: "Get routine details",
	Long: `Get detailed information about a specific workout routine.

Examples:
  hevycli routine get abc123-def456    # Get routine by ID
  hevycli routine get abc123 -o json   # Output as JSON`,
	Args: cmdutil.RequireArgs(1, "<routine-id>"),
	RunE: runGet,
}

func runGet(cmd *cobra.Command, args []string) error {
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
			Title:       "Select a Routine",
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

	routine, err := client.GetRoutine(routineID)
	if err != nil {
		return fmt.Errorf("failed to fetch routine: %w", err)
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

	if outputFmt == "json" {
		out, err := formatter.Format(routine)
		if err != nil {
			return err
		}
		fmt.Println(out)
	} else {
		printRoutineDetails(routine, cfg, formatter)
	}

	return nil
}

// routineSetRow returns the Set, Type, Weight and Reps cells for a routine set.
func routineSetRow(set api.Set, units string) []string {
	setType := string(set.SetType)
	if setType == "" {
		setType = "normal"
	}
	return []string{
		fmt.Sprintf("%d", set.Index+1),
		setType,
		output.FormatWeight(set.WeightKg, units),
		formatRoutineReps(set),
	}
}

// formatRoutineReps shows fixed reps, or else the rep range: "8-12" for both
// ends, "8+" for a start only, "≤12" for an end only. Without either it is "-".
func formatRoutineReps(set api.Set) string {
	if set.Reps != nil {
		return fmt.Sprintf("%d", *set.Reps)
	}
	if r := set.RepRange; r != nil {
		switch {
		case r.Start != nil && r.End != nil:
			return fmt.Sprintf("%g-%g", *r.Start, *r.End)
		case r.Start != nil:
			return fmt.Sprintf("%g+", *r.Start)
		case r.End != nil:
			return fmt.Sprintf("≤%g", *r.End)
		}
	}
	return "-"
}

func printRoutineDetails(r *api.Routine, cfg *config.Config, formatter output.Formatter) {
	fmt.Printf("Routine: %s\n", output.Sanitize(r.Title))
	fmt.Printf("ID: %s\n", output.Sanitize(r.ID))

	if r.FolderID != nil {
		fmt.Printf("Folder: %d\n", *r.FolderID)
	}

	fmt.Printf("Created: %s\n", output.LocalDate(r.CreatedAt, cfg.Display.DateFormat))
	fmt.Printf("Updated: %s\n", output.LocalDate(r.UpdatedAt, cfg.Display.DateFormat))

	fmt.Printf("\nExercises (%d):\n", len(r.Exercises))
	fmt.Println(strings.Repeat("-", 60))

	for i, ex := range r.Exercises {
		fmt.Printf("\n%d. %s\n", i+1, output.Sanitize(ex.Title))

		if ex.Notes != "" {
			fmt.Printf("   Notes: %s\n", output.SanitizeLines(ex.Notes))
		}

		fmt.Printf("   Sets: %d\n", len(ex.Sets))

		// Show set details
		if len(ex.Sets) > 0 {
			table := output.NewSimpleTable([]string{"Set", "Type", "Weight", "Reps"})
			for _, set := range ex.Sets {
				table.AddRow(routineSetRow(set, cfg.Display.Units)...)
			}

			out, _ := formatter.Format(table)
			lines := strings.Split(out, "\n")
			for _, line := range lines {
				fmt.Printf("   %s\n", line)
			}
		}
	}
}
