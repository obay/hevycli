package cmd

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-22: when Hevy accepts a create or update but its reply cannot be read, the
// change is probably saved. An error that only says "failed to create" invites a
// second try, which creates a duplicate. It has to say so and name the command
// that shows whether the change is there.
func TestWriteWithAnUnreadableReplySaysItWasProbablySaved(t *testing.T) {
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
		name   string
		status int
		body   string
	}{
		{"wrong JSON type", http.StatusOK, `[]`},
		{"cut off", http.StatusCreated, `{"id":`},
		{"no record", http.StatusOK, `{}`},
	}
	for _, command := range commands {
		for _, reply := range replies {
			t.Run(command.name+"/"+reply.name, func(t *testing.T) {
				c := newCLI(t, newFakeAPI(t, respond(reply.status, reply.body)).URL)
				want := "Hevy accepted the request, so the change was probably saved. Check with '" + command.check + "' before you try again"

				res := c.run(append(command.args, "-o", "json")...)
				assert.Equal(t, api.ExitGeneralError, res.exitCode)
				assert.Empty(t, res.stdout)
				var got struct {
					Error struct{ Code, Details string }
				}
				require.NoError(t, json.Unmarshal([]byte(res.stderr), &got), res.stderr)
				assert.Equal(t, "DECODE_ERROR", got.Error.Code)
				assert.Equal(t, want, got.Error.Details)

				assert.Contains(t, c.run(append(command.args, "-o", "plain")...).stderr, want)
				assertNextStep(t, c, command.args, strings.Fields(command.check))
			})
		}
	}
}

// A read changes nothing, and a write that Hevy refused was not saved.
func TestOtherFailuresDoNotSayTheChangeWasSaved(t *testing.T) {
	routine := inputFile(t, `{"routine":{"title":"Push Day","exercises":[]}}`)
	tests := []struct {
		name   string
		args   []string
		status int
		body   string
	}{
		{"unreadable read", []string{"routine", "get", "r1"}, http.StatusOK, `[]`},
		{"refused write", []string{"routine", "create", "--file", routine}, http.StatusBadRequest, `{"error":"bad"}`},
		{"refused write, unreadable reply", []string{"routine", "create", "--file", routine}, http.StatusBadRequest, `{"error":`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := newCLI(t, newFakeAPI(t, respond(tt.status, tt.body)).URL).run(tt.args...)

			assert.Equal(t, api.ExitGeneralError, res.exitCode)
			assert.NotContains(t, res.stderr, "probably saved")
		})
	}
}
