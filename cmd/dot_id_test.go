package cmd

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/obay/hevycli/internal/api"
)

// HEV-324: "." and ".." are path segments of their own, which URL escaping
// leaves as they are. A server or proxy that normalises paths would read
// /workouts/.. as the parent path, so no request may be sent for them.
func TestCommandsRefuseDotID(t *testing.T) {
	workoutFile := inputFile(t, `{"workout":{"title":"Leg Day","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","is_private":true,"exercises":[]}}`)
	routineFile := inputFile(t, `{"routine":{"title":"Push Day","exercises":[]}}`)
	commands := []struct {
		name, kind string
		args       func(id string) []string
	}{
		{"workout get", "workout", func(id string) []string { return []string{"workout", "get", id} }},
		{"workout update", "workout", func(id string) []string { return []string{"workout", "update", id, "--file", workoutFile} }},
		{"workout start", "routine", func(id string) []string { return []string{"workout", "start", "--routine", id} }},
		{"routine get", "routine", func(id string) []string { return []string{"routine", "get", id} }},
		{"routine update", "routine", func(id string) []string { return []string{"routine", "update", id, "--file", routineFile} }},
		{"exercise get", "exercise", func(id string) []string { return []string{"exercise", "get", id} }},
	}
	for _, command := range commands {
		for name, id := range map[string]string{"dot": ".", "dot dot": "..", "dot dot and newline": "..\n"} {
			t.Run(command.name+"/"+name, func(t *testing.T) {
				server := newFakeAPI(t, respond(http.StatusOK, `{}`))

				res := newCLI(t, server.URL).run(append(command.args(id), "-o", "json")...)

				assert.Equal(t, api.ExitGeneralError, res.exitCode, "stdout: %s", res.stdout)
				assert.Contains(t, res.stderr, `"INVALID_INPUT"`)
				assert.Contains(t, res.stderr, command.kind+" ID cannot be . or ..")
				assert.Empty(t, res.stdout)
				assert.Empty(t, server.requestKeys(), "a request was sent")
			})
		}
	}
}

// Only the two whole names are special: an ID that contains dots is sent.
func TestGetSendsIDThatContainsDots(t *testing.T) {
	for _, id := range []string{"...", "a..b", ".a"} {
		t.Run(id, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, `{"id":"w1","title":"Leg Day"}`))

			res := newCLI(t, server.URL).run("workout", "get", id, "-o", "json")

			assert.Equal(t, api.ExitSuccess, res.exitCode, "stderr: %s", res.stderr)
			assert.Len(t, server.requestKeys(), 1)
		})
	}
}
