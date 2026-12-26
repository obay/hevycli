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
	"github.com/obay/hevycli/internal/tui/prompt"
)

var (
	searchMuscle    string
	searchEquipment string
	searchLimit     int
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

The search reads the template pages until it has --limit matches. If the number
of pages changes while it reads them, it starts again once; if it changes
again, the command fails and prints no list.

Examples:
  hevycli exercise search "bench"                    # Search by name
  hevycli exercise search "press" --muscle chest     # Filter by muscle
  hevycli exercise search "" --equipment barbell     # Filter by equipment only
  hevycli exercise search "curl" -o json             # Output as JSON`,
	Args: cmdutil.RequireArgs(1, "<query>"),
	RunE: runSearch,
}

func init() {
	searchCmd.Flags().StringVar(&searchMuscle, "muscle", "", "Filter by muscle group")
	searchCmd.Flags().StringVar(&searchEquipment, "equipment", "", "Filter by equipment type")
	searchCmd.Flags().IntVar(&searchLimit, "limit", 20, "Maximum number of results")
}

func runSearch(cmd *cobra.Command, args []string) error {
	if err := validateSearchLimit(searchLimit); err != nil {
		return err
	}

	var query string
	if len(args) > 0 {
		query = strings.ToLower(args[0])
	} else {
		// Interactive mode - prompt for search query
		var err error
		query, err = prompt.TextInput(
			"Search Exercises",
			"Enter search term...",
			"enter to search",
		)
		if err != nil {
			return err
		}
		query = strings.ToLower(query)
	}

	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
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

	// The progress line is for a person watching the terminal, never for
	// stdout or a file, which hold only the results.
	quiet, _ := cmd.Flags().GetBool("quiet")
	showProgress := outputFmt == "table" && !quiet && stderrIsTerminal()

	// results is never nil, so it encodes as [] in JSON.
	results := []api.ExerciseTemplate{}
	var seen map[string]bool

	_, err = cmdutil.FetchAllPages(func(page int) ([]api.ExerciseTemplate, int, int, error) {
		if page == 1 {
			// FetchAllPages asks for page 1 again when the page count changes,
			// so nothing from the first try may stay.
			if showProgress && seen != nil {
				fmt.Fprint(cmd.ErrOrStderr(), eraseProgress)
			}
			results = results[:0]
			seen = map[string]bool{}
		} else if showProgress {
			fmt.Fprintf(cmd.ErrOrStderr(), "\rSearching... page %d", page)
		}

		resp, err := client.GetExerciseTemplates(page, cmdutil.MaxExercisePageSize)
		if err != nil {
			return nil, 0, 0, err
		}
		for _, ex := range resp.ExerciseTemplates {
			if len(results) >= searchLimit {
				break
			}
			// A template added between requests can shift one onto the next page.
			if !seen[ex.ID] && matchesSearch(ex, query, searchMuscle, searchEquipment) {
				seen[ex.ID] = true
				results = append(results, ex)
			}
		}
		return resp.ExerciseTemplates, resp.Page, resp.PageCount, nil
	}, func([]api.ExerciseTemplate) bool { return len(results) >= searchLimit })

	if showProgress {
		fmt.Fprint(cmd.ErrOrStderr(), eraseProgress)
	}
	if err != nil {
		return fmt.Errorf("failed to fetch exercises: %w", err)
	}

	// Format output
	if outputFmt == "json" {
		result := map[string]interface{}{
			"exercise_templates": results,
			"count":              len(results),
			"query":              query,
		}
		out, err := formatter.Format(result)
		if err != nil {
			return err
		}
		fmt.Println(out)
	} else {
		if len(results) == 0 {
			fmt.Println("No exercises found matching your search criteria.")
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

		out, err := formatter.Format(table)
		if err != nil {
			return err
		}
		fmt.Println(out)

		if outputFmt == "table" && !quiet {
			fmt.Printf("\nFound %d exercise(s)\n", len(results))
		}
	}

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

func matchesSearch(ex api.ExerciseTemplate, query, muscle, equipment string) bool {
	// Check name match
	if query != "" && !strings.Contains(strings.ToLower(ex.Title), query) {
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
