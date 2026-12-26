package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-414: after a 301, 302 or 303, an HTTP client asks the new address with a
// GET and no body, so a create or update is lost on the way. The error has to
// say that the change was not sent on, and which address to correct. It must not
// say that the change may be saved.
func TestRedirectedWriteSaysItWasNotSentOn(t *testing.T) {
	workout := inputFile(t, `{"workout":{"title":"Leg Day","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","is_private":true,"exercises":[]}}`)
	routine := inputFile(t, `{"routine":{"title":"Push Day","exercises":[]}}`)
	commands := []struct {
		name string
		args []string
		path string
	}{
		{"workout create", []string{"workout", "create", "--file", workout}, "/workouts"},
		{"workout update", []string{"workout", "update", "w1", "--file", workout}, "/workouts/w1"},
		{"routine create", []string{"routine", "create", "--file", routine}, "/routines"},
		{"routine update", []string{"routine", "update", "r1", "--file", routine}, "/routines/r1"},
		{"folder create", []string{"folder", "create", "Push"}, "/routine_folders"},
		{"exercise create", []string{"exercise", "create", "--title", "Squat", "--muscle", "quadriceps"}, "/exercise_templates"},
	}
	for _, command := range commands {
		for _, status := range []int{http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther} {
			t.Run(command.name+"/"+strconv.Itoa(status), func(t *testing.T) {
				var followed atomic.Int32
				target := newFakeAPI(t, func(w http.ResponseWriter, _ *http.Request) {
					followed.Add(1)
					respond(http.StatusOK, `{}`)(w, nil)
				})
				server := newFakeAPI(t, redirectTo(target.URL, status))
				c := newCLI(t, server.URL)

				res := c.run(append(command.args, "-o", "json")...)
				assert.Equal(t, api.ExitGeneralError, res.exitCode)
				assert.Empty(t, res.stdout)
				var got struct {
					Error struct{ Code, Message, Details string }
				}
				require.NoError(t, json.Unmarshal([]byte(res.stderr), &got), res.stderr)
				assert.Equal(t, "REDIRECTED", got.Error.Code)
				assert.Contains(t, got.Error.Message, server.URL+" redirects to "+target.URL+command.path)
				assert.Equal(t, "The change was not sent on to that address. Correct the API address (api.base_url or HEVYCLI_API_BASE_URL) and try again", got.Error.Details)

				plain := c.run(append(command.args, "-o", "plain")...).stderr
				assert.Contains(t, plain, "The change was not sent on")
				assert.NotContains(t, plain, "saved")
				assert.Zero(t, followed.Load(), "requests to the new address")
			})
		}
	}
}

// A redirect without an address cannot be followed at all.
func TestWriteRedirectedToNowhereSaysItWasNotSentOn(t *testing.T) {
	res := newCLI(t, newFakeAPI(t, respond(http.StatusFound, "")).URL).run("folder", "create", "Push", "-o", "json")

	assert.Equal(t, api.ExitGeneralError, res.exitCode)
	assert.Contains(t, res.stderr, `"REDIRECTED"`)
	assert.Contains(t, res.stderr, "without saying where")
	assert.NotContains(t, res.stderr, "saved")
}

// A 307 or 308 keeps the method and the body, so the change arrives.
func TestWriteRedirectedWithItsBodyIsSaved(t *testing.T) {
	for _, status := range []int{http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			var method, body string
			target := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
				sent, _ := io.ReadAll(r.Body)
				method, body = r.Method, string(sent)
				respond(http.StatusCreated, `{"routine_folder":{"id":7,"title":"Push"}}`)(w, r)
			})

			res := newCLI(t, newFakeAPI(t, redirectTo(target.URL, status)).URL).run("folder", "create", "Push", "-o", "json")

			assert.Equal(t, api.ExitSuccess, res.exitCode, res.stderr)
			assert.Equal(t, http.MethodPost, method)
			assert.Contains(t, body, "Push")
		})
	}
}

// A read arrives complete after any redirect.
func TestRedirectedReadIsFollowed(t *testing.T) {
	target := newFakeAPI(t, respond(http.StatusOK, `{"routine":{"id":"r1","title":"Push Day","exercises":[]}}`))

	res := newCLI(t, newFakeAPI(t, redirectTo(target.URL, http.StatusMovedPermanently)).URL).run("routine", "get", "r1", "-o", "json")

	assert.Equal(t, api.ExitSuccess, res.exitCode, res.stderr)
	assert.Contains(t, res.stdout, "Push Day")
}

// redirectTo answers every request with a redirect to the same path at base.
func redirectTo(base string, status int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, base+r.URL.RequestURI(), status)
	}
}
