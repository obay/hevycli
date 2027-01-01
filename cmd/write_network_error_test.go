package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-408: when the connection breaks after a create or update was sent, Hevy may
// have saved the change. The error has to say so and name the command that shows
// whether the change is there. When hevycli never connected, nothing was sent, and
// the error must not send the user looking.
func TestWriteThatEndsInANetworkErrorSaysWhetherItMayBeSaved(t *testing.T) {
	workout := inputFile(t, `{"workout":{"title":"Leg Day","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","is_private":true,"exercises":[]}}`)
	routine := inputFile(t, `{"routine":{"title":"Push Day","exercises":[]}}`)
	commands := []struct {
		name  string
		args  []string
		check string
	}{
		{"workout create", []string{"workout", "create", "--file", workout}, "hevycli workout list --all"},
		{"workout update", []string{"workout", "update", "w1", "--file", workout}, "hevycli workout get w1"},
		{"routine create", []string{"routine", "create", "--file", routine}, "hevycli routine list --all"},
		{"routine update", []string{"routine", "update", "r1", "--file", routine}, "hevycli routine get r1"},
		{"folder create", []string{"folder", "create", "Push"}, "hevycli folder list --all"},
		{"exercise create", []string{"exercise", "create", "--muscle", "quadriceps", "--title", "Squat"}, "hevycli exercise list --custom"},
	}

	noAnswer := newFakeAPI(t, dropConnection)
	halfAnswer := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Length", "100")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"id":`)
		w.(http.Flusher).Flush()
		panic(http.ErrAbortHandler)
	})

	servers := []struct {
		name string
		url  string
		sent bool
	}{
		{"dropped before the answer", noAnswer.URL, true},
		{"dropped inside the answer", halfAnswer.URL, true},
		{"connection refused", refusedURL, false},
	}
	for _, command := range commands {
		for _, server := range servers {
			t.Run(command.name+"/"+server.name, func(t *testing.T) {
				c := newCLI(t, server.url)
				want := ""
				if server.sent {
					want = "Hevy may have received the request, so the change may have been saved. Check with '" + command.check + "' before you try again"
				}

				res := c.run(append(command.args, "-o", "json")...)
				assert.Equal(t, api.ExitNetworkError, res.exitCode)
				assert.Empty(t, res.stdout)
				var got struct {
					Error struct{ Code, Details string }
				}
				require.NoError(t, json.Unmarshal([]byte(res.stderr), &got), res.stderr)
				assert.Equal(t, "NETWORK_ERROR", got.Error.Code)
				assert.Equal(t, want, got.Error.Details)

				plain := c.run(append(command.args, "-o", "plain")...).stderr
				if server.sent {
					assert.Contains(t, plain, want)
				} else {
					assert.NotContains(t, plain, "saved")
				}

				// Sent again, a create that was saved is there twice. Nothing else may be next.
				next := strings.Fields(command.check)
				if !server.sent {
					next = append([]string{"hevycli"}, command.args...)
				}
				assertNextStep(t, c, command.args, next)
			})
		}
	}
}

// assertNextStep fails unless the error of args ends with one next step, the words of want,
// in JSON and in the view for people.
func assertNextStep(t *testing.T, c *cli, args, want []string) {
	t.Helper()
	asJSON := helpOf(t, c.start(append(slices.Clone(args), "-o", "json")...).stderr)
	view := nextLines(c.start(args...).stderr)
	require.Len(t, asJSON, 1)
	require.Len(t, view, 1)
	assert.Equal(t, append(slices.Clone(want), "-o", "json"), shellWords(t, asJSON[0]))
	assert.Equal(t, want, shellWords(t, view[0]))
}

// A read changes nothing, so there is nothing to check.
func TestReadThatEndsInANetworkErrorDoesNotSpeakOfSaving(t *testing.T) {
	res := newCLI(t, newFakeAPI(t, dropConnection).URL).run("routine", "get", "r1")

	assert.Equal(t, api.ExitNetworkError, res.exitCode)
	assert.NotContains(t, res.stderr, "saved")
}

// dropConnection reads the request and closes the connection without an answer.
func dropConnection(_ http.ResponseWriter, r *http.Request) {
	_, _ = io.Copy(io.Discard, r.Body)
	panic(http.ErrAbortHandler)
}
