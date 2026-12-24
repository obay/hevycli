package exercise

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
	tuiExercise "github.com/obay/hevycli/internal/tui/exercise"
)

var interactiveCmd = &cobra.Command{
	Use:     "interactive",
	Aliases: []string{"i", "browse"},
	Short:   "Interactive exercise search",
	Long: `Launch an interactive exercise search with fuzzy filtering.

Use arrow keys to navigate, type to filter, and press Enter to select.

Examples:
  hevycli exercise interactive
  hevycli exercise i
  hevycli exercise browse`,
	RunE: runInteractive,
}

func init() {
	Cmd.AddCommand(interactiveCmd)
}

func runInteractive(cmd *cobra.Command, args []string) error {
	client, _, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	selected, err := tuiExercise.Run(client)
	if err != nil {
		return fmt.Errorf("error running exercise search: %w", err)
	}

	if selected != nil {
		printSelection(os.Stdout, selected)
	}

	return nil
}

// printSelection writes the exercise picked in the browser to w.
func printSelection(w io.Writer, ex *api.ExerciseTemplate) {
	_, _ = fmt.Fprintf(w, "\nSelected exercise:\n")
	_, _ = fmt.Fprintf(w, "  ID: %s\n", output.Sanitize(ex.ID))
	_, _ = fmt.Fprintf(w, "  Title: %s\n", output.Sanitize(ex.Title))
	_, _ = fmt.Fprintf(w, "  Primary Muscle: %s\n", output.Sanitize(ex.PrimaryMuscleGroup))
	if ex.Equipment != "" {
		_, _ = fmt.Fprintf(w, "  Equipment: %s\n", output.Sanitize(ex.Equipment))
	}
}
