package exercise

import (
	"fmt"
	"slices"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
)

// defaultListLimit is the page size of a bare page-mode request.
const defaultListLimit = 10

var (
	listPage   int
	listLimit  int
	listAll    bool
	listCustom bool
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List exercise templates",
	Long: `List exercise templates from the Hevy database.

Without a mode flag, the first page (10 templates) is shown. To fetch more,
choose one of:

  --all             every template, all pages
  --custom          every custom exercise (pages through all templates)
  --page, --limit   one page (up to 100 templates per page)

--all and --custom cannot be combined with --page or --limit.

Fetching every page is not a consistent snapshot: a template added while it pages can
shift an item onto the next page (it is returned once), and an item can be
missed. Run the command again to check; this cannot be ruled out. If the number
of pages changes while it pages, the fetch starts again once; if it changes
again, the command fails and prints no list.

Examples:
  hevycli exercise list              # First page
  hevycli exercise list --all        # Every template
  hevycli exercise list --custom     # Every custom exercise
  hevycli exercise list --page 2 --limit 50
  hevycli exercise list -o json      # Output as JSON`,
	RunE: runList,
}

func init() {
	registerListFlags(listCmd)
}

// registerListFlags adds the list flags to cmd. --all and --custom cannot be combined
// with --page or --limit.
func registerListFlags(cmd *cobra.Command) {
	flags := cmd.Flags()
	flags.IntVar(&listPage, "page", 1, "Fetch one page: page number")
	flags.IntVar(&listLimit, "limit", defaultListLimit, "Fetch one page: templates per page (1-100)")
	flags.BoolVar(&listAll, "all", false, "Fetch every exercise template")
	flags.BoolVar(&listCustom, "custom", false, "Fetch every custom exercise, and no others")

	cmd.MarkFlagsMutuallyExclusive("all", "page")
	cmd.MarkFlagsMutuallyExclusive("all", "limit")
	cmd.MarkFlagsMutuallyExclusive("custom", "page")
	cmd.MarkFlagsMutuallyExclusive("custom", "limit")
}

// listOptions are the parsed fetch options of exercise list.
type listOptions struct {
	all    bool
	custom bool
	page   int
	limit  int
}

// validate checks the page flags. They only matter in page mode.
func (o listOptions) validate() error {
	if o.all || o.custom {
		return nil
	}
	return cmdutil.ValidatePageFlags(o.page, o.limit, cmdutil.MaxExercisePageSize)
}

// fetchExercises fetches every template with all, every custom one with custom, otherwise
// one page. The result is never nil, so it encodes as [] in JSON.
//
// pageCount is the number of pages that one page is of, and otherwise 0.
func fetchExercises(client *api.Client, opts listOptions) (exercises []api.ExerciseTemplate, pageCount int, err error) {
	if opts.all || opts.custom {
		exercises, err = cmdutil.FetchAllExercises(client)
		if opts.custom {
			exercises = slices.DeleteFunc(exercises, func(ex api.ExerciseTemplate) bool { return !ex.IsCustom })
		}
	} else {
		var resp *api.ExerciseTemplatesResponse
		resp, err = client.GetExerciseTemplates(opts.page, opts.limit)
		if resp != nil {
			exercises = resp.ExerciseTemplates
			pageCount = resp.PageCount
		}
	}
	if err != nil {
		return nil, 0, err
	}
	if exercises == nil {
		exercises = []api.ExerciseTemplate{}
	}
	return exercises, pageCount, nil
}

func runList(cmd *cobra.Command, args []string) error {
	opts := listOptions{all: listAll, custom: listCustom, page: listPage, limit: listLimit}
	if err := opts.validate(); err != nil {
		return err
	}

	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	printer := cmdutil.NewPrinter(cmd, cfg)

	allExercises, pageCount, err := fetchExercises(client, opts)
	if err != nil {
		return fmt.Errorf("failed to fetch exercises: %w", err)
	}

	steps := listSteps(cmd, opts, len(allExercises), pageCount)
	if printer.Structured() {
		result := map[string]interface{}{
			"exercise_templates": allExercises,
			"count":              len(allExercises),
		}
		return printer.PrintWithNext(result, steps)
	}

	table := output.NewSimpleTable([]string{"ID", "Title", "Primary Muscle", "Equipment", "Custom"})

	for _, ex := range allExercises {
		custom := "No"
		if ex.IsCustom {
			custom = "Yes"
		}

		table.AddRow(
			ex.ID,
			output.Truncate(output.Sanitize(ex.Title), 30),
			ex.PrimaryMuscleGroup,
			ex.Equipment,
			custom,
		)
	}

	out, err := printer.Formatter.Format(table)
	if err != nil {
		return err
	}
	output.Println(out)

	if quiet, _ := cmd.Flags().GetBool("quiet"); printer.Format == output.FormatTable && !quiet {
		output.Printf("\nShowing %d exercise(s)\n", len(allExercises))
	}

	printer.NextAfterList(steps)
	return nil
}

// listSteps returns the next commands after a list of count exercises. A search finds one
// of several hundred sooner than the next page does.
func listSteps(cmd *cobra.Command, opts listOptions, count, pageCount int) []string {
	steps := []string{cmdutil.Step(cmd, "exercise search", []string{"<query>"})}
	if count == 0 {
		return steps
	}
	steps = append(steps, cmdutil.Step(cmd, "exercise get", []string{"<exercise-id>"}))
	return append(steps, cmdutil.NextPage(cmd, "exercise list", opts.page, pageCount, cmdutil.Given(cmd, "limit")...)...)
}
