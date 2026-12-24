package cmd

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// HEV-166: config set and config init saved a key as valid when a wrong API
// address or a proxy answered 200 with a web page.
func TestConfigDoesNotSaveAKeyCheckedAgainstAWebPage(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		stdin string
	}{
		{"config set", []string{"config", "set", "api-key", "new-key"}, ""},
		{"config init", []string{"config", "init"}, "y\nnew-key\nmetric\ntable\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newFakeAPI(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write([]byte("<html>maintenance</html>"))
			})
			c := newCLI(t, server.URL)
			c.stdin = tt.stdin
			before := readConfig(t, c)

			res := c.run(tt.args...)

			assert.Equal(t, 1, res.exitCode)
			assert.Equal(t, []string{"new-key"}, server.requestKeys())
			assert.Contains(t, res.stdout, "FAILED")
			assert.Contains(t, res.stderr, "response is not a JSON workouts page")
			assert.Equal(t, before, readConfig(t, c))
		})
	}
}
