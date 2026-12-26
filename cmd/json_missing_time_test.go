package cmd

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-305: a reply can leave out the times of a workout, routine or folder.
// JSON output then leaves them out too, as it does for other missing values.
// It must not print 0001-01-01T00:00:00Z, which a script takes for a real date.
func TestJSONLeavesOutMissingTime(t *testing.T) {
	workoutFile := inputFile(t, `{"workout":{"title":"Legs","start_time":"2026-12-01T12:00:00Z","end_time":"2026-12-01T12:30:00Z","is_private":true,"exercises":[]}}`)
	routineFile := inputFile(t, `{"routine":{"title":"Push","exercises":[]}}`)

	// Each item is its JSON up to the times; the test adds them and the "}".
	const (
		workout = `{"id":"w1","title":"Legs","exercises":[]`
		routine = `{"id":"r1","title":"Push","exercises":[]`
		folder  = `{"id":1,"title":"Gym","index":0`
	)
	workoutTimes := []string{"start_time", "end_time", "created_at", "updated_at"}
	savedTimes := []string{"created_at", "updated_at"}

	commands := []struct {
		name   string
		args   []string
		item   string
		fields []string
		before string // the API reply around the item
		after  string
	}{
		{"workout list", []string{"workout", "list"}, workout, workoutTimes, `{"page":1,"page_count":1,"workouts":[`, `]}`},
		{"workout get", []string{"workout", "get", "w1"}, workout, workoutTimes, ``, ``},
		{"workout events", []string{"workout", "events", "--all"}, workout, workoutTimes, `{"page":1,"page_count":1,"events":[{"type":"updated","workout":`, `}]}`},
		{"workout create", []string{"workout", "create", "--file", workoutFile}, workout, workoutTimes, `{"workout":[`, `]}`},
		{"workout update", []string{"workout", "update", "w1", "--file", workoutFile}, workout, workoutTimes, `{"workout":[`, `]}`},
		{"routine list", []string{"routine", "list"}, routine, savedTimes, `{"page":1,"page_count":1,"routines":[`, `]}`},
		{"routine get", []string{"routine", "get", "r1"}, routine, savedTimes, `{"routine":`, `}`},
		{"routine create", []string{"routine", "create", "--file", routineFile}, routine, savedTimes, `{"routine":[`, `]}`},
		{"routine update", []string{"routine", "update", "r1", "--file", routineFile}, routine, savedTimes, `{"routine":[`, `]}`},
		{"folder list", []string{"folder", "list"}, folder, savedTimes, `{"page":1,"page_count":1,"routine_folders":[`, `]}`},
		{"folder get", []string{"folder", "get", "1"}, folder, savedTimes, ``, ``},
		{"folder create", []string{"folder", "create", "Gym"}, folder, savedTimes, `{"routine_folder":`, `}`},
	}
	replies := []struct {
		name  string
		value string // "" leaves the field out of the reply
		want  bool   // whether the output has the field
	}{
		{"absent", ``, false},
		{"null", `null`, false},
		{"known", `"2026-12-01T12:00:00Z"`, true},
	}

	for _, cmd := range commands {
		for _, reply := range replies {
			t.Run(cmd.name+", "+reply.name, func(t *testing.T) {
				item := cmd.item
				if reply.value != "" {
					for _, field := range cmd.fields {
						item += `,"` + field + `":` + reply.value
					}
				}
				server := newFakeAPI(t, respond(http.StatusOK, cmd.before+item+"}"+cmd.after))

				res := newCLI(t, server.URL).run(append(cmd.args, "-o", "json")...)

				require.Equal(t, api.ExitSuccess, res.exitCode, "stderr: %s", res.stderr)
				assert.Contains(t, res.stdout, `"title"`, "the item is printed")
				assert.NotContains(t, res.stdout, "0001-01-01")
				for _, field := range cmd.fields {
					if reply.want {
						assert.Contains(t, res.stdout, `"`+field+`": `+reply.value)
					} else {
						assert.NotContains(t, res.stdout, `"`+field+`"`)
					}
				}
			})
		}
	}
}
