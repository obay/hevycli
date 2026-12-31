package exercise

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/config"
	"github.com/obay/hevycli/internal/output"
)

var getCmd = &cobra.Command{
	Use:   "get <exercise-id>",
	Short: "Get exercise template details",
	Long: `Get detailed information about a specific exercise template.

Examples:
  hevycli exercise get ABC123       # Get exercise by ID
  hevycli exercise get ABC123 -o json  # Output as JSON`,
	Args: cmdutil.RequireArgs(1, "<exercise-id>"),
	RunE: runGet,
}

func runGet(cmd *cobra.Command, args []string) error {
	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	exerciseID := args[0]
	if err := cmdutil.CheckID("exercise", exerciseID); err != nil {
		return err
	}

	exercise, err := client.GetExerciseTemplate(exerciseID)
	if err != nil {
		return fmt.Errorf("failed to fetch exercise: %w", err)
	}

	printer := cmdutil.NewPrinter(cmd, cfg)

	if printer.Structured() {
		return printer.Print(exercise)
	}

	printExerciseDetails(exercise, cfg)

	return nil
}

func printExerciseDetails(ex *api.ExerciseTemplate, cfg *config.Config) {
	output.Printf("Exercise: %s\n", output.Sanitize(ex.Title))
	output.Printf("ID: %s\n", output.Sanitize(ex.ID))
	output.Printf("Primary Muscle: %s\n", output.Sanitize(ex.PrimaryMuscleGroup))

	if len(ex.SecondaryMuscleGroups) > 0 {
		output.Printf("Secondary Muscles: %s\n", output.Sanitize(strings.Join(ex.SecondaryMuscleGroups, ", ")))
	}

	if ex.Equipment != "" {
		output.Printf("Equipment: %s\n", output.Sanitize(ex.Equipment))
	}

	if ex.Type != "" {
		output.Printf("Type: %s\n", output.Sanitize(ex.Type))
	}

	if ex.IsCustom {
		output.Println("Custom: Yes")
	} else {
		output.Println("Custom: No")
	}
}
