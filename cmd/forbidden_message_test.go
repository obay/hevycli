package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-196: every 403 was reported as "Hevy Pro subscription required for API
// access", so a user with a full free account never saw which limit was reached.
// The bodies are the examples in developers.hevy.com/openapi.json.
func TestForbiddenShowsTheMessageOfTheAPI(t *testing.T) {
	routine := inputFile(t, `{"routine":{"title":"Push Day","folder_id":null,"exercises":[]}}`)
	tests := []struct {
		name    string
		args    []string
		code    string
		message string
	}{
		{
			"routine limit", []string{"routine", "create", "--file", routine},
			"routine-limit-exceeded",
			"Free accounts are limited to 4 routines. Upgrade to Hevy Pro (https://hevy.com/plans) to create more.",
		},
		{
			"custom exercise limit", []string{"exercise", "create", "--title", "Cable Fly", "--muscle", "chest"},
			"exceeds-custom-exercise-limit",
			"Free accounts are limited to 7 custom exercises. Upgrade to Hevy Pro (https://hevy.com/plans) to create more.",
		},
	}
	for _, tt := range tests {
		for _, format := range []string{"table", "json"} {
			t.Run(tt.name+"/"+format, func(t *testing.T) {
				body, err := json.Marshal(map[string]string{"error": tt.code, "message": tt.message})
				require.NoError(t, err)
				server := newFakeAPI(t, respond(http.StatusForbidden, string(body)))

				res := newCLI(t, server.URL).run(append(tt.args, "--output", format)...)

				assert.Equal(t, api.ExitGeneralError, res.exitCode)
				assert.Contains(t, res.stderr, tt.message)
				assert.Contains(t, res.stderr, tt.code)
				assert.NotContains(t, res.stderr, "required for API access")
			})
		}
	}
}
