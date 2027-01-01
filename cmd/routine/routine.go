package routine

import (
	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/cmdutil"
)

// Cmd is the routine command
var Cmd = &cobra.Command{
	Use:   "routine",
	Short: "Manage workout routines",
	Long:  `View and manage your Hevy workout routines (templates).`,
	Example: `  hevycli routine list                                       # First page of routines
  hevycli routine get <routine-id>                           # Get routine details
  hevycli routine create --file <routine.json>               # Create from a JSON file
  hevycli routine update <routine-id> --file <routine.json>  # Replace a routine`,
}

func init() {
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(getCmd)
	Cmd.AddCommand(createCmd)
	Cmd.AddCommand(updateCmd)
	Cmd.AddCommand(cmdutil.RemovedCommand("builder",
		"create the routine with 'hevycli routine create --file <routine.json>'"))
}
