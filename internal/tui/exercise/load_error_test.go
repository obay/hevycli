package exercise

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/obay/hevycli/internal/api"
)

// HEV-286: the search and the table show their load error on screen, so it
// has to say what failed, once.
func TestLoadErrorSaysWhatFailed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)
	client := api.NewClient("k", api.WithBaseURL(srv.URL))
	want := "Error: failed to fetch exercises: " + api.ErrInvalidAPIKey.Error()

	search, _ := NewSearchModel(client).Update(loadExercises(client)())
	assert.Contains(t, search.View(), want)

	table, _ := NewTableModel(client).Update(tableLoadExercises(client)())
	assert.Contains(t, table.View(), want)
}
