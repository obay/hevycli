package exercise

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/config"
	"github.com/obay/hevycli/internal/output"
	tuiExercise "github.com/obay/hevycli/internal/tui/exercise"
)

const (
	// maxListPageSize is the largest pageSize GET /exercise_templates accepts.
	maxListPageSize = 100
	// defaultListLimit is the page size of a bare page-mode request.
	defaultListLimit = 10
)

var (
	listPage  int
	listLimit int
	listAll   bool
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List exercise templates",
	Long: `List exercise templates from the Hevy database.

In a terminal, without a mode flag and without JSON output, an interactive
table opens. Otherwise the first page (10 templates) is shown. To fetch more,
choose one of:

  --all             every template, all pages
  --page, --limit   one page (up to 100 templates per page)

--all cannot be combined with --page or --limit.

Fetching every page is not a consistent snapshot: a template added while it pages can
shift an item onto the next page (it is returned once), and an item can be
missed. Run the command again to check; this cannot be ruled out.

Examples:
  hevycli exercise list              # Interactive table (terminal) or first page
  hevycli exercise list --all        # Every template
  hevycli exercise list --page 2 --limit 50
  hevycli exercise list -o json      # Output as JSON`,
	RunE: runList,
}

func init() {
	registerListFlags(listCmd)
}

// registerListFlags adds the list flags to cmd. --all cannot be combined
// with --page or --limit.
func registerListFlags(cmd *cobra.Command) {
	flags := cmd.Flags()
	flags.IntVar(&listPage, "page", 1, "Fetch one page: page number")
	flags.IntVar(&listLimit, "limit", defaultListLimit, "Fetch one page: templates per page (1-100)")
	flags.BoolVar(&listAll, "all", false, "Fetch every exercise template")

	cmd.MarkFlagsMutuallyExclusive("all", "page")
	cmd.MarkFlagsMutuallyExclusive("all", "limit")
}

// listOptions are the parsed fetch options of exercise list.
type listOptions struct {
	all   bool
	page  int
	limit int
}

// validate checks the page flags. They only matter in page mode.
func (o listOptions) validate() error {
	if o.all {
		return nil
	}
	return cmdutil.ValidatePageFlags(o.page, o.limit, maxListPageSize)
}

// useInteractiveTable reports whether the interactive TUI should open: in a
// terminal, with JSON output not requested and no mode flag given.
func useInteractiveTable(interactive bool, outputFmt string, modeFlagSet bool) bool {
	return interactive && outputFmt != "json" && !modeFlagSet
}

// modeFlagSet reports whether any fetch mode flag was given.
func modeFlagSet(cmd *cobra.Command) bool {
	flags := cmd.Flags()
	return flags.Changed("page") || flags.Changed("limit") || flags.Changed("all")
}

// fetchExercises fetches every template with all, otherwise one page. The
// result is never nil, so it encodes as [] in JSON.
func fetchExercises(client *api.Client, opts listOptions) ([]api.ExerciseTemplate, error) {
	var exercises []api.ExerciseTemplate
	var err error
	if opts.all {
		exercises, err = fetchAllExercises(client)
	} else {
		var resp *api.ExerciseTemplatesResponse
		resp, err = client.GetExerciseTemplates(opts.page, opts.limit)
		if resp != nil {
			exercises = resp.ExerciseTemplates
		}
	}
	if err != nil {
		return nil, err
	}
	if exercises == nil {
		exercises = []api.ExerciseTemplate{}
	}
	return exercises, nil
}

// fetchAllExercises pages through GET /exercise_templates until the last page.
func fetchAllExercises(client *api.Client) ([]api.ExerciseTemplate, error) {
	items, err := cmdutil.FetchAllPages(func(page int) ([]api.ExerciseTemplate, int, int, error) {
		resp, err := client.GetExerciseTemplates(page, maxListPageSize)
		if err != nil {
			return nil, 0, 0, err
		}
		return resp.ExerciseTemplates, resp.Page, resp.PageCount, nil
	}, nil)
	if err != nil {
		return nil, err
	}
	// A record inserted between requests can shift one onto the next page.
	return cmdutil.DedupByID(items, func(e api.ExerciseTemplate) string { return e.ID }), nil
}

func runList(cmd *cobra.Command, args []string) error {
	opts := listOptions{all: listAll, page: listPage, limit: listLimit}
	if err := opts.validate(); err != nil {
		return err
	}

	cfg, err := config.Load(cmdutil.ConfigPath(cmd))
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	apiKey := cfg.GetAPIKey()
	if apiKey == "" {
		return fmt.Errorf("API key not configured. Run 'hevycli config init' to set up")
	}

	client := api.NewClient(apiKey)

	// Determine output format
	outputFmt := cfg.Display.OutputFormat
	if cmd.Flags().Changed("output") {
		outputFmt, _ = cmd.Flags().GetString("output")
	}

	if useInteractiveTable(cmdutil.IsInteractive(), outputFmt, modeFlagSet(cmd)) {
		result, err := tuiExercise.RunTable(client)
		if err != nil {
			return fmt.Errorf("failed to run interactive table: %w", err)
		}

		// If user selected an exercise, show its details
		if result.Selected != nil {
			printExerciseDetails(result.Selected, cfg)
		}
		return nil
	}

	// Non-interactive mode: use traditional table output
	formatter := output.NewFormatter(output.Options{
		Format:  output.FormatType(outputFmt),
		NoColor: !cfg.Display.Color,
		Writer:  os.Stdout,
	})

	allExercises, err := fetchExercises(client, opts)
	if err != nil {
		return fmt.Errorf("failed to fetch exercises: %w", err)
	}

	// Format output
	if outputFmt == "json" {
		result := map[string]interface{}{
			"exercise_templates": allExercises,
			"count":              len(allExercises),
		}
		out, err := formatter.Format(result)
		if err != nil {
			return err
		}
		fmt.Println(out)
	} else {
		table := output.NewSimpleTable([]string{"ID", "Title", "Primary Muscle", "Equipment", "Custom"})

		for _, ex := range allExercises {
			custom := "No"
			if ex.IsCustom {
				custom = "Yes"
			}

			table.AddRow(
				ex.ID,
				truncateString(ex.Title, 30),
				ex.PrimaryMuscleGroup,
				ex.Equipment,
				custom,
			)
		}

		out, err := formatter.Format(table)
		if err != nil {
			return err
		}
		fmt.Println(out)

		if outputFmt == "table" {
			fmt.Printf("\nShowing %d exercise(s)\n", len(allExercises))
		}
	}

	return nil
}

func truncateString(s string, maxLen int) string {
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	return string(r[:maxLen-3]) + "..."
}
