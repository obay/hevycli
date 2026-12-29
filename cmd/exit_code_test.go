package cmd

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/output"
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
			url := refusedURL
			if tt.status != 0 {
				url = newFakeAPI(t, respond(tt.status, `{}`)).URL
			}
			c := newCLI(t, url)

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

// README "Error Codes" (HEV-84): a missing API key is an authentication error,
// like a key the API rejects, for every command that needs one.
func TestMissingAPIKeyIsAuthError(t *testing.T) {
	for _, args := range [][]string{
		{"workout", "list"},
		{"routine", "get", "r1"},
		{"exercise", "search", "bench"},
		{"folder", "list"},
		{"stats", "summary"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			c := newCLI(t, defaultURL)
			require.NoError(t, os.Remove(c.defaultConfig()))
			args := append(args, "-o")

			for _, format := range []string{"table", "plain"} {
				res := c.run(append(args, format)...)
				assert.Equal(t, api.ExitAuthError, res.exitCode, "%s: stderr: %s", format, res.stderr)
				assert.Contains(t, res.stderr, "API key not configured")
				assert.Contains(t, res.stderr, "hevycli config set api-key")
			}

			res := c.run(append(args, "json")...)
			assert.Equal(t, api.ExitAuthError, res.exitCode, "stderr: %s", res.stderr)
			var body output.ErrorResponse
			require.NoError(t, json.Unmarshal([]byte(res.stderr), &body), "stderr: %s", res.stderr)
			assert.Equal(t, "INVALID_API_KEY", body.Error.Code)
			assert.Equal(t, "API key not configured", body.Error.Message)
			assert.Contains(t, body.Error.Details, "hevycli config set api-key")
		})
	}
}
