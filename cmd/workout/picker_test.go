package workout

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

func TestLoadWorkoutOptions(t *testing.T) {
	var pageSizes []int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		size, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
		pageSizes = append(pageSizes, size)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"page": %d, "page_count": 2, "workouts": [{"id": "w%d", "title": "Workout %d", "start_time": "2026-07-01T10:00:00Z"}]}`, page, page, page)
	}))
	defer srv.Close()

	client := api.NewClient("k", api.WithBaseURL(srv.URL))
	options, err := loadWorkoutOptions(client)
	require.NoError(t, err)

	require.Len(t, options, 2)
	assert.Equal(t, "w2", options[1].ID, "an item on page 2 is selectable")
	assert.Equal(t, "Workout 2", options[1].Title)
	require.Len(t, pageSizes, 2)
	for _, size := range pageSizes {
		assert.LessOrEqual(t, size, 10)
	}
}

func TestWorkoutDescription(t *testing.T) {
	withLocal(t, time.UTC) // fixtures use UTC calendar days
	morning := api.Workout{ID: "aaaaaaaa-1111", StartTime: time.Date(2026, 7, 1, 7, 30, 0, 0, time.UTC)}
	evening := api.Workout{ID: "bbbbbbbb-2222", StartTime: time.Date(2026, 7, 1, 18, 45, 0, 0, time.UTC)}

	assert.Equal(t, "Jul 1, 2026 07:30 • 0 exercises • aaaaaaaa", workoutDescription(morning))
	assert.NotEqual(t, workoutDescription(morning), workoutDescription(evening))
	morning.ID = "w1"
	assert.Equal(t, "Jul 1, 2026 07:30 • 0 exercises • w1", workoutDescription(morning), "short IDs are kept whole")
}

// HEV-287: the API can leave out start_time.
func TestWorkoutDescription_ShowsDashForMissingStartTime(t *testing.T) {
	assert.Equal(t, "- • 0 exercises • w1", workoutDescription(api.Workout{ID: "w1"}))
}
