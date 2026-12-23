package cmd

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// HEV-29: a failing command prints its error and nothing else. The help text
// would bury the message, and on stdout it would break a script's parsing.
func TestErrorsPrintNoUsage(t *testing.T) {
	tests := []struct {
		args    string
		wantErr string
	}{
		{"workout get", "missing required argument: <workout-id>"},
		{"workout get -o json", "missing required argument: <workout-id>"},
		{"workout update --file w.json", "missing required argument: <workout-id>"},
		{"routine get", "missing required argument: <routine-id>"},
		{"routine update --file r.json", "missing required argument: <routine-id>"},
		{"folder get", "missing required argument: <folder-id>"},
		{"folder create", "missing required argument: <title>"},
		{"exercise get", "missing required argument: <exercise-id>"},
		{"exercise search", "missing required argument: <query>"},
		{"stats progress", "missing required argument: <exercise-name>"},
		{"config set units", "missing required arguments: <key> <value>"},
		{"workout get w1 w2", "too many arguments provided"},
		{"workout list --bogus", "unknown flag: --bogus"},
		{"workout list --since 2026-13-01", `invalid --since "2026-13-01"`},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			res := newCLI(t, defaultURL).run(strings.Fields(tt.args)...)

			assert.Equal(t, 1, res.exitCode)
			assert.Empty(t, res.stdout)
			assert.True(t, strings.HasPrefix(res.stderr, "Error: "+tt.wantErr), "stderr: %s", res.stderr)
			assert.NotContains(t, res.stderr, "Usage:")
		})
	}
}
