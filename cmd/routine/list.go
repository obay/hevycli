package routine

import (
	"fmt"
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

Fetching every page is not a consistent snapshot: a routine added while it pages can
shift an item onto the next page (it is returned once), and an item can be
missed. Run the command again to check; this cannot be ruled out. If the number
of pages changes while it pages, the fetch starts again once; if it changes
again, the command fails and prints no list.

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
			return cmdutil.InvalidInputf("invalid folder ID %d: must be a positive integer", o.folder)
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
//
// pageCount is the number of pages that one page is of, and otherwise 0.
func fetchRoutines(client *api.Client, opts listOptions) (routines []api.Routine, pageCount int, err error) {
	switch {
	case opts.folderSet:
		routines, err = fetchAllRoutines(client)
		routines = filterByFolder(routines, opts.folder)
	case opts.all:
		routines, err = fetchAllRoutines(client)
	default:
		var resp *api.RoutinesResponse
		resp, err = client.GetRoutines(opts.page, opts.limit)
		if resp != nil {
			routines = resp.Routines
			pageCount = resp.PageCount
		}
	}
	if err != nil {
		return nil, 0, err
	}
	if routines == nil {
		routines = []api.Routine{}
	}
	return routines, pageCount, nil
}

// fetchAllRoutines pages through GET /routines until the last page.
func fetchAllRoutines(client *api.Client) ([]api.Routine, error) {
	items, err := cmdutil.FetchAllPages(func(page int) ([]api.Routine, int, int, error) {
		resp, err := client.GetRoutines(page, maxListPageSize)
		if err != nil {
			return nil, 0, 0, err
		}
		return resp.Routines, resp.Page, resp.PageCount, nil
	}, nil)
	if err != nil {
		return nil, err
	}
	// A record inserted between requests can shift one onto the next page.
	return cmdutil.DedupByID(items, func(r api.Routine) string { return r.ID }), nil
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

	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	printer := cmdutil.NewPrinter(cmd, cfg)

	allRoutines, pageCount, err := fetchRoutines(client, opts)
	if err != nil {
		return fmt.Errorf("failed to fetch routines: %w", err)
	}

	steps := listSteps(cmd, opts, len(allRoutines), pageCount)
	if printer.Structured() {
		result := map[string]interface{}{
			"routines": allRoutines,
			"count":    len(allRoutines),
		}
		return printer.PrintWithNext(result, steps)
	}

	out, err := printer.Formatter.Format(routineTable(allRoutines, cfg))
	if err != nil {
		return err
	}
	output.Println(out)

	if quiet, _ := cmd.Flags().GetBool("quiet"); printer.Format == output.FormatTable && !quiet {
		output.Printf("\nShowing %d routine(s)\n", len(allRoutines))
	}

	printer.NextAfterList(steps)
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

		updated := output.LocalDate(r.UpdatedAt, cfg.Display.DateFormat)

		table.AddRow(
			r.ID,
			output.Truncate(output.Sanitize(r.Title), 30),
			fmt.Sprintf("%d", len(r.Exercises)),
			output.Truncate(folder, 15),
			updated,
		)
	}

	return table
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

// listSteps returns the next commands after a list of count routines.
func listSteps(cmd *cobra.Command, opts listOptions, count, pageCount int) []string {
	switch {
	case count > 0:
		return append([]string{cmdutil.Step(cmd, "routine get", []string{"<routine-id>"})},
			cmdutil.NextPage(cmd, "routine list", opts.page, pageCount, cmdutil.Given(cmd, "limit")...)...)
	case opts.folderSet:
		return []string{cmdutil.Step(cmd, "routine list", nil), cmdutil.Step(cmd, "folder list", nil)}
	case opts.page > 1:
		return []string{cmdutil.Step(cmd, "routine list", nil)}
	}
	return []string{cmdutil.Step(cmd, "routine create", nil, "--file <routine.json>")}
}
