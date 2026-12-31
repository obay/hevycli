package cmd

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-61: a workout file without is_private is refused before any request.
// Sent as it is, it would make a private workout public.
func TestWorkoutUpdateRequiresIsPrivate(t *testing.T) {
	for name, body := range map[string]string{
		"omitted": `{"workout":{"title":"Legs","exercises":[]}}`,
		"null":    `{"workout":{"title":"Legs","is_private":null,"exercises":[]}}`,
	} {
		t.Run(name, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, `{"workout":[{"id":"w1","title":"Legs"}]}`))
			file := filepath.Join(t.TempDir(), "workout.json")
			require.NoError(t, os.WriteFile(file, []byte(body), 0o600))

			res := newCLI(t, server.URL).run("workout", "update", "w1", "--file", file)

			assert.Equal(t, api.ExitGeneralError, res.exitCode)
			assert.Empty(t, res.stdout)
			assert.Contains(t, res.stderr, `Error: "is_private" is required in the workout file`)
			assert.Empty(t, server.requestKeys(), "requests sent")
		})
	}
}
