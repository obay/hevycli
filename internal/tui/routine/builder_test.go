package routine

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

// The builder must let the user add the last template, however many the
// account has, in the fewest requests the API allows.
func TestBuilderAddsTemplateOnLastPage(t *testing.T) {
	client, pageSizes := newTemplateServer(t, 620)

	builder := NewBuilderModel(client)
	builder.titleInput.SetValue("Push day")
	var m tea.Model = builder
	m, _ = m.Update(loadTemplates(client)())
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	assert.Contains(t, m.View(), "620 exercises found")

	for range 619 {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	exercises := m.(BuilderModel).exercises
	require.Len(t, exercises, 1)
	assert.Equal(t, "T620", exercises[0].Template.ID, "the last template can be added")
	assert.Equal(t, []int{100, 100, 100, 100, 100, 100, 100}, *pageSizes)
}
