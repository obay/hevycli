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

// HEV-428: an API error carries the body of the reply, so it must not reach the
// terminal as an escape sequence.
func TestLoadErrorReplacesControlCharacters(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("bad \x1b[2Jgateway\r\nsecond\u009b1Aline\a"))
	}))
	t.Cleanup(srv.Close)
	client := api.NewClient("k", api.WithBaseURL(srv.URL))

	t.Run("search", func(t *testing.T) {
		m, _ := NewSearchModel(client).Update(loadExercises(client)())
		assertErrorTextIsSafe(t, m.View())
	})
	t.Run("table", func(t *testing.T) {
		m, _ := NewTableModel(client).Update(tableLoadExercises(client)())
		assertErrorTextIsSafe(t, m.View())
	})
}

// assertErrorTextIsSafe checks the body of the error reply on a screen: control
// characters are spaces, and the line break is kept.
func assertErrorTextIsSafe(t *testing.T, view string) {
	t.Helper()
	assert.Contains(t, view, "API returned status 400: bad  [2Jgateway")
	assert.Contains(t, view, "second 1Aline")
	assert.NotContains(t, view, "gateway second")
	for _, control := range []string{"\x1b[2J", "\u009b", "\a", "\r"} {
		assert.NotContains(t, view, control)
	}
}
