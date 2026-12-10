package workout

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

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
