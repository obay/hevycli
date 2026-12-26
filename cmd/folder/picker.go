package folder

import (
	"fmt"
	"strconv"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/tui/prompt"
)

// loadFolderOptions returns every routine folder as a picker option, fetching
// all pages at the API's maximum page size.
func loadFolderOptions(client *api.Client) ([]prompt.SelectOption, error) {
	folders, err := fetchAllFolders(client)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch folders: %w", err)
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
