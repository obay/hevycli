package cmd

import (
	"net/http"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/stretchr/testify/assert"

	"github.com/obay/hevycli/internal/api"
)

// evil is stored text, as it appears in the API's JSON, that clears the screen
// with a terminal escape sequence, in its 7-bit and its 8-bit form. clean is
// what human output shows for it.
const (
	evil  = `Push\u001b[2J\u009b2J\u0007`
	clean = "Push [2J 2J "
)

// controlCharacters returns the control characters in s, except line breaks.
func controlCharacters(s string) string {
	return strings.Map(func(r rune) rune {
		if r != '\n' && unicode.IsControl(r) {
			return r
		}
		return -1
	}, s)
}

// HEV-289: stored text cannot send terminal escape sequences through human
// output. JSON output keeps it as it is stored.
func TestHumanOutputReplacesControlCharacters(t *testing.T) {
	yesterday := time.Now().Add(-24 * time.Hour).UTC().Format(time.RFC3339)
	// fill puts evil and yesterday's time into a JSON body.
	fill := func(body string) string {
		return strings.NewReplacer("EVIL", evil, "TIME", yesterday).Replace(body)
	}

	exercise := fill(`{"id":"IDEVIL","title":"EVIL","type":"TYPEEVIL","primary_muscle_group":"MUSCLEEVIL","secondary_muscle_groups":["SECONDEVIL"],"equipment":"GEAREVIL","is_custom":false}`)
	exercises := `{"page":1,"page_count":1,"exercise_templates":[` + exercise + `]}`
	folder := fill(`{"id":42,"index":1,"title":"EVIL","created_at":"TIME","updated_at":"TIME"}`)
	folders := `{"page":1,"page_count":1,"routine_folders":[` + folder + `]}`
	routine := fill(`{"id":"IDEVIL","title":"EVIL","created_at":"TIME","updated_at":"TIME","exercises":[{"index":0,"title":"EXEVIL","notes":"NOTEEVIL\r\nline 2","exercise_template_id":"T1","sets":[{"index":0,"type":"SETEVIL"}]}]}`)
	routines := `{"page":1,"page_count":1,"routines":[` + routine + `]}`
	workout := fill(`{"id":"IDEVIL","title":"EVIL","description":"DESCEVIL\nline 2","start_time":"TIME","end_time":"TIME","created_at":"TIME","updated_at":"TIME","exercises":[{"index":0,"title":"EXEVIL","notes":"NOTEEVIL\r\nline 2","exercise_template_id":"T1","sets":[{"index":0,"type":"SETEVIL","weight_kg":50,"reps":5}]}]}`)
	workouts := `{"page":1,"page_count":1,"workouts":[` + workout + `]}`
	events := `{"page":1,"page_count":1,"events":[{"type":"updated","workout":` + workout + `}]}`

	workoutFile := inputFile(t, `{"workout":{"title":"A","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","is_private":true,"exercises":[]}}`)
	routineFile := inputFile(t, `{"routine":{"title":"A","exercises":[]}}`)

	tests := []struct {
		args []string
		body string
		want []string // in table and plain output
	}{
		{[]string{"exercise", "list"}, exercises, []string{"ID" + clean, "MUSCLE" + clean, "GEAR" + clean}},
		{[]string{"exercise", "search", "push"}, exercises, []string{"ID" + clean, "MUSCLE" + clean, "GEAR" + clean}},
		{[]string{"exercise", "get", "x"}, exercise, []string{
			"Exercise: " + clean, "ID: ID" + clean, "Primary Muscle: MUSCLE" + clean,
			"Secondary Muscles: SECOND" + clean, "Equipment: GEAR" + clean, "Type: TYPE" + clean}},
		{[]string{"exercise", "create", "--title", "A", "--muscle", "chest"}, `{"exercise_template":` + exercise + `}`, []string{
			"ID: ID" + clean, "Title: " + clean, "Type: TYPE" + clean, "Primary Muscle: MUSCLE" + clean, "Equipment: GEAR" + clean}},
		{[]string{"folder", "list"}, folders, []string{clean}},
		{[]string{"folder", "get", "42"}, folder, []string{"Folder: " + clean}},
		{[]string{"folder", "create", "A"}, `{"routine_folder":` + folder + `}`, []string{"Title: " + clean}},
		{[]string{"routine", "list"}, routines, []string{"ID" + clean}},
		{[]string{"routine", "get", "x"}, `{"routine":` + routine + `}`, []string{
			"Routine: " + clean, "ID: ID" + clean, "1. EX" + clean, "SET" + clean,
			"Notes: NOTE" + clean + "\nline 2\n"}},
		{[]string{"routine", "create", "--file", routineFile}, `{"routine":` + routine + `}`, []string{"ID: ID" + clean, "Title: " + clean}},
		{[]string{"routine", "update", "x", "--file", routineFile}, `{"routine":` + routine + `}`, []string{"ID: ID" + clean, "Title: " + clean}},
		{[]string{"workout", "list"}, workouts, []string{"ID" + clean}},
		{[]string{"workout", "get", "x"}, workout, []string{
			"Workout: " + clean, "ID: ID" + clean, "1. EX" + clean, "SET" + clean,
			"Description: DESC" + clean + "\nline 2\n", "Notes: NOTE" + clean + "\nline 2\n"}},
		{[]string{"workout", "create", "--file", workoutFile}, `{"workout":` + workout + `}`, []string{"ID: ID" + clean, "Title: " + clean}},
		{[]string{"workout", "update", "x", "--file", workoutFile}, `{"workout":` + workout + `}`, []string{"ID: ID" + clean, "Title: " + clean}},
		{[]string{"workout", "events", "--all"}, events, []string{"ID" + clean}},
		{[]string{"stats", "summary"}, workouts, []string{"1. EX" + clean}},
		{[]string{"stats", "records"}, workouts, []string{"EX" + clean}},
		{[]string{"stats", "progress", "push"}, workouts, []string{"Progress: "}},
	}
	for _, tt := range tests {
		name := strings.Join(tt.args[:2], " ")
		for _, format := range []string{"table", "plain"} {
			t.Run(name+"/"+format, func(t *testing.T) {
				t.Parallel()
				server := newFakeAPI(t, respond(http.StatusOK, tt.body))

				res := newCLI(t, server.URL).run(append(tt.args[:len(tt.args):len(tt.args)], "-o", format)...)

				assert.Equal(t, api.ExitSuccess, res.exitCode, "stderr: %s", res.stderr)
				assert.Empty(t, controlCharacters(res.stdout), "control characters in %q", res.stdout)
				for _, want := range tt.want {
					assert.Contains(t, res.stdout, want)
				}
			})
		}
		t.Run(name+"/json", func(t *testing.T) {
			t.Parallel()
			server := newFakeAPI(t, respond(http.StatusOK, tt.body))

			res := newCLI(t, server.URL).run(append(tt.args[:len(tt.args):len(tt.args)], "-o", "json")...)

			assert.Equal(t, api.ExitSuccess, res.exitCode, "stderr: %s", res.stderr)
			if name != "stats progress" { // it prints the name that was asked for
				assert.Contains(t, res.stdout, `Push\u001b[2J`)
			}
		})
	}
}

// A cut title fits its column with the replaced characters counted.
func TestListsCutTitlesAfterReplacingControlCharacters(t *testing.T) {
	body := `{"page":1,"page_count":1,"exercise_templates":[{"id":"ID1","title":"` + strings.Repeat(`a\u001b`, 20) + `"}]}`
	server := newFakeAPI(t, respond(http.StatusOK, body))

	res := newCLI(t, server.URL).run("exercise", "list", "-o", "plain")

	assert.Contains(t, res.stdout, "ID1|"+strings.Repeat("a ", 13)+"a...|")
}

// Errors are human output too: this one repeats an exercise title, which comes
// from the command line.
func TestHumanErrorsReplaceControlCharacters(t *testing.T) {
	for _, format := range []string{"table", "plain"} {
		t.Run(format, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, `{"page":1,"page_count":1,"workouts":[]}`))

			res := newCLI(t, server.URL).run("stats", "progress", "Push\x1b[2J", "-o", format)

			assert.Equal(t, api.ExitGeneralError, res.exitCode)
			assert.Contains(t, res.stderr, "no data found for exercise 'Push [2J'")
		})
	}
}
