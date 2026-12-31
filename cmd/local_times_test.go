package cmd

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The API sends times in UTC. HEV-11: text output shows the same instants in
// the user's time zone, with the offset, and JSON output keeps UTC.

func TestWorkoutWritesPrintLocalTimes(t *testing.T) {
	file := filepath.Join(t.TempDir(), "workout.json")
	require.NoError(t, os.WriteFile(file, []byte(`{"workout":{"title":"Legs","is_private":true,"exercises":[]}}`), 0o600))
	const reply = `{"workout":[{"id":"w1","title":"Legs","start_time":"2026-12-25T02:00:00Z","end_time":"2026-12-25T03:30:00Z"}]}`

	commands := map[string][]string{
		"create": {"workout", "create", "--file", file},
		"update": {"workout", "update", "w1", "--file", file},
	}
	zones := map[string][]string{
		"Asia/Tokyo":          {"Start: 2026-12-25T11:00:00+09:00", "End: 2026-12-25T12:30:00+09:00"},
		"America/Los_Angeles": {"Start: 2026-12-24T18:00:00-08:00", "End: 2026-12-24T19:30:00-08:00"},
		"UTC":                 {"Start: 2026-12-25T02:00:00Z", "End: 2026-12-25T03:30:00Z"},
	}
	for name, args := range commands {
		for zone, want := range zones {
			t.Run(name+"/"+zone, func(t *testing.T) {
				t.Parallel()
				c := newCLI(t, newFakeAPI(t, respond(http.StatusOK, reply)).URL)
				c.env = []string{"TZ=" + zone}

				for _, format := range []string{"table", "plain"} {
					res := c.run(append(args, "-o", format)...)
					require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
					assert.Subset(t, strings.Split(res.stdout, "\n"), want, "-o %s", format)
				}

				res := c.run(append(args, "-o", "json")...)
				require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
				assert.Contains(t, res.stdout, `"start_time": "2026-12-25T02:00:00Z"`)
				assert.Contains(t, res.stdout, `"end_time": "2026-12-25T03:30:00Z"`)
			})
		}
	}
}

// localTimesEvents has an update in winter, a deletion in summer, when Los
// Angeles has another offset, and a deletion without a time.
const localTimesEvents = `{"page":1,"page_count":1,"events":[
	{"type":"updated","workout":{"id":"w1","title":"Legs","updated_at":"2026-12-25T02:00:00Z"}},
	{"type":"deleted","id":"w2","deleted_at":"2026-07-01T16:30:00Z"},
	{"type":"deleted","id":"w3"}]}`

func TestWorkoutEventsPlainPrintsLocalTimes(t *testing.T) {
	for zone, want := range map[string]string{
		"Asia/Tokyo":          "updated|w1|2026-12-25T11:00:00+09:00\ndeleted|w2|2026-07-02T01:30:00+09:00\ndeleted|w3|\n",
		"America/Los_Angeles": "updated|w1|2026-12-24T18:00:00-08:00\ndeleted|w2|2026-07-01T09:30:00-07:00\ndeleted|w3|\n",
		"UTC":                 "updated|w1|2026-12-25T02:00:00Z\ndeleted|w2|2026-07-01T16:30:00Z\ndeleted|w3|\n",
	} {
		t.Run(zone, func(t *testing.T) {
			t.Parallel()
			c := newCLI(t, newFakeAPI(t, respond(http.StatusOK, localTimesEvents)).URL)
			c.env = []string{"TZ=" + zone}

			res := c.run("workout", "events", "--all", "-o", "plain")
			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			assert.Equal(t, want, res.stdout)

			res = c.run("workout", "events", "--all", "-o", "json")
			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			assert.Contains(t, res.stdout, `"updated_at": "2026-12-25T02:00:00Z"`)
			assert.Contains(t, res.stdout, `"deleted_at": "2026-07-01T16:30:00Z"`)
		})
	}
}

// HEV-23: the Date column of the workout list is the local day.
func TestWorkoutListShowsLocalDates(t *testing.T) {
	const reply = `{"page":1,"page_count":1,"workouts":[
		{"id":"evening","title":"Legs","start_time":"2026-12-25T02:00:00Z","end_time":"2026-12-25T03:00:00Z"},
		{"id":"morning","title":"Push","start_time":"2026-12-23T23:30:00Z","end_time":"2026-12-24T00:30:00Z"}]}`

	for zone, want := range map[string][]string{
		"Asia/Tokyo":          {"evening|Legs|2026-12-25|1h 0m|0", "morning|Push|2026-12-24|1h 0m|0"},
		"America/Los_Angeles": {"evening|Legs|2026-12-24|1h 0m|0", "morning|Push|2026-12-23|1h 0m|0"},
		"UTC":                 {"evening|Legs|2026-12-25|1h 0m|0", "morning|Push|2026-12-23|1h 0m|0"},
	} {
		t.Run(zone, func(t *testing.T) {
			t.Parallel()
			c := newCLI(t, newFakeAPI(t, respond(http.StatusOK, reply)).URL)
			c.env = []string{"TZ=" + zone}

			res := c.run("workout", "list", "-o", "plain")
			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			assert.Subset(t, strings.Split(res.stdout, "\n"), want)

			res = c.run("workout", "list", "-o", "table")
			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			for _, row := range want {
				cells := strings.Split(row, "|")
				assert.Regexp(t, cells[0]+` .*\b`+cells[2]+`\b`, res.stdout)
			}
		})
	}
}

// HEV-23: the Time column of the events table is local.
func TestWorkoutEventsTableShowsLocalTimes(t *testing.T) {
	for zone, want := range map[string][2]string{
		"Asia/Tokyo":          {"2026-12-25 11:00:00", "2026-07-02 01:30:00"},
		"America/Los_Angeles": {"2026-12-24 18:00:00", "2026-07-01 09:30:00"},
		"UTC":                 {"2026-12-25 02:00:00", "2026-07-01 16:30:00"},
	} {
		t.Run(zone, func(t *testing.T) {
			t.Parallel()
			c := newCLI(t, newFakeAPI(t, respond(http.StatusOK, localTimesEvents)).URL)
			c.env = []string{"TZ=" + zone}

			res := c.run("workout", "events", "--all", "-o", "table")

			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			assert.Regexp(t, `w1\b.*`+want[0], res.stdout)
			assert.Regexp(t, `w2\b.*`+want[1], res.stdout)
		})
	}
}
