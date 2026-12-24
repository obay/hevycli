package folder

import (
	"strconv"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/cmdutil"
)

// Cmd is the folder command
var Cmd = &cobra.Command{
	Use:   "folder",
	Short: "Manage routine folders",
	Long: `View and manage your Hevy routine folders.

Examples:
  hevycli folder list             # List the first page of folders
  hevycli folder list --all       # List every folder
  hevycli folder get <id>         # Get folder details
  hevycli folder create "Name"    # Create new folder`,
}

// parseFolderID parses a folder ID given on the command line or returned by
// the interactive picker. Folder IDs are positive integers.
func parseFolderID(s string) (int, error) {
	id, err := strconv.Atoi(s)
	if err != nil || id <= 0 {
		return 0, cmdutil.InvalidInputf("invalid folder ID %q: must be a positive integer", s)
	}
	return id, nil
}

func init() {
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(getCmd)
	// createCmd is added in its init()
}
