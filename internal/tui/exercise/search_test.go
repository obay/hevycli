package exercise

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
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

// The browser must let the user pick the last template, however many the
// account has, in the fewest requests the API allows.
func TestSearchModelSelectsTemplateOnLastPage(t *testing.T) {
	client, pageSizes := newTemplateServer(t, 620)

	var m tea.Model = NewSearchModel(client)
	m, _ = m.Update(loadExercises(client)())
	assert.Contains(t, m.View(), "620 exercises found")

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Exercise 620")})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	selected := m.(SearchModel).Selected()
	require.NotNil(t, selected, "the last template is selectable")
	assert.Equal(t, "T620", selected.ID)
	assert.Equal(t, []int{100, 100, 100, 100, 100, 100, 100}, *pageSizes)
}
