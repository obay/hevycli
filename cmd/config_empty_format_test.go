package cmd

import (
	"net/http"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-431: config set date-format "" and time-format "" saved an empty format,
// and commands then printed no date or time. Like an empty base-url, an empty
// format means the default.
func TestConfigSetEmptyFormatMeansDefault(t *testing.T) {
	const workout = `{"id":"w1","title":"Legs","start_time":"2026-12-01T12:00:00Z","end_time":"2026-12-01T12:30:00Z"}`

	for _, tt := range []struct{ key, custom, value, before, after string }{
		{"date-format", "02/01/2006", "", "Date: 01/12/2026 12:00\n", "Date: 2026-12-01 12:00\n"},
		{"date-format", "02/01/2006", "  ", "Date: 01/12/2026 12:00\n", "Date: 2026-12-01 12:00\n"},
		{"time-format", "3PM", "", "Date: 2026-12-01 12PM\n", "Date: 2026-12-01 12:00\n"},
		{"time-format", "3PM", "  ", "Date: 2026-12-01 12PM\n", "Date: 2026-12-01 12:00\n"},
	} {
		t.Run(tt.key+" "+`"`+tt.value+`"`, func(t *testing.T) {
			t.Parallel()
			server := newFakeAPI(t, respond(http.StatusOK, workout))
			c := newCLI(t, server.URL)
			c.env = []string{"TZ=UTC"}

			res := c.run("config", "set", tt.key, tt.custom)
			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			res = c.run("workout", "get", "w1")
			require.Contains(t, res.stdout, tt.before)

			res = c.run("config", "set", tt.key, tt.value)
			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			res = c.run("workout", "get", "w1")
			assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			assert.Contains(t, res.stdout, tt.after)
		})
	}
}

// A file that an earlier version saved with empty formats shows dates again.
func TestEmptyFormatsInTheConfigFileMeanTheDefaults(t *testing.T) {
	const routine = `{"routine":{"id":"r1","title":"Push","created_at":"2026-11-30T12:00:00Z","updated_at":"2026-12-01T12:00:00Z"}}`
	server := newFakeAPI(t, respond(http.StatusOK, routine))
	c := newCLI(t, server.URL)
	c.env = []string{"TZ=UTC"}
	content := readFile(t, c.defaultConfig()) + "display:\n  date_format: \"\"\n  time_format: \"\"\n"
	require.NoError(t, os.WriteFile(c.defaultConfig(), []byte(content), 0o600))

	res := c.run("routine", "get", "r1")
	assert.Contains(t, res.stdout, "Created: 2026-11-30\nUpdated: 2026-12-01\n")

	res = c.run("config", "show", "--output", "json")
	assert.Contains(t, res.stdout, `"date_format": "2006-01-02"`)
	assert.Contains(t, res.stdout, `"time_format": "15:04"`)
}
