package prompt

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/obay/hevycli/internal/api"
)

// HEV-428: an API error carries the body of the reply, so it must not reach the
// terminal as an escape sequence.
func TestSearchSelectLoadErrorReplacesControlCharacters(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("bad \x1b[2Jgateway\r\nsecond\u009b1Aline\a"))
	}))
	t.Cleanup(srv.Close)
	client := api.NewClient("k", api.WithBaseURL(srv.URL))

	load := loadOptions(func() ([]SelectOption, error) {
		_, err := client.GetRoutines(1, 10)
		return nil, err
	})
	m, _ := newSearchSelectModel(SearchSelectConfig{}).Update(load())
	assertErrorTextIsSafe(t, m.View())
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
