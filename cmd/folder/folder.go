package folder

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

// Cmd is the folder command
var Cmd = &cobra.Command{
	Use:   "folder",
	Short: "Manage routine folders",
	Long: `View and manage your Hevy routine folders.

Examples:
  hevycli folder list             # List all folders
  hevycli folder get <id>         # Get folder details
  hevycli folder create "Name"    # Create new folder
  hevycli folder update <id> --title "New Name"  # Update folder
  hevycli folder delete <id>      # Delete folder`,
}

// parseFolderID parses a folder ID given on the command line or returned by
// the interactive picker. Folder IDs are positive integers.
func parseFolderID(s string) (int, error) {
	id, err := strconv.Atoi(s)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid folder ID %q: must be a positive integer", s)
	}
	return id, nil
}

func init() {
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(getCmd)
	// createCmd, updateCmd, deleteCmd are added in their respective init()
}
