package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// workoutPages serves GET /v1/workouts from pagesFor(n), the pages of the
// account at the nth request. A workout is the weight in kg of its only set, so
// the total volume shows which workouts were counted.
func workoutPages(pagesFor func(request int) [][]int) http.HandlerFunc {
	var requests atomic.Int32
	return func(w http.ResponseWriter, r *http.Request) {
		pages := pagesFor(int(requests.Add(1)))
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		var workouts []string
		if page >= 1 && page <= len(pages) {
			for _, kg := range pages[page-1] {
				workouts = append(workouts, fmt.Sprintf(
					`{"id":"w%d","title":"Push","start_time":"2024-03-01T10:00:00Z","end_time":"2024-03-01T11:00:00Z",`+
						`"exercises":[{"title":"Bench Press","sets":[{"type":"normal","weight_kg":%d,"reps":1}]}]}`, kg, kg))
			}
		}
		respond(http.StatusOK, fmt.Sprintf(`{"page":%d,"page_count":%d,"workouts":[%s]}`,
			page, len(pages), strings.Join(workouts, ",")))(w, r)
	}
}

// HEV-292: a workout saved in the app while the history is fetched moves
// another one onto the next page. No workout may count twice, and none may be
// missing when the page count shows that the history changed.
func TestStatsSummaryWhenAWorkoutIsSavedDuringTheFetch(t *testing.T) {
	tests := []struct {
		name          string
		before, after [][]int // the pages at the first request, and from then on
		total         int
		volume        float64
	}{
		{"the page count stays the same",
			[][]int{{10, 100}, {1000}}, [][]int{{1, 10}, {100, 1000}}, 3, 1110},
		{"the new workout starts a new page",
			[][]int{{10}, {100}}, [][]int{{1}, {10}, {100}}, 3, 111},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := newCLI(t, newFakeAPI(t, workoutPages(func(request int) [][]int {
				if request == 1 {
					return tt.before
				}
				return tt.after
			})).URL)

			res := c.run("stats", "summary", "--period", "all", "-o", "json")

			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			var got struct {
				Workouts struct {
					Total int `json:"total"`
				} `json:"workouts"`
				Volume struct {
					TotalKg float64 `json:"total_kg"`
				} `json:"volume"`
			}
			require.NoError(t, json.Unmarshal([]byte(res.stdout), &got))
			assert.Equal(t, tt.total, got.Workouts.Total)
			assert.InDelta(t, tt.volume, got.Volume.TotalKg, 0.001)
		})
	}
}

// HEV-292: when the history cannot be fetched whole, stats fails and prints no
// numbers, instead of numbers that may be wrong.
func TestStatsFailsWhenTheHistoryIsNotWhole(t *testing.T) {
	keepsGrowing := workoutPages(func(request int) [][]int {
		return make([][]int, request+1)
	})
	wrongPage := respond(http.StatusOK, `{"page":1,"page_count":2,"workouts":[{"id":"w1","start_time":"2024-03-01T10:00:00Z"}]}`)

	tests := []struct {
		name    string
		handler http.HandlerFunc
		stderr  string
	}{
		{"the page count changes on both tries", keepsGrowing, "number of pages changed"},
		{"the API returns another page", wrongPage, "requested page 2 but the API returned page 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := newCLI(t, newFakeAPI(t, tt.handler).URL)

			res := c.run("stats", "summary", "--period", "all", "-o", "json")

			assert.NotEqual(t, 0, res.exitCode)
			assert.Empty(t, res.stdout)
			assert.Contains(t, res.stderr, tt.stderr)
		})
	}
}
