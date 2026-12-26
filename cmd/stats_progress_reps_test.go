package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-320: --metric reps is the most reps at the heaviest weight of the day, as
// its help says. It used to be the most reps of any set, so a light warmup beat
// the top set.
func TestStatsProgressRepsAreAtTheHeaviestWeight(t *testing.T) {
	const (
		warmup = `{"type":"warmup","weight_kg":60,"reps":15}`
		topSet = `{"type":"normal","weight_kg":100,"reps":5}`
	)
	exercise := func(sets string) string { return `{"title":"Squat","sets":[` + sets + `]}` }
	workout := func(id, hour, exercises string) string {
		return `{"id":"` + id + `","title":"Legs","start_time":"2026-01-02T` + hour + `:00:00Z","exercises":[` + exercises + `]}`
	}
	oneExercise := func(sets string) string { return workout("w1", "10", exercise(sets)) }

	tests := []struct {
		name     string
		workouts string
		want     float64
	}{
		{"light warmup before the top set", oneExercise(warmup + "," + topSet), 5},
		{"light set after the top set", oneExercise(topSet + "," + warmup), 5},
		{"best of several sets at the heaviest weight",
			oneExercise(topSet + `,{"type":"normal","weight_kg":100,"reps":8},{"type":"normal","weight_kg":100,"reps":6}`), 8},
		{"exercise twice in one workout", workout("w1", "10", exercise(topSet)+","+exercise(warmup)), 5},
		{"two workouts on one day", workout("w2", "11", exercise(warmup)) + "," + workout("w1", "10", exercise(topSet)), 5},
		{"heaviest set without reps", oneExercise(topSet + `,{"type":"normal","weight_kg":120,"reps":null}`), 5},
		{"heaviest set with 0 reps", oneExercise(topSet + `,{"type":"failure","weight_kg":120,"reps":0}`), 5},
		{"no weight, as in a bodyweight exercise",
			oneExercise(`{"type":"normal","weight_kg":null,"reps":10},{"type":"normal","weight_kg":null,"reps":12}`), 12},
		{"added weight beats bodyweight",
			oneExercise(`{"type":"normal","weight_kg":null,"reps":12},{"type":"normal","weight_kg":10,"reps":6}`), 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server := newFakeAPI(t, respond(http.StatusOK, `{"page":1,"page_count":1,"workouts":[`+tt.workouts+`]}`))

			res := newCLI(t, server.URL).run("stats", "progress", "Squat", "--metric", "reps", "-o", "json")

			require.Zero(t, res.exitCode, res.stderr)
			var got struct {
				DataPoints []struct {
					Value float64 `json:"value"`
				} `json:"data_points"`
			}
			require.NoError(t, json.Unmarshal([]byte(res.stdout), &got), res.stdout)
			require.Len(t, got.DataPoints, 1)
			assert.Equal(t, tt.want, got.DataPoints[0].Value)
		})
	}
}
