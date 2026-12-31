package folder

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/config"
	"github.com/obay/hevycli/internal/output"
)

var getCmd = &cobra.Command{
	Use:   "get <folder-id>",
	Short: "Get folder details",
	Long: `Get detailed information about a specific routine folder.

Examples:
  hevycli folder get 12345             # Get folder by ID
  hevycli folder get 12345 -o json     # Output as JSON`,
	Args: cmdutil.RequireArgs(1, "<folder-id>"),
	RunE: runGet,
}

func runGet(cmd *cobra.Command, args []string) error {
	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	folderID, err := parseFolderID(args[0])
	if err != nil {
		return err
	}

	folder, err := client.GetRoutineFolder(folderID)
	if err != nil {
		return fmt.Errorf("failed to fetch folder: %w", err)
	}

	printer := cmdutil.NewPrinter(cmd, cfg)

	if printer.Structured() {
		return printer.Print(folder)
	}

	printFolderDetails(folder, cfg)

	return nil
}

func printFolderDetails(f *api.RoutineFolder, cfg *config.Config) {
	output.Printf("Folder: %s\n", output.Sanitize(f.Title))
	output.Printf("ID: %d\n", f.ID)
	output.Printf("Index: %d\n", f.Index)
	output.Printf("Created: %s\n", output.LocalDate(f.CreatedAt, cfg.Display.DateFormat))
	output.Printf("Updated: %s\n", output.LocalDate(f.UpdatedAt, cfg.Display.DateFormat))
}
