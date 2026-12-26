package stats

import (
	"fmt"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/tui/prompt"
)

// loadExerciseOptions returns every exercise template as a picker option. The
// option ID is the title, because progress matches exercises by name.
func loadExerciseOptions(client *api.Client) ([]prompt.SelectOption, error) {
	exercises, err := cmdutil.FetchAllExercises(client)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch exercises: %w", err)
	}
	options := make([]prompt.SelectOption, len(exercises))
	for i, ex := range exercises {
		options[i] = prompt.SelectOption{
			ID:          ex.Title,
			Title:       ex.Title,
			Description: ex.PrimaryMuscleGroup + " • " + ex.Equipment,
		}
	}
	return options, nil
}
