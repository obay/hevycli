package exercise

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
)

var (
	searchMuscle    string
	searchEquipment string
	searchLimit     int
	searchCustom    bool
)

// eraseProgress blanks the progress line and returns to its start.
const eraseProgress = "\r                    \r"

// stderrIsTerminal is a variable so that tests can stand in for a terminal.
var stderrIsTerminal = func() bool {
	return term.IsTerminal(int(os.Stderr.Fd()))
}

var searchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search exercise templates",
	Long: `Search for exercises by name, muscle group, or equipment.

An exercise matches when its title has every word of the query, in any order and in
any capitals: "incline press" finds "Incline Bench Press (Dumbbell)". A part of a word
is enough. Exercises with the whole query as it is written come first.

--muscle also looks at the secondary muscles. A part of a name is enough for --muscle and
--equipment. "hevycli exercise create --help" lists the names.

Search before you create an exercise: the Hevy API cannot delete one.

The search reads the template pages until it has --limit matches of the whole query. If
the number of pages changes while it reads them, it starts again once; if it changes
again, the command fails and prints no list.`,
	Example: `  hevycli exercise search "incline press"         # Every title with both words
  hevycli exercise search "press" --muscle chest  # Only chest exercises
  hevycli exercise search "" --equipment barbell  # Every barbell exercise, up to --limit`,
	Args: cmdutil.RequireArgs(1, "<query>"),
	RunE: runSearch,
}

func init() {
	searchCmd.Flags().StringVar(&searchMuscle, "muscle", "", "Filter by muscle group")
	searchCmd.Flags().StringVar(&searchEquipment, "equipment", "", "Filter by equipment type")
	searchCmd.Flags().IntVar(&searchLimit, "limit", 20, "Maximum number of results")
	searchCmd.Flags().BoolVar(&searchCustom, "custom", false, "Only custom exercises")
}

func runSearch(cmd *cobra.Command, args []string) error {
	if err := validateSearchLimit(searchLimit); err != nil {
		return err
	}

	query := strings.ToLower(args[0])

	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	printer := cmdutil.NewPrinter(cmd, cfg)

	// The progress line is for a person watching the terminal, never for
	// stdout or a file, which hold only the results.
	quiet, _ := cmd.Flags().GetBool("quiet")
	showProgress := printer.Format == output.FormatTable && !quiet && stderrIsTerminal()

	// A title with the whole query comes before one that only has its words: a script
	// that takes the first match got the former when only that matched.
	var whole, words []api.ExerciseTemplate
	var seen map[string]bool
	allRead := false // the last page was read, so there are no more matches

	_, err = cmdutil.FetchAllPages(func(page int) ([]api.ExerciseTemplate, int, int, error) {
		if page == 1 {
			// FetchAllPages asks for page 1 again when the page count changes,
			// so nothing from the first try may stay.
			if showProgress && seen != nil {
				_, _ = fmt.Fprint(cmd.ErrOrStderr(), eraseProgress)
			}
			whole, words = nil, nil
			seen = map[string]bool{}
		} else if showProgress {
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "\rSearching... page %d", page)
		}

		resp, err := client.GetExerciseTemplates(page, cmdutil.MaxExercisePageSize)
		if err != nil {
			return nil, 0, 0, err
		}
		for _, ex := range resp.ExerciseTemplates {
			// A template added between requests can shift one onto the next page.
			if seen[ex.ID] || !matchesFilters(ex, searchMuscle, searchEquipment, searchCustom) {
				continue
			}
			switch {
			case strings.Contains(strings.ToLower(ex.Title), query):
				whole = append(whole, ex)
			case hasWords(ex.Title, query):
				words = append(words, ex)
			default:
				continue
			}
			seen[ex.ID] = true
		}
		allRead = page >= resp.PageCount
		return resp.ExerciseTemplates, resp.Page, resp.PageCount, nil
	}, func([]api.ExerciseTemplate) bool { return len(whole) >= searchLimit })

	if showProgress {
		_, _ = fmt.Fprint(cmd.ErrOrStderr(), eraseProgress)
	}
	if err != nil {
		return fmt.Errorf("failed to fetch exercises: %w", err)
	}

	// results is never nil, so it encodes as [] in JSON.
	results := append(append([]api.ExerciseTemplate{}, whole...), words...)
	more := len(results) > searchLimit || !allRead
	results = results[:min(len(results), searchLimit)]
	steps := searchSteps(cmd, args[0], len(results), more)

	if printer.Structured() {
		result := map[string]interface{}{
			"exercise_templates": results,
			"count":              len(results),
			"query":              query,
		}
		return printer.PrintWithNext(result, steps)
	}

	if len(results) == 0 {
		output.Println("No exercises found matching your search criteria.")
		printer.NextAfterList(steps)
		return nil
	}

	table := output.NewSimpleTable([]string{"ID", "Title", "Primary Muscle", "Equipment"})

	for _, ex := range results {
		table.AddRow(
			ex.ID,
			output.Truncate(output.Sanitize(ex.Title), 35),
			ex.PrimaryMuscleGroup,
			ex.Equipment,
		)
	}

	out, err := printer.Formatter.Format(table)
	if err != nil {
		return err
	}
	output.Println(out)

	if printer.Format == output.FormatTable && !quiet {
		output.Printf("\nFound %d exercise(s)\n", len(results))
	}

	printer.NextAfterList(steps)
	return nil
}

