package cmd

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/obay/hevycli/internal/api"
)

// assertBlankIDRefused runs the command that args returns for an empty and a blank
// ID of a kind of record, and checks that it names the missing ID and sends nothing.
// Without an ID the request path is the list's, so the API can answer 200.
func assertBlankIDRefused(t *testing.T, kind string, args func(id string) []string) {
	t.Helper()
	for name, id := range map[string]string{"empty": "", "spaces": "  ", "newline": "\n"} {
		t.Run(name, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, `{"page":1,"page_count":1}`))

			res := newCLI(t, server.URL).run(append(args(id), "-o", "json")...)

			assert.Equal(t, api.ExitGeneralError, res.exitCode, "stdout: %s", res.stdout)
			assert.Contains(t, res.stderr, `"INVALID_INPUT"`)
			assert.Contains(t, res.stderr, kind+" ID cannot be empty")
			assert.Empty(t, res.stdout)
			assert.Empty(t, server.requestKeys(), "a request was sent")
		})
	}
}

func TestGetCommandsRefuseBlankID(t *testing.T) {
	for _, kind := range []string{"workout", "routine", "exercise"} {
		t.Run(kind, func(t *testing.T) {
			assertBlankIDRefused(t, kind, func(id string) []string { return []string{kind, "get", id} })
		})
	}
}

func TestUpdateCommandsRefuseBlankID(t *testing.T) {
	files := map[string]string{
		"workout": `{"workout":{"title":"Leg Day","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","is_private":true,"exercises":[]}}`,
		"routine": `{"routine":{"title":"Push Day","exercises":[]}}`,
	}
	for kind, content := range files {
		t.Run(kind, func(t *testing.T) {
			file := inputFile(t, content)
			assertBlankIDRefused(t, kind, func(id string) []string { return []string{kind, "update", id, "--file", file} })
		})
	}
}

// HEV-361: an empty --routine, such as from an unset variable in a script, must not
// start a blank workout as if the flag was not given.
func TestWorkoutStartRefusesBlankRoutineID(t *testing.T) {
	assertBlankIDRefused(t, "routine", func(id string) []string { return []string{"workout", "start", "--routine", id} })
}
