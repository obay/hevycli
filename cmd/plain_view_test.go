package cmd

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Scripts read -o plain because its lines do not move. testdata/plain.txt was recorded
// with hevycli before the view for people got every field, which the same code prints.
func TestPlainStaysAsRecorded(t *testing.T) {
	recorded, err := os.ReadFile("testdata/plain.txt")
	require.NoError(t, err)
	want := map[string]string{}
	for _, part := range strings.Split(string(recorded), "=== ")[1:] {
		command, text, _ := strings.Cut(part, "\n")
		want[command] = text
	}
	got := map[string]string{}
	run := func(command, reply string, args ...string) {
		for _, verbose := range []string{"--verbose=false", "--verbose"} {
			c := newCLI(t, newFakeAPI(t, respond(200, reply)).URL)
			c.env = []string{"TZ=" + humanZone}

			res := c.start(append(args, "-o", "plain", "--quiet", verbose)...)

			require.Zero(t, res.exitCode, res.stderr)
			got[command] = res.stdout
			assert.Equal(t, want[command], res.stdout, "%s %s", command, verbose)
		}
	}
	for command, runs := range humanRecords {
		run(command, runs[0].reply, runs[0].arguments(t, command)...)
	}
	// stats summary depends on the day it runs.
	for _, command := range []string{"stats progress bench", "stats records"} {
		run(command, axiPage("workouts", humanWorkout), strings.Fields(command)...)
	}
	assert.Len(t, want, len(got))
}
