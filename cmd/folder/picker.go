package folder

import (
	"fmt"
	"strconv"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/tui/prompt"
)

// pickerPageSize is the largest pageSize GET /routine_folders accepts.
const pickerPageSize = 10

// loadFolderOptions returns every routine folder as a picker option, fetching
// all pages at the API's maximum page size.
func loadFolderOptions(client *api.Client) ([]prompt.SelectOption, error) {
	folders, err := cmdutil.FetchAllPages(func(page int) ([]api.RoutineFolder, int, int, error) {
		resp, err := client.GetRoutineFolders(page, pickerPageSize)
		if err != nil {
			return nil, 0, 0, err
		}
		return resp.RoutineFolders, resp.Page, resp.PageCount, nil
	}, nil)
	if err != nil {
		return nil, err
	}
	options := make([]prompt.SelectOption, len(folders))
	for i, f := range folders {
		options[i] = prompt.SelectOption{
			ID:          strconv.Itoa(f.ID),
			Title:       f.Title,
			Description: fmt.Sprintf("Index: %d", f.Index),
		}
	}
	return options, nil
}
