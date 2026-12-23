package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-71: exercise search reads the templates in the fewest requests the API
// allows, 100 per page, and stops as soon as it has --limit matches.
func TestExerciseSearchUsesTheLargestPage(t *testing.T) {
	const total = 250
	tests := []struct {
		name      string
		args      []string
		wantFirst string
		wantCount int
		wantPages []string
	}{
		{
			name:      "match on the last page",
			args:      []string{"Exercise 250"},
			wantFirst: "T250",
			wantCount: 1,
			wantPages: []string{"1/100", "2/100", "3/100"},
		},
		{
			name:      "stops once the limit is reached",
			args:      []string{"Exercise", "--limit", "120"},
			wantFirst: "T1",
			wantCount: 120,
			wantPages: []string{"1/100", "2/100"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mu sync.Mutex
			var pages []string
			server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
				page, _ := strconv.Atoi(r.URL.Query().Get("page"))
				size, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
				mu.Lock()
				pages = append(pages, fmt.Sprintf("%d/%d", page, size))
				mu.Unlock()
				if page < 1 || size < 1 || size > 100 {
					respond(http.StatusBadRequest, `{}`)(w, r)
					return
				}
				var items []string
				for i := (page-1)*size + 1; i <= min(page*size, total); i++ {
					items = append(items, fmt.Sprintf(`{"id":"T%d","title":"Exercise %d"}`, i, i))
				}
				respond(http.StatusOK, fmt.Sprintf(`{"page":%d,"page_count":%d,"exercise_templates":[%s]}`,
					page, (total+size-1)/size, strings.Join(items, ",")))(w, r)
			})

			args := append([]string{"exercise", "search"}, tt.args...)
			res := newCLI(t, server.URL).run(append(args, "-o", "json")...)
			require.Equal(t, api.ExitSuccess, res.exitCode, "stderr: %s", res.stderr)

			var got struct {
				Count     int `json:"count"`
				Templates []struct {
					ID string `json:"id"`
				} `json:"exercise_templates"`
			}
			require.NoError(t, json.Unmarshal([]byte(res.stdout), &got))
			assert.Equal(t, tt.wantCount, got.Count)
			require.Len(t, got.Templates, tt.wantCount)
			assert.Equal(t, tt.wantFirst, got.Templates[0].ID)
			mu.Lock()
			defer mu.Unlock()
			assert.Equal(t, tt.wantPages, pages)
		})
	}
}
