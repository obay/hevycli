package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-220: the API returns one set for each record of the PRD example, and
// stats records must print those records in the order the example shows. The
// estimated 1RM records of the same sets are left out of the comparison: the
// example does not show them (HEV-226).
func TestPRDStatsRecordsExampleIsInTheOrderOfTheOutput(t *testing.T) {
	type record struct {
		Exercise   string  `json:"exercise"`
		RecordType string  `json:"record_type"`
		Value      float64 `json:"value"`
		Unit       string  `json:"unit"`
		Reps       int     `json:"reps"`
		Date       string  `json:"date"`
		WorkoutID  string  `json:"workout_id"`
	}
	type response struct {
		Records []record `json:"personal_records"`
	}
	var example, got response
	require.NoError(t, json.Unmarshal([]byte(prdExample(t, "### 11.3 Personal Records")), &example))
	require.Greater(t, len(example.Records), 1, "one record has no order")
	var workouts []map[string]any
	for _, r := range example.Records {
		require.Equal(t, "weight", r.RecordType)
		workouts = append(workouts, map[string]any{
			"id": r.WorkoutID, "start_time": r.Date + "T10:00:00Z", "end_time": r.Date + "T11:00:00Z",
			"exercises": []any{map[string]any{
				"title": r.Exercise,
				"sets":  []any{map[string]any{"type": "normal", "weight_kg": r.Value, "reps": r.Reps}},
			}},
		})
	}
	body, err := json.Marshal(map[string]any{"page": 1, "page_count": 1, "workouts": workouts})
	require.NoError(t, err)
	c := newCLI(t, newFakeAPI(t, respond(http.StatusOK, string(body))).URL)
	c.env = []string{"TZ=UTC"} // records show local dates

	res := c.run("stats", "records", "--limit", "5", "--output", "json")

	require.Zero(t, res.exitCode, res.stderr)
	require.NoError(t, json.Unmarshal([]byte(res.stdout), &got), res.stdout)
	var weights []record
	for _, r := range got.Records {
		if r.RecordType == "weight" {
			weights = append(weights, r)
		}
	}
	assert.Equal(t, example.Records, weights)
}
