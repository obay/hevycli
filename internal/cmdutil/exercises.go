package cmdutil

import "github.com/obay/hevycli/internal/api"

// MaxExercisePageSize is the largest pageSize GET /exercise_templates accepts.
const MaxExercisePageSize = 100

// FetchAllExercises returns every exercise template, paging through
// GET /exercise_templates at the largest page size.
func FetchAllExercises(client *api.Client) ([]api.ExerciseTemplate, error) {
	items, err := FetchAllPages(func(page int) ([]api.ExerciseTemplate, int, int, error) {
		resp, err := client.GetExerciseTemplates(page, MaxExercisePageSize)
		if err != nil {
			return nil, 0, 0, err
		}
		return resp.ExerciseTemplates, resp.Page, resp.PageCount, nil
	}, nil)
	if err != nil {
		return nil, err
	}
	// A record inserted between requests can shift one onto the next page.
	return DedupByID(items, func(e api.ExerciseTemplate) string { return e.ID }), nil
}
