package workout

import (
	"fmt"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/output"
	"github.com/obay/hevycli/internal/tui/prompt"
)

// shortIDLen is how many leading characters of a workout ID the picker shows.
const shortIDLen = 8

// loadWorkoutOptions returns every workout as a picker option, fetching all
// pages at the API's maximum page size.
func loadWorkoutOptions(client *api.Client) ([]prompt.SelectOption, error) {
	workouts, err := fetchAllWorkouts(client, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch workouts: %w", err)
	}
	options := make([]prompt.SelectOption, len(workouts))
	for i, w := range workouts {
		options[i] = prompt.SelectOption{
			ID:          w.ID,
			Title:       w.Title,
			Description: workoutDescription(w),
		}
	}
	return options, nil
}

// workoutDescription describes w in the picker. The start time and short ID
// tell apart workouts that share a title, day and exercise count.
func workoutDescription(w api.Workout) string {
	id := w.ID
	if len(id) > shortIDLen {
		id = id[:shortIDLen]
	}
	return fmt.Sprintf("%s • %d exercises • %s", output.LocalDate(w.StartTime, "Jan 2, 2006 15:04"), len(w.Exercises), id)
}
