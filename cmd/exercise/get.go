package exercise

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

	var exerciseID string
	if len(args) > 0 {
		exerciseID = args[0]
	} else {
		// Interactive mode - let user search and select an exercise
		selected, err := prompt.SearchSelect(prompt.SearchSelectConfig{
			Title:       "Select an Exercise",
			Placeholder: "Search exercises...",
			Help:        "Type to filter by exercise name",
			LoadFunc: func() ([]prompt.SelectOption, error) {
				return loadExerciseOptions(client)
			},
		})
		if err != nil {
			return err
		}
		exerciseID = selected.ID
	}

	if err := cmdutil.CheckID("exercise", exerciseID); err != nil {
		return err
	}

	exercise, err := client.GetExerciseTemplate(exerciseID)
	if err != nil {
		return fmt.Errorf("failed to fetch exercise: %w", err)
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
		out, err := formatter.Format(exercise)
		if err != nil {
			return err
		}
		fmt.Println(out)
	} else {
		printExerciseDetails(exercise, cfg)
	}

	return nil
}

func printExerciseDetails(ex *api.ExerciseTemplate, cfg *config.Config) {
	fmt.Printf("Exercise: %s\n", output.Sanitize(ex.Title))
	fmt.Printf("ID: %s\n", output.Sanitize(ex.ID))
	fmt.Printf("Primary Muscle: %s\n", output.Sanitize(ex.PrimaryMuscleGroup))

	if len(ex.SecondaryMuscleGroups) > 0 {
		fmt.Printf("Secondary Muscles: %s\n", output.Sanitize(strings.Join(ex.SecondaryMuscleGroups, ", ")))
	}

	if ex.Equipment != "" {
		fmt.Printf("Equipment: %s\n", output.Sanitize(ex.Equipment))
	}

	if ex.Type != "" {
		fmt.Printf("Type: %s\n", output.Sanitize(ex.Type))
	}

	if ex.IsCustom {
		fmt.Println("Custom: Yes")
	} else {
		fmt.Println("Custom: No")
	}
}
