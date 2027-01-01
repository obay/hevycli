package folder

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
)

var createCmd = &cobra.Command{
	Use:   "create <title>",
	Short: "Create a new routine folder",
	Long: `Create a new folder for organizing routines.

The Hevy API takes 20 folders in 5 minutes, and cannot delete one.`,
	Example: `  hevycli folder create "Push Pull"            # Create a folder
  hevycli folder create "My Routines" -o json  # Print it as JSON`,
	Args: cmdutil.RequireArgs(1, "<title>"),
	RunE: runFolderCreate,
}

func init() {
	Cmd.AddCommand(createCmd)
}

func runFolderCreate(cmd *cobra.Command, args []string) error {
	title, err := cmdutil.CleanTitle("folder", args[0])
	if err != nil {
		return err
	}

	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	printer := cmdutil.NewPrinter(cmd, cfg)

	// Create the folder
	req := &api.CreateRoutineFolderRequest{
		RoutineFolder: api.CreateRoutineFolderData{
			Title: title,
		},
	}

	folder, err := client.CreateRoutineFolder(req)
	if err != nil {
		return fmt.Errorf("failed to create folder: %w", err)
	}

	steps := []string{cmdutil.Step(cmd, "routine create", nil, fmt.Sprintf("--folder %d", folder.ID), "--file <routine.json>")}
	if printer.Structured() {
		return printer.PrintSaved("folder", strconv.Itoa(folder.ID), folder, steps...)
	}

	output.Println("Folder created successfully!")
	output.Printf("ID: %d\n", folder.ID)
	output.Printf("Title: %s\n", output.Sanitize(folder.Title))
	printer.PrintText("Index", strconv.Itoa(folder.Index))
	printer.PrintTime("Created", folder.CreatedAt)
	printer.PrintTime("Updated", folder.UpdatedAt)

	printer.Next(steps)
	return printer.Saved("folder", strconv.Itoa(folder.ID))
}
