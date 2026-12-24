package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-220, HEV-226: the API returns one set for each weight record of the PRD
// example, and stats records must print exactly that example: the weight and the
// estimated 1RM of each set, highest value first.
func TestPRDStatsRecordsExampleMatchesTheOutput(t *testing.T) {
	const heading = "### 11.3 Personal Records"
	require.Equal(t, "hevycli stats records --limit 5 --output json", prdBlock(t, heading, "bash"))
	example := prdExample(t, heading)
	var records struct {
		PersonalRecords []struct {
			Exercise   string  `json:"exercise"`
			RecordType string  `json:"record_type"`
			Value      float64 `json:"value"`
			Reps       int     `json:"reps"`
			Date       string  `json:"date"`
			WorkoutID  string  `json:"workout_id"`
		} `json:"personal_records"`
	}
	require.NoError(t, json.Unmarshal([]byte(example), &records))
	var workouts []map[string]any
	for _, r := range records.PersonalRecords {
		if r.RecordType != "weight" {
			continue
		}
		workouts = append(workouts, map[string]any{
			"id": r.WorkoutID, "start_time": r.Date + "T10:00:00Z", "end_time": r.Date + "T11:00:00Z",
			"exercises": []any{map[string]any{
				"title": r.Exercise,
				"sets":  []any{map[string]any{"type": "normal", "weight_kg": r.Value, "reps": r.Reps}},
			}},
		})
	}
	require.Greater(t, len(workouts), 1, "one exercise shows no order")
	body, err := json.Marshal(map[string]any{"page": 1, "page_count": 1, "workouts": workouts})
	require.NoError(t, err)
	c := newCLI(t, newFakeAPI(t, respond(http.StatusOK, string(body))).URL)
	c.env = []string{"TZ=UTC"} // records show local dates

	res := c.run("stats", "records", "--limit", "5", "--output", "json")

	require.Zero(t, res.exitCode, res.stderr)
	assert.JSONEq(t, example, res.stdout)
}
