package routine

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

func TestLoadRoutineOptions(t *testing.T) {
	var pageSizes []int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		size, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
		pageSizes = append(pageSizes, size)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"page": %d, "page_count": 2, "routines": [{"id": "r%d", "title": "Routine %d"}]}`, page, page, page)
	}))
	defer srv.Close()

	client := api.NewClient("k", api.WithBaseURL(srv.URL))
	options, err := loadRoutineOptions(client)
	require.NoError(t, err)

	require.Len(t, options, 2)
	assert.Equal(t, "r2", options[1].ID, "an item on page 2 is selectable")
	assert.Equal(t, "Routine 2", options[1].Title)
	require.Len(t, pageSizes, 2)
	for _, size := range pageSizes {
		assert.LessOrEqual(t, size, 10)
	}
}

func TestRoutineDescriptionDistinguishesDuplicates(t *testing.T) {
	folder := 7
	a := routineDescription(api.Routine{ID: "a", Title: "Push"})
	b := routineDescription(api.Routine{ID: "b", Title: "Push", FolderID: &folder})
	assert.NotEqual(t, a, b)
	assert.Contains(t, b, "folder 7")
	assert.Contains(t, b, "b")
}
