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

// prdExample returns the JSON block below heading in PRD.md, as written.
func prdExample(t *testing.T, heading string) string {
	t.Helper()
	return prdBlock(t, heading, "json")
}

// prdBlock returns the first lang block below heading in PRD.md, as written.
func prdBlock(t *testing.T, heading, lang string) string {
	t.Helper()
	_, block, found := strings.Cut(prdSection(t, heading), "\n```"+lang+"\n")
	require.True(t, found, "%q has no %s block", heading, lang)
	block, _, found = strings.Cut(block, "\n```")
	require.True(t, found, "the %s block of %q is not closed", lang, heading)
	return block
}

// prdSection returns the text between heading and the next one in PRD.md.
func prdSection(t *testing.T, heading string) string {
	t.Helper()
	raw, err := os.ReadFile("../PRD.md")
	require.NoError(t, err)
	doc := strings.ReplaceAll(string(raw), "\r\n", "\n")

	_, section, found := strings.Cut(doc, "\n"+heading+"\n")
	require.True(t, found, "PRD.md has no heading %q", heading)
	section, _, _ = strings.Cut(section, "\n### ")
	return section
}

// HEV-153: the API returns the workouts of the PRD example, and workout list
// must print that example exactly. A field that is invented, misnamed or
// missing in the example makes the two differ.
func TestPRDWorkoutListExampleMatchesTheOutput(t *testing.T) {
	example := prdExample(t, "### 7.2 JSON Format (Machine Readable)")
	var list struct {
		Workouts json.RawMessage `json:"workouts"`
	}
	require.NoError(t, json.Unmarshal([]byte(example), &list))
	require.NotEmpty(t, list.Workouts)
	server := newFakeAPI(t, respond(http.StatusOK,
		`{"page":1,"page_count":127,"workouts":`+string(list.Workouts)+`}`))

	res := newCLI(t, server.URL).run("workout", "list", "--limit", "1", "--output", "json")

	require.Zero(t, res.exitCode, res.stderr)
	assert.Equal(t, example, strings.TrimSpace(res.stdout))
}

// prdWorkouts are the three workouts of the PRD table and plain examples.
const prdWorkouts = `{"page":1,"page_count":43,"workouts":[
	{"id":"a1b2c3d4-e5f6-7890-abcd-ef1234567890","title":"Push Day",
	 "start_time":"2024-12-17T10:00:00Z","end_time":"2024-12-17T11:15:00Z",
	 "exercises":[{},{},{},{},{}]},
	{"id":"b2c3d4e5-f6a7-8901-bcde-f12345678901","title":"Pull Day",
	 "start_time":"2024-12-15T10:00:00Z","end_time":"2024-12-15T11:05:00Z",
	 "exercises":[{},{},{},{},{},{}]},
	{"id":"c3d4e5f6-a7b8-9012-cdef-123456789012","title":"Leg Day",
	 "start_time":"2024-12-13T10:00:00Z","end_time":"2024-12-13T11:30:00Z",
	 "exercises":[{},{},{},{},{},{},{}]}]}`

// HEV-183: the table and plain examples of the PRD show the command and then
// exactly what it prints.
func TestPRDWorkoutListTextExamplesMatchTheOutput(t *testing.T) {
	for _, tt := range []struct{ heading, lang string }{
		{"### 7.1 Table Format (Default - Human Readable)", "text"},
		{"### 7.3 Plain Text Format (Minimal, Scriptable)", "bash"},
	} {
		t.Run(tt.heading, func(t *testing.T) {
			command, example, found := strings.Cut(prdBlock(t, tt.heading, tt.lang), "\n\n")
			require.True(t, found, "no blank line between the command and its output")
			args, found := strings.CutPrefix(command, "$ hevycli ")
			require.True(t, found, "the example does not start with a hevycli command")
			c := newCLI(t, newFakeAPI(t, respond(http.StatusOK, prdWorkouts)).URL)
			c.env = []string{"TZ=UTC"} // text output shows local dates

			res := c.run(strings.Fields(args)...)

			require.Zero(t, res.exitCode, res.stderr)
			assert.Equal(t, example, strings.TrimSpace(res.stdout))
		})
	}
}

// HEV-183: workout list prints only what the API returns, so the PRD must not
// promise computed fields in all JSON output.
func TestPRDDoesNotPromiseComputedFieldsEverywhere(t *testing.T) {
	section := prdSection(t, "### 10.1 Design Principles for AI Consumption")
	assert.NotContains(t, section, "Always include IDs, timestamps, and computed fields")
}

// HEV-183: the error example is what a rejected API key prints. Only the
// timestamp differs from run to run.
func TestPRDErrorExampleMatchesTheOutput(t *testing.T) {
	type response struct {
		Error map[string]any `json:"error"`
	}
	var want, got response
	require.NoError(t, json.Unmarshal([]byte(prdExample(t, "### 10.3 Error Response Format (JSON)")), &want))
	server := newFakeAPI(t, respond(http.StatusUnauthorized, `{"error":"unauthorized"}`))

	res := newCLI(t, server.URL).run("workout", "list", "--output", "json")

	require.NoError(t, json.Unmarshal([]byte(res.stderr), &got), res.stderr)
	require.NotEmpty(t, want.Error["timestamp"])
	require.NotEmpty(t, got.Error["timestamp"])
	delete(want.Error, "timestamp")
	delete(got.Error, "timestamp")
	assert.Equal(t, want, got)
}

// HEV-183: the API returns one single-rep set for each data point of the PRD
// example, whose estimated 1RM is its own weight. The layout may differ: the
// example keeps a data point on one line.
func TestPRDStatsProgressExampleMatchesTheOutput(t *testing.T) {
	const heading = "### 11.2 Exercise Progress"
	require.Equal(t, `hevycli stats progress "Bench Press" --metric 1rm --output json`,
		prdBlock(t, heading, "bash"))
	example := prdExample(t, heading)
	var progress struct {
		Exercise   string `json:"exercise"`
		DataPoints []struct {
			Date  string  `json:"date"`
			Value float64 `json:"value"`
		} `json:"data_points"`
	}
	require.NoError(t, json.Unmarshal([]byte(example), &progress))
	require.NotEmpty(t, progress.DataPoints)
	var workouts []map[string]any
	for _, p := range progress.DataPoints {
		workouts = append(workouts, map[string]any{
			"id": p.Date, "start_time": p.Date + "T10:00:00Z", "end_time": p.Date + "T11:00:00Z",
			"exercises": []any{map[string]any{
				"title": progress.Exercise,
				"sets":  []any{map[string]any{"type": "normal", "weight_kg": p.Value, "reps": 1}},
			}},
		})
	}
	body, err := json.Marshal(map[string]any{"page": 1, "page_count": 1, "workouts": workouts})
	require.NoError(t, err)
	c := newCLI(t, newFakeAPI(t, respond(http.StatusOK, string(body))).URL)
	c.env = []string{"TZ=UTC"} // data points are local dates

	res := c.run("stats", "progress", "Bench Press", "--metric", "1rm", "--output", "json")

	require.Zero(t, res.exitCode, res.stderr)
	assert.JSONEq(t, example, res.stdout)
}
