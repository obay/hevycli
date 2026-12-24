package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-224: exercises done equally often are listed by name, so the five that
// are shown are the same on every run. The count still comes first.
func TestStatsSummaryOrdersTiedExercisesByName(t *testing.T) {
	// Twelve exercises: an accidental pass has a chance of 1 in 7,920.
	var exercises []string
	for _, title := range []string{
		"Row", "Curl", "Squat", "Lunge", "Dip", "Plank",
		"Deadlift", "Zercher Squat", "Bench Press", "Pull Up", "Crunch", "Leg Press",
		"Zercher Squat", // the second time: the only exercise that is not tied
	} {
		exercises = append(exercises, fmt.Sprintf(`{"title":%q,"sets":[]}`, title))
	}
	body := `{"page":1,"page_count":1,"workouts":[{"id":"w1","title":"Full Body",` +
		`"start_time":"2025-01-06T10:00:00Z","end_time":"2025-01-06T11:00:00Z",` +
		`"exercises":[` + strings.Join(exercises, ",") + `]}]}`
	want := []string{"Zercher Squat", "Bench Press", "Crunch", "Curl", "Deadlift"}

	t.Run("json", func(t *testing.T) {
		c := newCLI(t, newFakeAPI(t, respond(http.StatusOK, body)).URL)

		res := c.run("stats", "summary", "--period", "all", "-o", "json")

		require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
		var got struct {
			Exercises struct {
				MostFrequent []struct {
					Name string `json:"name"`
				} `json:"most_frequent"`
			} `json:"exercises"`
		}
		require.NoError(t, json.Unmarshal([]byte(res.stdout), &got))
		var names []string
		for _, ex := range got.Exercises.MostFrequent {
			names = append(names, ex.Name)
		}
		assert.Equal(t, want, names)
	})

	t.Run("human output", func(t *testing.T) {
		c := newCLI(t, newFakeAPI(t, respond(http.StatusOK, body)).URL)

		res := c.run("stats", "summary", "--period", "all")

		require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
		_, list, found := strings.Cut(res.stdout, "Most frequent:\n")
		require.True(t, found, "stdout: %s", res.stdout)
		lines := strings.Split(list, "\n")
		require.GreaterOrEqual(t, len(lines), len(want))
		for i, name := range want {
			assert.Contains(t, lines[i], name)
		}
	})
}
