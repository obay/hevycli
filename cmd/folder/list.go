package folder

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
func fetchFolders(client *api.Client, opts listOptions) ([]api.RoutineFolder, error) {
	var folders []api.RoutineFolder
	if opts.all {
		var err error
		folders, err = cmdutil.FetchAllPages(func(page int) ([]api.RoutineFolder, int, int, error) {
			resp, err := client.GetRoutineFolders(page, maxListPageSize)
			if err != nil {
				return nil, 0, 0, err
			}
			return resp.RoutineFolders, resp.Page, resp.PageCount, nil
		}, nil)
		if err != nil {
			return nil, err
		}
	} else {
		resp, err := client.GetRoutineFolders(opts.page, opts.limit)
		if err != nil {
			return nil, err
		}
		folders = resp.RoutineFolders
	}
	if folders == nil {
		folders = []api.RoutineFolder{}
	}
	return folders, nil
}

func runList(cmd *cobra.Command, args []string) error {
	opts := listOptions{all: listAll, page: listPage, limit: listLimit}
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

	allFolders, err := fetchFolders(client, opts)
	if err != nil {
		return fmt.Errorf("failed to fetch folders: %w", err)
	}

	// Format output
	if outputFmt == "json" {
		result := map[string]interface{}{
			"routine_folders": allFolders,
			"count":           len(allFolders),
		}
		out, err := formatter.Format(result)
		if err != nil {
			return err
		}
		fmt.Println(out)
	} else {
		if len(allFolders) == 0 {
			fmt.Println("No routine folders found.")
			return nil
		}

		out, err := formatter.Format(folderTable(allFolders, cfg))
		if err != nil {
			return err
		}
		fmt.Println(out)

		if outputFmt == "table" {
			fmt.Printf("\nShowing %d folder(s)\n", len(allFolders))
		}
	}

	return nil
}

// folderTable builds the human-readable folder list.
func folderTable(folders []api.RoutineFolder, cfg *config.Config) *output.SimpleTable {
	table := output.NewSimpleTable([]string{"ID", "Title", "Index", "Updated"})

	for _, f := range folders {
		updated := f.UpdatedAt.Local().Format(cfg.Display.DateFormat)
		table.AddRow(
			strconv.Itoa(f.ID),
			f.Title,
			fmt.Sprintf("%d", f.Index),
			updated,
		)
	}

	return table
}
