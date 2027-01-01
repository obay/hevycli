package cmd

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/obay/hevycli/internal/api"
)

// HEV-61: a --limit below 1 is an error that names the flag, found before any
// request. Without the check the search reports that no exercise matches.
func TestExerciseSearchRejectsALimitBelowOne(t *testing.T) {
	for _, limit := range []string{"-1", "0"} {
		t.Run(limit, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK,
				`{"page":1,"page_count":1,"exercise_templates":[{"id":"T1","title":"Squat"}]}`))

			res := newCLI(t, server.URL).run("exercise", "search", "squat", "--limit", limit)

			assert.Equal(t, api.ExitGeneralError, res.exitCode)
			assert.Empty(t, res.stdout)
			assert.Equal(t, "Error: invalid --limit "+limit+": must be a positive integer\n", res.errorText())
			assert.Empty(t, server.requestKeys(), "requests sent")
		})
	}
}
