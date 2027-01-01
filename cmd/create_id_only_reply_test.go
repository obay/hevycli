package cmd

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-64: the API spec answers an exercise create with only {"id": <integer>}.
// The output must describe the exercise that was created, not blank fields.
func TestExerciseCreate_IDOnlyReply(t *testing.T) {
	file := filepath.Join(t.TempDir(), "exercise.json")
	require.NoError(t, os.WriteFile(file, []byte(`{"exercise":{
		"title":"Cable Fly","exercise_type":"weight_reps","muscle_group":"chest",
		"equipment_category":"machine","other_muscles":["triceps","shoulders"]}}`), 0o600))

	run := func(t *testing.T, reply, format string) string {
		server := newFakeAPI(t, respond(http.StatusOK, reply))
		res := newCLI(t, server.URL).run("exercise", "create", "--file", file, "-o", format, "--quiet")
		require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
		assert.Len(t, server.requestKeys(), 1)
		return res.stdout
	}

	t.Run("human", func(t *testing.T) {
		assert.Equal(t, `Custom exercise created successfully!
ID: 123
Title: Cable Fly
Type: weight_reps
Primary Muscle: chest
Equipment: machine
Secondary Muscles: triceps, shoulders
Custom: Yes
`, run(t, `{"id":123}`, "table"))
	})

	t.Run("json", func(t *testing.T) {
		assert.JSONEq(t, `{"id":"123","title":"Cable Fly","type":"weight_reps",
			"primary_muscle_group":"chest","secondary_muscle_groups":["triceps","shoulders"],
			"equipment":"machine","is_custom":true}`, run(t, `{"id":123}`, "json"))
	})

	t.Run("fields in the reply win", func(t *testing.T) {
		assert.JSONEq(t, `{"id":"A1","title":"Fly","type":"reps_only",
			"primary_muscle_group":"lats","secondary_muscle_groups":["biceps"],
			"equipment":"other","is_custom":true}`,
			run(t, `{"id":"A1","title":"Fly","type":"reps_only","primary_muscle_group":"lats",
				"secondary_muscle_groups":["biceps"],"equipment":"other","is_custom":true}`, "json"))
	})
}

// HEV-64: the API spec answers a folder create with the bare folder.
func TestFolderCreate_BareReply(t *testing.T) {
	server := newFakeAPI(t, respond(http.StatusOK, `{"id":42,"index":0,"title":"Push"}`))

	res := newCLI(t, server.URL).run("folder", "create", "Push", "-o", "table", "--quiet")

	require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	assert.Equal(t, "Folder created successfully!\nID: 42\nTitle: Push\nIndex: 0\n", res.stdout)
}
