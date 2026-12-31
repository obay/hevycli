package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// prdExample returns the JSON block below heading in the PRD, as written.
func prdExample(t *testing.T, heading string) string {
	t.Helper()
	return prdBlock(t, heading, "json")
}

// prdBlock returns the first lang block below heading in the PRD, as written.
func prdBlock(t *testing.T, heading, lang string) string {
	t.Helper()
	_, block, found := strings.Cut(prdSection(t, heading), "\n```"+lang+"\n")
	require.True(t, found, "%q has no %s block", heading, lang)
	block, _, found = strings.Cut(block, "\n```")
	require.True(t, found, "the %s block of %q is not closed", lang, heading)
	return block
}

// prdSection returns the text between heading and the next one in the PRD.
func prdSection(t *testing.T, heading string) string {
	t.Helper()
	raw, err := os.ReadFile("../docs/prd/PRD-0001-hevycli.md")
	require.NoError(t, err)
	doc := strings.ReplaceAll(string(raw), "\r\n", "\n")

	_, section, found := strings.Cut(doc, "\n"+heading+"\n")
	require.True(t, found, "the PRD has no heading %q", heading)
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

	res := newCLI(t, server.URL).start("workout", "list", "--limit", "1", "--output", "json")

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

// HEV-372: a config file copied from the PRD holds only settings that hevycli
// knows, so config set changes the one it is given and keeps all the others.
func TestPRDConfigExampleSurvivesConfigSet(t *testing.T) {
	example := prdBlock(t, "### 9.2 Config File Structure", "yaml")
	var want, got map[string]map[string]any
	require.NoError(t, yaml.Unmarshal([]byte(example), &want))
	require.Equal(t, "metric", want["display"]["units"])
	want["display"]["units"] = "imperial"
	c := newCLI(t, "")
	require.NoError(t, os.WriteFile(c.defaultConfig(), []byte(example), 0o600))

	res := c.run("config", "set", "units", "imperial")

	require.Zero(t, res.exitCode, res.stderr)
	saved, err := os.ReadFile(c.defaultConfig())
	require.NoError(t, err)
	require.NoError(t, yaml.Unmarshal(saved, &got))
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

// prdSummary is what the tests read from the output of stats summary.
type prdSummary struct {
	Period struct {
		Start string `json:"start"`
		End   string `json:"end"`
	} `json:"period"`
	Workouts struct {
		Total                  int     `json:"total"`
		AverageDurationMinutes float64 `json:"average_duration_minutes"`
	} `json:"workouts"`
	Volume struct {
		TotalKg float64 `json:"total_kg"`
	} `json:"volume"`
	Exercises struct {
		UniqueCount  int `json:"unique_count"`
		TotalSets    int `json:"total_sets"`
		MostFrequent []struct {
			Name  string `json:"name"`
			Count int    `json:"count"`
		} `json:"most_frequent"`
	} `json:"exercises"`
	Consistency struct {
		WorkoutsPerWeek float64 `json:"workouts_per_week"`
	} `json:"consistency"`
}

// workoutsPerWeek is the number of workouts per 7 days of the period, which
// includes its first and its last day.
func (s prdSummary) workoutsPerWeek(t *testing.T) float64 {
	t.Helper()
	start, err := time.Parse(time.DateOnly, s.Period.Start)
	require.NoError(t, err)
	end, err := time.Parse(time.DateOnly, s.Period.End)
	require.NoError(t, err)
	days := end.Sub(start).Hours()/24 + 1
	return float64(s.Workouts.Total) / (days / 7)
}

// HEV-226: the API returns workouts with the totals of the PRD example, and
// stats summary must print that example. The period ends today, so its dates
// and the workouts per week, which depend on the length of the month, are
// checked on their own.
func TestPRDStatsSummaryExampleMatchesTheOutput(t *testing.T) {
	const heading = "### 11.1 Summary Statistics"
	require.Equal(t, "hevycli stats summary --period month --output json", prdBlock(t, heading, "bash"))
	example := prdExample(t, heading)
	var want, got prdSummary
	require.NoError(t, json.Unmarshal([]byte(example), &want))

	// The current streak is 3 days and the longest 4. All days are in the
	// period, however short the month is.
	daysAgo := []int{0, 1, 2, 5, 6, 7, 8, 10, 12, 13, 15, 17, 19, 20, 22, 25}
	require.Len(t, daysAgo, want.Workouts.Total)

	var titles []string
	for _, ex := range want.Exercises.MostFrequent {
		for range ex.Count {
			titles = append(titles, ex.Name)
		}
	}
	for i := len(want.Exercises.MostFrequent); i < want.Exercises.UniqueCount; i++ {
		titles = append(titles, fmt.Sprintf("Other exercise %d", i))
	}
	exercises := make([][]any, len(daysAgo)) // of each workout
	for i, title := range titles {
		sets := make([]any, want.Exercises.TotalSets/len(titles))
		if i < want.Exercises.TotalSets%len(titles) {
			sets = append(sets, nil)
		}
		for j := range sets {
			sets[j] = map[string]any{"type": "normal"}
		}
		if i == 0 { // one set has all the volume
			sets[0] = map[string]any{"type": "normal", "weight_kg": want.Volume.TotalKg, "reps": 1}
		}
		w := i % len(exercises)
		exercises[w] = append(exercises[w], map[string]any{"title": title, "sets": sets})
	}
	// Start of the day, so that today's workout has begun.
	today := time.Now().UTC().Truncate(24 * time.Hour)
	duration := time.Duration(want.Workouts.AverageDurationMinutes * float64(time.Minute))
	var workouts []any
	for i, ago := range daysAgo {
		start := today.AddDate(0, 0, -ago)
		workouts = append(workouts, map[string]any{
			"id": fmt.Sprintf("w%d", ago), "exercises": exercises[i],
			"start_time": start.Format(time.RFC3339), "end_time": start.Add(duration).Format(time.RFC3339),
		})
	}
	body, err := json.Marshal(map[string]any{"page": 1, "page_count": 1, "workouts": workouts})
	require.NoError(t, err)
	c := newCLI(t, newFakeAPI(t, respond(http.StatusOK, string(body))).URL)
	c.env = []string{"TZ=UTC"} // the period is in local days

	res := c.run("stats", "summary", "--period", "month", "--output", "json")

	require.Zero(t, res.exitCode, res.stderr)
	require.NoError(t, json.Unmarshal([]byte(res.stdout), &got), res.stdout)
	assert.JSONEq(t, withoutPeriod(t, example), withoutPeriod(t, res.stdout))

	// The real output shows that workoutsPerWeek counts as hevycli does.
	assert.InDelta(t, got.workoutsPerWeek(t), got.Consistency.WorkoutsPerWeek, 1e-9, "output")
	assert.InDelta(t, want.workoutsPerWeek(t), want.Consistency.WorkoutsPerWeek, 1e-9, "example")
	end, err := time.Parse(time.DateOnly, want.Period.End)
	require.NoError(t, err)
	assert.Equal(t, end.AddDate(0, -1, 0).Format(time.DateOnly), want.Period.Start, "example")
}

// withoutPeriod returns a stats summary without the values that depend on the
// day it ran.
func withoutPeriod(t *testing.T, summary string) string {
	t.Helper()
	var fields map[string]map[string]any
	require.NoError(t, json.Unmarshal([]byte(summary), &fields))
	require.Contains(t, fields, "period")
	require.Contains(t, fields["consistency"], "workouts_per_week")
	delete(fields, "period")
	delete(fields["consistency"], "workouts_per_week")
	out, err := json.Marshal(fields)
	require.NoError(t, err)
	return string(out)
}
