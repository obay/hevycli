package folder

import (
	"fmt"
	"os"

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
		out, err := formatter.Format(folder)
		if err != nil {
			return err
		}
		fmt.Println(out)
	} else {
		printFolderDetails(folder, cfg)
	}

	return nil
}

func printFolderDetails(f *api.RoutineFolder, cfg *config.Config) {
	fmt.Printf("Folder: %s\n", output.Sanitize(f.Title))
	fmt.Printf("ID: %d\n", f.ID)
	fmt.Printf("Index: %d\n", f.Index)
	fmt.Printf("Created: %s\n", output.LocalDate(f.CreatedAt, cfg.Display.DateFormat))
	fmt.Printf("Updated: %s\n", output.LocalDate(f.UpdatedAt, cfg.Display.DateFormat))
}
