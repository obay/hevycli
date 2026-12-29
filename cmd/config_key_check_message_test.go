package cmd

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// HEV-247: config set said "invalid API key" for every failed
// key check, also when the cause was the network, a rate limit or a wrong
// api.base_url. Only a key that the API rejects is invalid.
func TestConfigSaysWhyTheKeyCheckFailed(t *testing.T) {
	const (
		invalid    = "invalid API key: "
		notChecked = "the API key could not be checked, so it was not saved: "
	)
	status := func(code int) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(code) }
	}
	checks := []struct {
		name     string
		handler  http.HandlerFunc // nil when nothing listens
		message  string
		exitCode int
	}{
		{"rejected key", status(http.StatusUnauthorized), invalid + "INVALID_API_KEY: ", 3},
		{"no Hevy Pro", status(http.StatusForbidden), notChecked + "FORBIDDEN: ", 1},
		{"wrong address", status(http.StatusNotFound), notChecked + "NOT_FOUND: ", 6},
		{"rate limit", status(http.StatusTooManyRequests), notChecked + "RATE_LIMITED: ", 4},
		{"server error", status(http.StatusInternalServerError), notChecked + "API_ERROR: ", 1},
		{"web page", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html>maintenance</html>"))
		}, notChecked + "DECODE_ERROR: ", 1},
		{"no connection", nil, notChecked + "NETWORK_ERROR: ", 5},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			url := refusedURL
			if check.handler != nil {
				url = newFakeAPI(t, check.handler).URL
			}
			c := newCLI(t, url)
			before := readConfig(t, c)

			res := c.run("config", "set", "api-key", "new-key")

			assert.Contains(t, res.stderr, check.message)
			if !strings.HasPrefix(check.message, invalid) {
				assert.NotContains(t, res.stderr, "invalid API key")
			}
			assert.Equal(t, check.exitCode, res.exitCode)
			assert.Contains(t, res.stdout, "FAILED")
			assert.Equal(t, before, readConfig(t, c))
		})
	}
}
