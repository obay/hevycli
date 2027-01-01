package cmd

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-417: a 5xx does not tell whether the change was saved. A gateway in front
// of Hevy can answer 502 or 504 although Hevy saved it, and Hevy can fail after
// the save. The error has to say so and name the command that shows whether the
// change is there. A 4xx is a refusal: nothing was saved.
func TestWriteAnsweredWithAnErrorStatusSaysWhetherItMayBeSaved(t *testing.T) {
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
		{"exercise create", []string{"exercise", "create", "--title", "Squat", "--muscle", "quadriceps"}, "hevycli exercise list --custom"},
	}
	replies := []struct {
		status     int
		body       string
		mayBeSaved bool
	}{
		{http.StatusInternalServerError, `{"error":"boom"}`, true},
		{http.StatusBadGateway, `<html>Bad Gateway</html>`, true},
		{http.StatusGatewayTimeout, ``, true},
		{http.StatusBadRequest, `{"error":"bad"}`, false},
		{http.StatusConflict, `{"error":"conflict"}`, false},
	}
	for _, command := range commands {
		for _, reply := range replies {
			t.Run(command.name+"/"+strconv.Itoa(reply.status), func(t *testing.T) {
				c := newCLI(t, newFakeAPI(t, respond(reply.status, reply.body)).URL)
				want := ""
				if reply.mayBeSaved {
					want = "Hevy may have received the request, so the change may have been saved. Check with '" + command.check + "' before you try again"
				}

				res := c.run(append(command.args, "-o", "json")...)
				assert.Equal(t, api.ExitGeneralError, res.exitCode)
				assert.Empty(t, res.stdout)
				var got struct {
					Error struct{ Code, Message, Details string }
				}
				require.NoError(t, json.Unmarshal([]byte(res.stderr), &got), res.stderr)
				assert.Equal(t, "API_ERROR", got.Error.Code)
				assert.Contains(t, got.Error.Message, "API returned status "+strconv.Itoa(reply.status))
				assert.Equal(t, want, got.Error.Details)

				plain := c.run(append(command.args, "-o", "plain")...).stderr
				if reply.mayBeSaved {
					assert.Contains(t, plain, want)
				} else {
					assert.NotContains(t, plain, "saved")
				}
			})
		}
	}
}

// A read changes nothing, so there is nothing to check.
func TestReadAnsweredWithAServerErrorDoesNotSpeakOfSaving(t *testing.T) {
	res := newCLI(t, newFakeAPI(t, respond(http.StatusBadGateway, ``)).URL).run("routine", "get", "r1")

	assert.Equal(t, api.ExitGeneralError, res.exitCode)
	assert.NotContains(t, res.stderr, "saved")
}
