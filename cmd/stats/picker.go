package stats

import (
	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/tui/prompt"
)

// loadExerciseOptions returns the exercise templates as picker options. The
// option ID is the title, because progress matches exercises by name.
func loadExerciseOptions(client *api.Client) ([]prompt.SelectOption, error) {
	var exercises []api.ExerciseTemplate
	page := 1
	for {
		resp, err := client.GetExerciseTemplates(page, 10)
		if err != nil {
			return nil, err
		}
		exercises = append(exercises, resp.ExerciseTemplates...)
		if page >= resp.PageCount || len(exercises) > 500 {
			break
		}
		page++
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
