package cmd

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Scripts iterate over these lists (jq '.exercise_templates[]'), which fails
// on null, so a list without items is [] in JSON.
func TestEmptyListsAreEmptyArraysInJSON(t *testing.T) {
	const (
		emptyAccount = `{"page":1,"page_count":1,"workouts":[],"routines":[],` +
			`"routine_folders":[],"exercise_templates":[],"events":[]}`
		oneExercise = `{"page":1,"page_count":1,"exercise_templates":[` +
			`{"id":"A1","title":"Squat","type":"weight_reps","primary_muscle_group":"quadriceps"}]}`
		workoutWithoutExercises = `{"page":1,"page_count":1,"workouts":[{"id":"w1","title":"Rest",` +
			`"start_time":"2024-01-01T10:00:00Z","end_time":"2024-01-01T11:00:00Z","exercises":[]}]}`
		oneRecord = `{"page":1,"page_count":1,"workouts":[{"id":"w1","title":"Legs",` +
			`"start_time":"2024-01-01T10:00:00Z","end_time":"2024-01-01T11:00:00Z","exercises":[` +
			`{"title":"Squat","sets":[{"type":"normal","weight_kg":100,"reps":5}]}]}]}`
	)

	tests := []struct {
		name string
		args string
		body string
		list string // path of the list in the output
	}{
		{"workout list", "workout list", emptyAccount, "workouts"},
		{"workout list in a date range", "workout list --since 2024-01-01", emptyAccount, "workouts"},
		{"workout events", "workout events --all", emptyAccount, "events"},
		{"routine list", "routine list", emptyAccount, "routines"},
		{"folder list", "folder list", emptyAccount, "routine_folders"},
		{"exercise list", "exercise list", emptyAccount, "exercise_templates"},
		{"exercise search without a match", "exercise search no-such-thing", oneExercise, "exercise_templates"},
		{"stats summary without workouts", "stats summary", emptyAccount, "exercises.most_frequent"},
		{"stats summary without exercises", "stats summary --period all", workoutWithoutExercises, "exercises.most_frequent"},
		{"stats records without workouts", "stats records", emptyAccount, "personal_records"},
		{"stats records without a match", "stats records --exercise no-such-thing", oneRecord, "personal_records"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, tt.body))

			res := newCLI(t, server.URL).run(append(strings.Fields(tt.args), "-o", "json")...)

			require.Zero(t, res.exitCode, res.stderr)
			var got any
			require.NoError(t, json.Unmarshal([]byte(res.stdout), &got), res.stdout)
			for _, key := range strings.Split(tt.list, ".") {
				require.Contains(t, got, key)
				got = got.(map[string]any)[key]
			}
			assert.Equal(t, []any{}, got)
		})
	}
}

func TestStatsRecordsWithoutAMatchSaysSoInATable(t *testing.T) {
	server := newFakeAPI(t, respond(http.StatusOK, `{"page":1,"page_count":1,"workouts":[]}`))

	res := newCLI(t, server.URL).run("stats", "records", "-o", "table")

	require.Zero(t, res.exitCode, res.stderr)
	assert.Equal(t, "No personal records found.\n", res.stdout)
}
