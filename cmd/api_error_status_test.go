package cmd

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// E9 and the field status: what an agent needs to decide how long to wait.
func TestErrorOfTheAPIHasItsStatus(t *testing.T) {
	commands := [][]string{{"workout", "list"}, {"routine", "update", "x1", "--file", "-"}, {"folder", "create", "New"}}
	for _, status := range []int{400, 401, 403, 404, 409, 429, 500, 503, 307} {
		for _, command := range commands {
			for _, body := range []string{`{"message":"No."}`, ``} {
				res := runAgainstStatus(t, status, body, command...)

				got := errorFields(t, res.stderr)
				assert.EqualValues(t, status, got["status"], "%v %q: %s", command, body, res.stderr)
			}
		}
	}
	res := runAgainstStatus(t, 200, `{}`, "routine", "update", "x1", "--file", "missing.json")
	assert.NotContains(t, errorFields(t, res.stderr), "status", "nothing was asked")
}

func TestRateLimitErrorSaysHowLongToWait(t *testing.T) {
	for _, command := range [][]string{{"workout", "list"}, {"folder", "create", "New"}} {
		res := runAgainstStatus(t, 429, "", command...)

		require.Equal(t, 4, res.exitCode)
		got := errorFields(t, res.stderr)
		assert.Contains(t, got["message"], "Rate limit exceeded")
		for _, want := range []string{"5 minutes", "24 hours", "new workouts and images", "Hevy does not say"} {
			assert.Contains(t, got["details"], want)
		}
	}
}

// runAgainstStatus runs a command against an API that answers every request like this.
func runAgainstStatus(t *testing.T, status int, body string, args ...string) cliResult {
	t.Helper()
	c := newCLI(t, newFakeAPI(t, respond(status, body)).URL)
	c.stdin = fileWrites[1].content
	res := c.run(append(append([]string{}, args...), "-o", "json")...)
	require.NotZero(t, res.exitCode)
	return res
}

// errorFields returns the fields of an error in JSON.
func errorFields(t *testing.T, stderr string) map[string]any {
	t.Helper()
	var body struct{ Error map[string]any }
	require.NoError(t, json.Unmarshal([]byte(stderr), &body), stderr)
	return body.Error
}
