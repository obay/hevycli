package routine

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/cmdutil"
	routineTUI "github.com/obay/hevycli/internal/tui/routine"
)

var builderCmd = &cobra.Command{
	Use:   "builder",
	Short: "Interactive routine builder",
	Long: `Create a new routine using an interactive terminal interface.

The builder allows you to:
  - Set a routine title
  - Search and add exercises from the template library
  - Configure sets and rest times for each exercise
  - Reorder (K and J) or remove (d) exercises
  - Save the routine to your Hevy account

Examples:
  hevycli routine builder     # Start the interactive builder`,
	RunE: runBuilder,
}

func init() {
	Cmd.AddCommand(builderCmd)
}

func runBuilder(cmd *cobra.Command, args []string) error {
	client, _, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	routine, err := routineTUI.Run(client)
	if err != nil {
		return fmt.Errorf("routine builder error: %w", err)
	}

	if routine == nil {
		fmt.Println("Routine creation cancelled.")
	}

	return nil
}
