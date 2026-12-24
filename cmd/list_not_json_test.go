package cmd

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/obay/hevycli/internal/api"
)

// HEV-184: a 200 reply that is not marked as JSON was shown as an empty account
// with exit code 0. Every command that reads a list must fail instead.
func TestListCommandsFailOnAReplyThatIsNotJSON(t *testing.T) {
	commands := []string{
		"workout list",
		"workout list --all",
		"routine list",
		"folder list",
		"exercise list",
		"exercise list --all",
		"exercise search squat",
		"stats summary",
		"stats records",
	}
	for _, command := range commands {
		t.Run(command, func(t *testing.T) {
			server := newFakeAPI(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header()["Content-Type"] = nil // a missing header, not one Go guesses
				_, _ = w.Write([]byte(`{"page":1,"page_count":1,"workouts":[{"id":"w1","title":"Legs"}]}`))
			})

			res := newCLI(t, server.URL).run(append(strings.Fields(command), "-o", "json")...)

			assert.Equal(t, api.ExitGeneralError, res.exitCode)
			assert.Empty(t, res.stdout)
			assert.Contains(t, res.stderr, `"DECODE_ERROR"`)
		})
	}
}
