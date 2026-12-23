package stats

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// newTemplateServer serves total exercise templates, titled "Exercise 1" and
// so on, paged like the API. It records the pageSize of every request.
func newTemplateServer(t *testing.T, total int) (*api.Client, *[]int) {
	t.Helper()
	var pageSizes []int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		size, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
		pageSizes = append(pageSizes, size)
		if page < 1 || size < 1 || size > 100 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var items []string
		for i := (page-1)*size + 1; i <= min(page*size, total); i++ {
			items = append(items, fmt.Sprintf(`{"id": "T%d", "title": "Exercise %d", "primary_muscle_group": "chest", "equipment": "barbell"}`, i, i))
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"page": %d, "page_count": %d, "exercise_templates": [%s]}`, page, (total+size-1)/size, strings.Join(items, ","))
	}))
	t.Cleanup(srv.Close)
	return api.NewClient("k", api.WithBaseURL(srv.URL)), &pageSizes
}

// The picker must offer every template, however many the account has, in the
// fewest requests the API allows.
func TestLoadExerciseOptionsLoadsEveryPage(t *testing.T) {
	client, pageSizes := newTemplateServer(t, 620)

	options, err := loadExerciseOptions(client)
	require.NoError(t, err)

	require.Len(t, options, 620)
	last := options[619]
	assert.Equal(t, "Exercise 620", last.ID)
	assert.Equal(t, "Exercise 620", last.Title)
	assert.Equal(t, "chest • barbell", last.Description)
	assert.Equal(t, []int{100, 100, 100, 100, 100, 100, 100}, *pageSizes)
}

func TestLoadExerciseOptionsEmptyAccount(t *testing.T) {
	client, _ := newTemplateServer(t, 0)

	options, err := loadExerciseOptions(client)
	require.NoError(t, err)
	assert.Empty(t, options)
}
