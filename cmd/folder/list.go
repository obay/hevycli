package folder

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/config"
	"github.com/obay/hevycli/internal/output"
)

// maxListPageSize is the largest pageSize GET /routine_folders accepts.
const maxListPageSize = 10

var (
	listPage  int
	listLimit int
	listAll   bool
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List routine folders",
	Long: `List your Hevy routine folders.

Without flags, the first page (10 folders) is shown. To fetch more, choose
one of:

  --all             every folder, all pages
  --page, --limit   one page (up to 10 folders per page)

--all cannot be combined with --page or --limit.

Fetching every page is not a consistent snapshot: a folder added while it pages can
shift an item onto the next page (it is returned once), and an item can be
missed. Run the command again to check; this cannot be ruled out. If the number
of pages changes while it pages, the fetch starts again once; if it changes
again, the command fails and prints no list.

Examples:
  hevycli folder list                   # First page of folders
  hevycli folder list --all             # Every folder
  hevycli folder list --page 2 --limit 5
  hevycli folder list -o json           # Output as JSON`,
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
	flags.IntVar(&listLimit, "limit", maxListPageSize, "Fetch one page: folders per page (1-10)")
	flags.BoolVar(&listAll, "all", false, "Fetch every folder")

	cmd.MarkFlagsMutuallyExclusive("all", "page")
	cmd.MarkFlagsMutuallyExclusive("all", "limit")
}

// listOptions are the parsed fetch options of folder list.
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

// fetchFolders fetches every folder with all, otherwise one page. The result
// is never nil, so it encodes as [] in JSON.
//
// pageCount is the number of pages that one page is of, and otherwise 0.
func fetchFolders(client *api.Client, opts listOptions) (folders []api.RoutineFolder, pageCount int, err error) {
	if opts.all {
		folders, err = fetchAllFolders(client)
	} else {
		var resp *api.RoutineFoldersResponse
		resp, err = client.GetRoutineFolders(opts.page, opts.limit)
		if resp != nil {
			folders = resp.RoutineFolders
			pageCount = resp.PageCount
		}
	}
	if err != nil {
		return nil, 0, err
	}
	if folders == nil {
		folders = []api.RoutineFolder{}
	}
	return folders, pageCount, nil
}

// fetchAllFolders pages through GET /routine_folders until the last page.
func fetchAllFolders(client *api.Client) ([]api.RoutineFolder, error) {
	items, err := cmdutil.FetchAllPages(func(page int) ([]api.RoutineFolder, int, int, error) {
		resp, err := client.GetRoutineFolders(page, maxListPageSize)
		if err != nil {
			return nil, 0, 0, err
		}
		return resp.RoutineFolders, resp.Page, resp.PageCount, nil
	}, nil)
	if err != nil {
		return nil, err
	}
	// A record inserted between requests can shift one onto the next page.
	return cmdutil.DedupByID(items, func(f api.RoutineFolder) string { return strconv.Itoa(f.ID) }), nil
}

func runList(cmd *cobra.Command, args []string) error {
	opts := listOptions{all: listAll, page: listPage, limit: listLimit}
	if err := opts.validate(); err != nil {
		return err
	}

	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	printer := cmdutil.NewPrinter(cmd, cfg)

	allFolders, pageCount, err := fetchFolders(client, opts)
	if err != nil {
		return fmt.Errorf("failed to fetch folders: %w", err)
	}

	steps := listSteps(cmd, opts, len(allFolders), pageCount)
	if printer.Structured() {
		result := map[string]interface{}{
			"routine_folders": allFolders,
			"count":           len(allFolders),
		}
		return printer.PrintWithNext(result, steps)
	}

	if len(allFolders) == 0 {
		output.Println("No routine folders found.")
		printer.NextAfterList(steps)
		return nil
	}

	out, err := printer.Formatter.Format(folderTable(allFolders, cfg))
	if err != nil {
		return err
	}
	output.Println(out)

	if quiet, _ := cmd.Flags().GetBool("quiet"); printer.Format == output.FormatTable && !quiet {
		output.Printf("\nShowing %d folder(s)\n", len(allFolders))
	}

	printer.NextAfterList(steps)
	return nil
}

// folderTable builds the human-readable folder list.
func folderTable(folders []api.RoutineFolder, cfg *config.Config) *output.SimpleTable {
	table := output.NewSimpleTable([]string{"ID", "Title", "Index", "Updated"})

	for _, f := range folders {
		updated := output.LocalDate(f.UpdatedAt, cfg.Display.DateFormat)
		table.AddRow(
			strconv.Itoa(f.ID),
			f.Title,
			fmt.Sprintf("%d", f.Index),
			updated,
		)
	}

	return table
}

// listSteps returns the next commands after a list of count folders.
func listSteps(cmd *cobra.Command, opts listOptions, count, pageCount int) []string {
	switch {
	case count > 0:
		return append([]string{cmdutil.Step(cmd, "routine list", nil, "--folder <folder-id>")},
			cmdutil.NextPage(cmd, "folder list", opts.page, pageCount, cmdutil.Given(cmd, "limit")...)...)
	case opts.page > 1:
		return []string{cmdutil.Step(cmd, "folder list", nil)}
	}
	return []string{cmdutil.Step(cmd, "folder create", []string{"<title>"})}
}
