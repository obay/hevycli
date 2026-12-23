package cmd

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const fetchingLine = "Fetching workout data...\n"

// statsCommands are the commands that fetch every workout before they print.
var statsCommands = []string{"stats summary", "stats records", "stats progress Squat"}

// HEV-141: with JSON output or --quiet, stderr holds the error and nothing
// else, so a script can parse it.
func TestStatsStderrHoldsOnlyTheError(t *testing.T) {
	tests := []struct {
		name       string
		flags      []string
		configJSON bool // display.output_format: json in the config file
		wantJSON   bool
	}{
		{name: "-o json", flags: []string{"-o", "json"}, wantJSON: true},
		{name: "json from the config file", configJSON: true, wantJSON: true},
		{name: "-o json --quiet", flags: []string{"-o", "json", "--quiet"}, wantJSON: true},
		{name: "--quiet", flags: []string{"--quiet"}},
	}
	for _, command := range statsCommands {
		for _, tt := range tests {
			t.Run(command+" "+tt.name, func(t *testing.T) {
				t.Parallel()
				server := newFakeAPI(t, respond(http.StatusUnauthorized, `{"error":"no"}`))
				c := newCLI(t, server.URL)
				if tt.configJSON {
					f, err := os.OpenFile(c.defaultConfig(), os.O_APPEND|os.O_WRONLY, 0)
					require.NoError(t, err)
					_, err = f.WriteString("display:\n  output_format: json\n")
					require.NoError(t, err)
					require.NoError(t, f.Close())
				}

				res := c.run(append(strings.Fields(command), tt.flags...)...)

				assert.NotZero(t, res.exitCode)
				assert.NotContains(t, res.stderr, fetchingLine)
				assert.Contains(t, res.stderr, "failed to fetch workouts")
				if tt.wantJSON {
					var doc map[string]any
					assert.NoError(t, json.Unmarshal([]byte(res.stderr), &doc), "stderr: %s", res.stderr)
				}
			})
		}
	}
}

// Without those options, the line still tells a person why nothing happens yet.
func TestStatsSayTheyAreFetching(t *testing.T) {
	for _, command := range statsCommands {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			server := newFakeAPI(t, respond(http.StatusUnauthorized, `{"error":"no"}`))

			res := newCLI(t, server.URL).run(strings.Fields(command)...)

			assert.True(t, strings.HasPrefix(res.stderr, fetchingLine), "stderr: %s", res.stderr)
		})
	}
}
