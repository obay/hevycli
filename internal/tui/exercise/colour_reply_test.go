//go:build darwin || linux

package exercise

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/tui/ttytest"
)

// HEV-491: a late reply to the colour query is not typed text, so it neither opens
// the search box of the table nor goes into the one of the search.
func TestExerciseScreensIgnoreLateColourReply(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"page": 1, "page_count": 1, "exercise_templates": [{"id": "T1", "title": "Bench Press"}]}`)
	}))
	t.Cleanup(srv.Close)
	client := api.NewClient("k", api.WithBaseURL(srv.URL))
	pick := ttytest.Step{Wait: "Bench Press", Keys: ttytest.ColourReply + "\r"}

	t.Run("table", func(t *testing.T) {
		var result TableResult
		var err error
		ttytest.Run(t, func() { result, err = RunTable(client) }, pick)
		require.NoError(t, err)
		require.NotNil(t, result.Selected)
		assert.Equal(t, "T1", result.Selected.ID)
	})

	t.Run("search", func(t *testing.T) {
		var selected *api.ExerciseTemplate
		var err error
		ttytest.Run(t, func() { selected, err = Run(client) }, pick)
		require.NoError(t, err)
		require.NotNil(t, selected)
		assert.Equal(t, "T1", selected.ID)
	})
}
