package routine

import (
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/config"
	"github.com/obay/hevycli/internal/output"
)

// maxListPageSize is the largest pageSize GET /routines accepts.
const maxListPageSize = 10

var (
	listPage   int
	listLimit  int
	listAll    bool
	listFolder int
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List workout routines",
	Long: `List your Hevy workout routines (templates).

Without flags, the first page (10 routines) is shown. To fetch more, choose
one of:

  --all             every routine, all pages
  --folder ID       every routine in that folder (pages through all routines)
  --page, --limit   one page (up to 10 routines per page)

--all, --folder and --page/--limit cannot be combined with each other.

Examples:
  hevycli routine list                  # First page of routines
  hevycli routine list --all            # Every routine
  hevycli routine list --folder 123     # Every routine in folder 123
  hevycli routine list --page 2 --limit 5
  hevycli routine list -o json          # Output as JSON`,
	RunE: runList,
}

func init() {
	registerListFlags(listCmd)
}

// registerListFlags adds the list flags to cmd. The fetch modes --all,
// --folder and --page/--limit are mutually exclusive.
func registerListFlags(cmd *cobra.Command) {
	flags := cmd.Flags()
	flags.IntVar(&listPage, "page", 1, "Fetch one page: page number")
	flags.IntVar(&listLimit, "limit", maxListPageSize, "Fetch one page: routines per page (1-10)")
	flags.BoolVar(&listAll, "all", false, "Fetch every routine")
	flags.IntVar(&listFolder, "folder", 0, "Fetch every routine in this folder ID")

	cmd.MarkFlagsMutuallyExclusive("all", "page")
	cmd.MarkFlagsMutuallyExclusive("all", "limit")
	cmd.MarkFlagsMutuallyExclusive("folder", "page")
	cmd.MarkFlagsMutuallyExclusive("folder", "limit")
	cmd.MarkFlagsMutuallyExclusive("folder", "all")
}

// listOptions are the parsed fetch options of routine list.
type listOptions struct {
	all       bool
	page      int
	limit     int
	folder    int
	folderSet bool
}

// validate checks the folder ID and, in page mode only, the page flags.
func (o listOptions) validate() error {
	if o.folderSet {
		if o.folder <= 0 {
			return fmt.Errorf("invalid folder ID %d: must be a positive integer", o.folder)
		}
		return nil
	}
	if o.all {
		return nil
	}
	return cmdutil.ValidatePageFlags(o.page, o.limit, maxListPageSize)
}

// fetchRoutines fetches routines according to opts: every routine with all,
// every routine of one folder with folderSet, otherwise one page. The result
// is never nil, so it encodes as [] in JSON.
func fetchRoutines(client *api.Client, opts listOptions) ([]api.Routine, error) {
	var routines []api.Routine
	if opts.all || opts.folderSet {
		var err error
		routines, err = cmdutil.FetchAllPages(func(page int) ([]api.Routine, int, int, error) {
			resp, err := client.GetRoutines(page, maxListPageSize)
			if err != nil {
				return nil, 0, 0, err
			}
			return resp.Routines, resp.Page, resp.PageCount, nil
		}, nil)
		if err != nil {
			return nil, err
		}
		if opts.folderSet {
			routines = filterByFolder(routines, opts.folder)
		}
	} else {
		resp, err := client.GetRoutines(opts.page, opts.limit)
		if err != nil {
			return nil, err
		}
		routines = resp.Routines
	}
	if routines == nil {
		routines = []api.Routine{}
	}
	return routines, nil
}

func runList(cmd *cobra.Command, args []string) error {
	opts := listOptions{
		all:       listAll,
		page:      listPage,
		limit:     listLimit,
		folder:    listFolder,
		folderSet: cmd.Flags().Changed("folder"),
	}
	if err := opts.validate(); err != nil {
		return err
	}

	cfg, err := config.Load("")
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

	formatter := output.NewFormatter(output.Options{
		Format:  output.FormatType(outputFmt),
		NoColor: !cfg.Display.Color,
		Writer:  os.Stdout,
	})

	allRoutines, err := fetchRoutines(client, opts)
	if err != nil {
		return fmt.Errorf("failed to fetch routines: %w", err)
	}

	// Format output
	if outputFmt == "json" {
		result := map[string]interface{}{
			"routines": allRoutines,
			"count":    len(allRoutines),
		}
		out, err := formatter.Format(result)
		if err != nil {
			return err
		}
		fmt.Println(out)
	} else {
		out, err := formatter.Format(routineTable(allRoutines, cfg))
		if err != nil {
			return err
		}
		fmt.Println(out)

		if outputFmt == "table" {
			fmt.Printf("\nShowing %d routine(s)\n", len(allRoutines))
		}
	}

	return nil
}

// routineTable builds the human-readable routine list.
func routineTable(routines []api.Routine, cfg *config.Config) *output.SimpleTable {
	table := output.NewSimpleTable([]string{"ID", "Title", "Exercises", "Folder", "Updated"})

	for _, r := range routines {
		folder := "-"
		if r.FolderID != nil {
			folder = strconv.Itoa(*r.FolderID)
		}

		updated := r.UpdatedAt.Local().Format(cfg.Display.DateFormat)

		table.AddRow(
			r.ID,
			truncateString(r.Title, 30),
			fmt.Sprintf("%d", len(r.Exercises)),
			truncateString(folder, 15),
			updated,
		)
	}

	return table
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// filterByFolder returns the routines that belong to the folder with the
// given ID. Routines without a folder never match.
func filterByFolder(routines []api.Routine, id int) []api.Routine {
	var filtered []api.Routine
	for _, r := range routines {
		if r.FolderID != nil && *r.FolderID == id {
			filtered = append(filtered, r)
		}
	}
	return filtered
}
