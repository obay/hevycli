package cmd

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// HEV-164: workout count printed 0 and exited with 0 when the reply had no count.
func TestWorkoutCountWithoutACountIsAnError(t *testing.T) {
	for _, format := range []string{"json", "table", "plain"} {
		t.Run(format, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, `{}`))

			res := newCLI(t, server.URL).run("workout", "count", "-o", format)

			assert.Equal(t, 1, res.exitCode)
			assert.NotContains(t, res.stdout, "0")
			assert.Contains(t, res.stdout+res.stderr, "failed to fetch workout count")
		})
	}
}

func TestWorkoutCountOfZero(t *testing.T) {
	server := newFakeAPI(t, respond(http.StatusOK, `{"workout_count":0}`))

	res := newCLI(t, server.URL).run("workout", "count", "-o", "plain")

	assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	assert.Equal(t, "0\n", res.stdout)
}
