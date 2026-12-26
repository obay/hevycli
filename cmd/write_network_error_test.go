package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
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
		{"exercise create", []string{"exercise", "create", "--title", "Squat", "--muscle", "quadriceps"}, "hevycli exercise list --all"},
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
	refused := httptest.NewServer(http.NotFoundHandler())
	refused.Close()

	servers := []struct {
		name string
		url  string
		sent bool
	}{
		{"dropped before the answer", noAnswer.URL, true},
		{"dropped inside the answer", halfAnswer.URL, true},
		{"connection refused", refused.URL, false},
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
			})
		}
	}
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