// validateSearchLimit rejects a --limit that could never return results.
// Without it, a zero or negative limit skips the search loop and reports
// "no exercises found", which looks like an empty library.
func validateSearchLimit(limit int) error {
	if limit <= 0 {
		return cmdutil.InvalidInputf("invalid --limit %d: must be a positive integer", limit)
	}
	return nil
}

// hasWords reports whether title has every word of query, which is in lower case, in any
// order. A query without a word matches nothing.
func hasWords(title, query string) bool {
	title = strings.ToLower(title)
	words := strings.Fields(query)
	for _, word := range words {
		if !strings.Contains(title, word) {
			return false
		}
	}
	return len(words) > 0
}

// matchesFilters reports whether ex passes the filter flags of exercise search.
func matchesFilters(ex api.ExerciseTemplate, muscle, equipment string, custom bool) bool {
	if custom && !ex.IsCustom {
		return false
	}

	// Check muscle filter
	if muscle != "" {
		muscle = strings.ToLower(muscle)
		primaryMatch := strings.Contains(strings.ToLower(ex.PrimaryMuscleGroup), muscle)
		secondaryMatch := false
		for _, m := range ex.SecondaryMuscleGroups {
			if strings.Contains(strings.ToLower(m), muscle) {
				secondaryMatch = true
				break
			}
		}
		if !primaryMatch && !secondaryMatch {
			return false
		}
	}

	// Check equipment filter
	if equipment != "" {
		if !strings.Contains(strings.ToLower(ex.Equipment), strings.ToLower(equipment)) {
			return false
		}
	}

	return true
}

// searchSteps returns the next commands after a search that printed count exercises. more
// says that there can be others.
func searchSteps(cmd *cobra.Command, query string, count int, more bool) []string {
	same := []string{cmdutil.Quote(query)}
	filters := cmdutil.Given(cmd, "muscle", "equipment", "custom")
	switch {
	case count > 0:
		steps := []string{cmdutil.Step(cmd, "exercise get", []string{"<exercise-id>"})}
		if more {
			steps = append(steps, cmdutil.Step(cmd, "exercise search", same, append(filters, fmt.Sprintf("--limit %d", 2*searchLimit))...))
		}
		return steps
	case len(filters) > 0:
		return []string{cmdutil.Step(cmd, "exercise search", same)}
	}
	return []string{cmdutil.Step(cmd, "exercise search", []string{"<query>"}), "hevycli exercise create --help"}
}
