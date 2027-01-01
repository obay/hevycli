package workout

import (
	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/cmdutil"
)

// Cmd is the workout command
var Cmd = &cobra.Command{
	Use:   "workout",
	Short: "Manage workouts",
	Long:  `View and manage your Hevy workouts.`,
	Example: `  hevycli workout list                          # First page of workouts, newest first
  hevycli workout get <workout-id>              # Get workout details
  hevycli workout create --file <workout.json>  # Create from a JSON file
  hevycli workout events --since 2024-01-01     # Changes since a date`,
}

func init() {
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(getCmd)
	Cmd.AddCommand(countCmd)
	Cmd.AddCommand(createCmd)
	Cmd.AddCommand(updateCmd)
	Cmd.AddCommand(cmdutil.RemovedCommand("start",
		"record the workout with 'hevycli workout create --file <workout.json>'"))
}
