package cmd

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/output"
)

// HEV-286: a network or decode error said what failed twice, as in "failed to
// fetch workouts: failed to fetch workouts: ...". Every command that calls the
// API says it once, followed by the reason.
func TestNetworkAndDecodeErrorsSayWhatFailedOnce(t *testing.T) {
	workoutFile := inputFile(t, `{"workout":{"title":"Leg Day","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","is_private":true,"exercises":[]}}`)
	routineFile := inputFile(t, `{"routine":{"title":"Push Day","exercises":[]}}`)
	commands := []struct {
		args []string
		want string
	}{
		{[]string{"workout", "list"}, "failed to fetch workouts: "},
		{[]string{"workout", "list", "--all"}, "failed to fetch workouts: "},
		{[]string{"workout", "get", "w1"}, "failed to fetch workout: "},
		{[]string{"workout", "count"}, "failed to fetch workout count: "},
		{[]string{"workout", "events", "--all"}, "failed to fetch workout events: "},
		{[]string{"workout", "create", "--file", workoutFile}, "failed to create workout: "},
		{[]string{"workout", "update", "w1", "--file", workoutFile}, "failed to update workout: "},
		{[]string{"workout", "start", "--routine", "r1"}, "failed to load routine: "},
		{[]string{"routine", "list"}, "failed to fetch routines: "},
		{[]string{"routine", "get", "r1"}, "failed to fetch routine: "},
		{[]string{"routine", "create", "--file", routineFile}, "failed to create routine: "},
		{[]string{"routine", "update", "r1", "--file", routineFile}, "failed to update routine: "},
		{[]string{"folder", "list"}, "failed to fetch folders: "},
		{[]string{"folder", "get", "1"}, "failed to fetch folder: "},
		{[]string{"folder", "create", "Push"}, "failed to create folder: "},
		{[]string{"exercise", "list"}, "failed to fetch exercises: "},
		{[]string{"exercise", "get", "T1"}, "failed to fetch exercise: "},
		{[]string{"exercise", "search", "squat"}, "failed to fetch exercises: "},
		{[]string{"exercise", "create", "--title", "Squat", "--muscle", "quadriceps"}, "failed to create exercise: "},
		{[]string{"stats", "summary"}, "failed to fetch workouts: "},
		{[]string{"stats", "records"}, "failed to fetch workouts: "},
		{[]string{"stats", "progress", "Squat"}, "failed to fetch workouts: "},
	}

	refused := newFakeAPI(t, respond(http.StatusOK, `{}`))
	refused.Close()
	undecodable := newFakeAPI(t, respond(http.StatusOK, `[]`))
	failures := []struct {
		name, url, code, reason string
	}{
		{"connection refused", refused.URL, "NETWORK_ERROR", ""},
		{"undecodable reply", undecodable.URL, "DECODE_ERROR", "decoding response: "},
	}
	for _, command := range commands {
		for _, failure := range failures {
			t.Run(strings.Join(command.args[:2], " ")+"/"+failure.name, func(t *testing.T) {
				c := newCLI(t, failure.url)

				res := c.run(append(command.args, "-o", "json")...)
				var body output.ErrorResponse
				require.NoError(t, json.Unmarshal([]byte(res.stderr), &body), "stderr: %s", res.stderr)
				assert.Equal(t, failure.code, body.Error.Code)
				assertSaidOnce(t, body.Error.Message, command.want+failure.reason)

				res = c.run(append(command.args, "-o", "plain")...)
				assertSaidOnce(t, res.stderr, command.want+failure.code+": "+failure.reason)
			})
		}
	}
}

// assertSaidOnce checks that text holds want and names no other failed action.
func assertSaidOnce(t *testing.T, text, want string) {
	t.Helper()
	assert.Contains(t, text, want)
	assert.Equal(t, 1, strings.Count(text, "failed to "), "says what failed once: %s", text)
}
