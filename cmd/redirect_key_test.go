package cmd

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-430: an HTTP client copies the api-key header to whatever host a redirect
// names. The key belongs to the configured host only, so the command has to stop
// there, before it sends anything to the other one.
func TestRedirectToAnotherHostDoesNotSendTheKey(t *testing.T) {
	commands := []struct {
		name     string
		args     []string
		path     string
		statuses []int
		details  string
	}{
		{
			"read", []string{"routine", "get", "r1"}, "/routines/r1",
			[]int{http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect},
			"The API key was not sent on to that address. Correct the API address (api.base_url or HEVYCLI_API_BASE_URL) and try again",
		},
		{
			"write", []string{"folder", "create", "Push"}, "/routine_folders",
			[]int{http.StatusTemporaryRedirect, http.StatusPermanentRedirect},
			"The change was not sent on to that address. Correct the API address (api.base_url or HEVYCLI_API_BASE_URL) and try again",
		},
	}
	for _, command := range commands {
		for _, status := range command.statuses {
			t.Run(command.name+"/"+strconv.Itoa(status), func(t *testing.T) {
				other := newFakeAPI(t, respond(http.StatusOK, `{"routine":{"id":"r1","title":"Push Day","exercises":[]},"routine_folder":{"id":7,"title":"Push"}}`))
				// The same machine under another host name.
				otherURL := strings.Replace(other.URL, "127.0.0.1", "localhost", 1)
				server := newFakeAPI(t, redirectTo(otherURL, status))

				res := newCLI(t, server.URL).run(append(command.args, "-o", "json")...)

				assert.Empty(t, other.requestKeys(), "API keys received by the other host")
				assert.Equal(t, []string{testAPIKey}, server.requestKeys())
				assert.Equal(t, api.ExitGeneralError, res.exitCode)
				assert.Empty(t, res.stdout)
				var got struct {
					Error struct{ Code, Message, Details string }
				}
				require.NoError(t, json.Unmarshal([]byte(res.stderr), &got), res.stderr)
				assert.Equal(t, "REDIRECTED", got.Error.Code)
				assert.Contains(t, got.Error.Message, server.URL+" redirects to "+otherURL+command.path)
				assert.Equal(t, command.details, got.Error.Details)
			})
		}
	}
}

// A redirect that stays on the configured host may still lead away from it.
func TestSecondRedirectToAnotherHostDoesNotSendTheKey(t *testing.T) {
	other := newFakeAPI(t, respond(http.StatusOK, `{"routine":{"id":"r1","title":"Push Day","exercises":[]}}`))
	second := newFakeAPI(t, redirectTo(strings.Replace(other.URL, "127.0.0.1", "localhost", 1), http.StatusFound))
	first := newFakeAPI(t, redirectTo(second.URL, http.StatusFound))

	res := newCLI(t, first.URL).run("routine", "get", "r1", "-o", "json")

	assert.Len(t, second.requestKeys(), 1)
	assert.Empty(t, other.requestKeys(), "API keys received by the other host")
	assert.Contains(t, res.stderr, `"REDIRECTED"`)
}

// A redirect without an address is reported as one for a read too, not as a
// reply in the wrong format.
func TestReadRedirectedToNowhereSaysSo(t *testing.T) {
	res := newCLI(t, newFakeAPI(t, respond(http.StatusFound, "")).URL).run("routine", "get", "r1", "-o", "json")

	assert.Equal(t, api.ExitGeneralError, res.exitCode)
	assert.Contains(t, res.stderr, `"REDIRECTED"`)
	assert.Contains(t, res.stderr, "without saying where")
}
