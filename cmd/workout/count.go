package workout

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
)

var countCmd = &cobra.Command{
	Use:   "count",
	Short: "Get total workout count",
	Long: `Get the total number of workouts in your Hevy account.

Examples:
  hevycli workout count           # Show workout count
  hevycli workout count -o json   # Output as JSON`,
	RunE: runCount,
}

func runCount(cmd *cobra.Command, args []string) error {
	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	count, err := client.GetWorkoutCount()
	if err != nil {
		return fmt.Errorf("failed to fetch workout count: %w", err)
	}

	printer := cmdutil.NewPrinter(cmd, cfg)

	switch {
	case printer.Structured():
		return printer.Print(map[string]interface{}{
			"workout_count": count,
		})
	case printer.Format == output.FormatPlain:
		output.Println(count)
	default:
		output.Printf("Total workouts: %d\n", count)
	}

	return nil
}
