package routine

import (
	"fmt"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/tui/prompt"
)

// pickerPageSize is the largest pageSize GET /routines accepts.
const pickerPageSize = 10

// loadRoutineOptions returns every routine as a picker option, fetching all
// pages at the API's maximum page size.
func loadRoutineOptions(client *api.Client) ([]prompt.SelectOption, error) {
	routines, err := cmdutil.FetchAllPages(func(page int) ([]api.Routine, int, int, error) {
		resp, err := client.GetRoutines(page, pickerPageSize)
		if err != nil {
			return nil, 0, 0, err
		}
		return resp.Routines, resp.Page, resp.PageCount, nil
	}, nil)
	if err != nil {
		return nil, err
	}
	options := make([]prompt.SelectOption, len(routines))
	for i, r := range routines {
		options[i] = prompt.SelectOption{
			ID:          r.ID,
			Title:       r.Title,
			Description: fmt.Sprintf("%d exercises", len(r.Exercises)),
		}
	}
	return options, nil
}
