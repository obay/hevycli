package exercise

import (
	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/cmdutil"
)

// Cmd is the exercise command
var Cmd = &cobra.Command{
	Use:   "exercise",
	Short: "Browse and manage exercise templates",
	Long: `Browse, search, and create exercise templates.

Examples:
  hevycli exercise list             # First page of exercises
  hevycli exercise get <id>         # Get exercise details
  hevycli exercise search "bench"   # Search for exercises
  hevycli exercise create --title "My Exercise" --muscle chest --type weight_reps`,
}

func init() {
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(getCmd)
	Cmd.AddCommand(searchCmd)
	Cmd.AddCommand(createCmd)
	Cmd.AddCommand(cmdutil.RemovedCommand("interactive",
		"use 'hevycli exercise search <query>' or 'hevycli exercise list'", "i", "browse"))
}
