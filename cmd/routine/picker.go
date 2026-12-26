package routine

import (
	"fmt"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/tui/prompt"
)

// loadRoutineOptions returns every routine as a picker option, fetching all
// pages at the API's maximum page size.
func loadRoutineOptions(client *api.Client) ([]prompt.SelectOption, error) {
	routines, err := fetchAllRoutines(client)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch routines: %w", err)
	}
	options := make([]prompt.SelectOption, len(routines))
	for i, r := range routines {
		options[i] = prompt.SelectOption{
			ID:          r.ID,
			Title:       r.Title,
			Description: routineDescription(r),
		}
	}
	return options, nil
}

// routineDescription describes r in the picker. The folder and ID tell apart
// routines that share a title and exercise count.
func routineDescription(r api.Routine) string {
	desc := fmt.Sprintf("%d exercises", len(r.Exercises))
	if r.FolderID != nil {
		desc += fmt.Sprintf(" - folder %d", *r.FolderID)
	}
	return desc + " - " + r.ID
}
