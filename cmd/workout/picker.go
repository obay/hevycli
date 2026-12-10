package workout

import (
	"fmt"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/tui/prompt"
)

// pickerPageSize is the largest pageSize GET /workouts accepts.
const pickerPageSize = 10

// loadWorkoutOptions returns every workout as a picker option, fetching all
// pages at the API's maximum page size.
func loadWorkoutOptions(client *api.Client) ([]prompt.SelectOption, error) {
	workouts, err := cmdutil.FetchAllPages(func(page int) ([]api.Workout, int, int, error) {
		resp, err := client.GetWorkouts(page, pickerPageSize)
		if err != nil {
			return nil, 0, 0, err
		}
		return resp.Workouts, resp.Page, resp.PageCount, nil
	}, nil)
	if err != nil {
		return nil, err
	}
	options := make([]prompt.SelectOption, len(workouts))
	for i, w := range workouts {
		options[i] = prompt.SelectOption{
			ID:          w.ID,
			Title:       w.Title,
			Description: w.StartTime.Local().Format("Jan 2, 2006") + " • " + fmt.Sprintf("%d exercises", len(w.Exercises)),
		}
	}
	return options, nil
}
