package cmd

import (
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// README "Exit Codes" and "Error Codes": an API failure sets the process exit
// code in every output format, and with -o json its code is on stderr.
func TestAPIErrorSetsExitCodeAndJSONCode(t *testing.T) {
	tests := []struct {
		name     string
		status   int // 0: the connection is refused
		wantExit int
		wantCode string
	}{
		{"unauthorized", http.StatusUnauthorized, api.ExitAuthError, "INVALID_API_KEY"},
		{"rate limited", http.StatusTooManyRequests, api.ExitRateLimited, "RATE_LIMITED"},
		{"not found", http.StatusNotFound, api.ExitNotFound, "NOT_FOUND"},
		{"connection refused", 0, api.ExitNetworkError, "NETWORK_ERROR"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newFakeAPI(t, respond(tt.status, `{}`))
			if tt.status == 0 {
				server.Close()
			}
			c := newCLI(t, server.URL)

			for _, format := range []string{"table", "plain", "json"} {
				res := c.run("workout", "get", "w1", "-o", format)
				assert.Equal(t, tt.wantExit, res.exitCode, "%s: stderr: %s", format, res.stderr)
				if format != "json" {
					continue
				}
				var body struct {
					Error struct {
						Code string `json:"code"`
					} `json:"error"`
				}
				require.NoError(t, json.Unmarshal([]byte(res.stderr), &body), "stderr: %s", res.stderr)
				assert.Equal(t, tt.wantCode, body.Error.Code)
			}
		})
	}
}

func TestMissingAPIKeyExitsWithGeneralError(t *testing.T) {
	c := newCLI(t, defaultURL)
	require.NoError(t, os.Remove(c.defaultConfig()))

	res := c.run("workout", "get", "w1")

	assert.Equal(t, api.ExitGeneralError, res.exitCode)
	assert.Contains(t, res.stderr, "API key not configured")
}
