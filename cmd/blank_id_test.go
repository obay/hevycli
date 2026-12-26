package cmd

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/obay/hevycli/internal/api"
)

// assertBlankIDRefused runs a command with an empty and a blank ID in place of
// the record's ID and checks that it names the missing ID and sends nothing.
// Without an ID the request path is the list's, so the API can answer 200.
func assertBlankIDRefused(t *testing.T, kind, action string, flags ...string) {
	t.Helper()
	for name, id := range map[string]string{"empty": "", "spaces": "  ", "newline": "\n"} {
		t.Run(name, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, `{"page":1,"page_count":1}`))
			args := append([]string{kind, action, id, "-o", "json"}, flags...)

			res := newCLI(t, server.URL).run(args...)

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
			assertBlankIDRefused(t, kind, "get")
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
			assertBlankIDRefused(t, kind, "update", "--file", inputFile(t, content))
		})
	}
}
