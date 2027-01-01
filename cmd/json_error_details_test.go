package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-225: a JSON error keeps code, message and details apart. The message
// says what failed and why, without the code or the details; an error without
// details has no details field. Text output still shows all of it on one line.
func TestJSONErrorKeepsMessageAndDetailsApart(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     string
		want     map[string]any
		wantText string
	}{
		{
			"with details", http.StatusForbidden,
			`{"error":"some-limit","message":"The limit is reached."}`,
			map[string]any{
				"code":    "FORBIDDEN",
				"message": "failed to fetch workouts: The limit is reached.",
				"details": "some-limit",
				"status":  float64(403),
			},
			"failed to fetch workouts: FORBIDDEN: The limit is reached. (some-limit)",
		},
		{
			"without details", http.StatusTeapot, `{}`,
			map[string]any{
				"code":    "API_ERROR",
				"message": "failed to fetch workouts: API returned status 418: {}",
				"status":  float64(418),
			},
			"failed to fetch workouts: API_ERROR: API returned status 418: {}",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newCLI(t, newFakeAPI(t, respond(tt.status, tt.body)).URL)

			res := c.run("workout", "list", "-o", "json")
			var got struct {
				Error map[string]any `json:"error"`
			}
			require.NoError(t, json.Unmarshal([]byte(res.stderr), &got), res.stderr)
			assert.NotEmpty(t, got.Error["timestamp"])
			delete(got.Error, "timestamp")
			assert.Equal(t, tt.want, got.Error)

			assert.Contains(t, c.run("workout", "list", "-o", "plain").stderr, tt.wantText)
		})
	}
}
