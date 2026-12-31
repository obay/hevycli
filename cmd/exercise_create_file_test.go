package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fileExercise is an exercise as the fields of a file, without the outer key.
const fileExercise = `{"title":"Old","exercise_type":"duration","muscle_group":"chest",` +
	`"equipment_category":"barbell","other_muscles":["triceps"]}`

// runExerciseCreate runs exercise create with a file and flags. It returns the result
// and the bodies that were sent.
func runExerciseCreate(t *testing.T, content string, flags ...string) (cliResult, []string) {
	t.Helper()
	bodies := make(chan string, 10)
	server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		bodies <- string(body)
		respond(http.StatusOK, `{"id":123}`)(w, r)
	})
	args := []string{"exercise", "create", "--file", inputFile(t, content), "-o", "json"}

	res := newCLI(t, server.URL).run(append(args, flags...)...)

	var sent []string
	for len(bodies) > 0 {
		sent = append(sent, <-bodies)
	}
	return res, sent
}

// refusedMessage checks that the command stopped without sending anything, and returns
// the message of its error.
func refusedMessage(t *testing.T, res cliResult, sent []string) string {
	t.Helper()
	assert.Empty(t, sent, "nothing may be sent")
	assert.Equal(t, 1, res.exitCode)
	assert.Empty(t, res.stdout)
	var body struct {
		Error struct{ Code, Message string }
	}
	require.NoError(t, json.Unmarshal([]byte(res.stderr), &body), "stderr: %s", res.stderr)
	assert.Equal(t, "INVALID_INPUT", body.Error.Code)
	return body.Error.Message
}

// A custom exercise cannot be deleted through the API. So a file from which no exercise
// is read must stop the command, also when the flags alone would make an exercise.
func TestExerciseCreateStopsWhenFileHasNoExercise(t *testing.T) {
	files := []struct {
		name, content string
		want          string // what the error says is wrong
	}{
		{"exercise without its key", fileExercise, `the file has no "exercise" key`},
		{"empty object", `{}`, `the file has no "exercise" key`},
		{"null", `null`, `the file has no "exercise" key`},
		{"misspelled key", `{"exercises":` + fileExercise + `}`, `the file has no "exercise" key`},
		{"key of a routine", `{"routine":` + fileExercise + `}`, `the file holds a routine, not an exercise`},
		{"key of a workout", `{"workout":` + fileExercise + `}`, `the file holds a workout, not an exercise`},
		{"key is null", `{"exercise":null}`, `"exercise" in the file holds no exercise data`},
		{"key is empty", `{"exercise":{}}`, `"exercise" in the file holds no exercise data`},
		{"empty file", ``, `the file is empty`},
		{"only white space", " \n\t\r\n", `the file is empty`},
		{"list with the exercise", `[` + fileExercise + `]`, `the file holds a list, not an exercise`},
		{"string", `"x"`, `the file holds a string, not an exercise`},
		{"key with a list", `{"exercise":[` + fileExercise + `]}`, `"exercise" in the file holds a list, not an exercise`},
		{"key with a string", `{"exercise":"x"}`, `"exercise" in the file holds a string, not an exercise`},
	}
	overrides := [][]string{
		nil,
		{"--title", "New"},
		{"--title", "New", "--type", "duration", "--muscle", "chest", "--equipment", "none"},
	}
	for _, flags := range overrides {
		for _, file := range files {
			t.Run(strings.Join(flags, " ")+"/"+file.name, func(t *testing.T) {
				res, sent := runExerciseCreate(t, file.content, flags...)

				message := refusedMessage(t, res, sent)
				assert.Contains(t, message, file.want+"; nothing was sent")
				assert.Contains(t, message, `The exercise must be inside the outer key "exercise": `+
					`{"exercise": {"title": "...", "exercise_type": "...", "muscle_group": "...", "equipment_category": "..."}}`)
				assert.NotContains(t, message, "Go value", "no Go types")
			})
		}
	}
}

// Broken JSON keeps the parser's message: the outer key would be the wrong advice.
func TestExerciseCreateKeepsParserMessage(t *testing.T) {
	for content, want := range map[string]string{
		`{"exercise":{"title":"Old"`:  "unexpected end of JSON input",
		`title: Old`:                  "invalid character",
		`{"exercise":{"title":5}}`:    "title",
		`{"exercise":` + fileExercise: "unexpected end of JSON input",
	} {
		t.Run(content, func(t *testing.T) {
			res, sent := runExerciseCreate(t, content, "--title", "New")

			message := refusedMessage(t, res, sent)
			assert.Contains(t, message, "failed to parse JSON: ")
			assert.Contains(t, message, want)
			assert.NotContains(t, message, "outer key")
		})
	}
}

// Files that were read before are still read, however unusual, and flags still win.
func TestExerciseCreateSendsExerciseFromFile(t *testing.T) {
	for name, content := range map[string]string{
		"plain":                         `{"exercise":` + fileExercise + `}`,
		"key in capitals":               `{"EXERCISE":` + fileExercise + `}`,
		"key repeated as null":          `{"exercise":` + fileExercise + `,"exercise":null}`,
		"key of a routine too":          `{"routine":{},"exercise":` + fileExercise + `}`,
		"other fields beside the key":   `{"title":"Ignored","exercise":` + fileExercise + `}`,
		"unknown field in the exercise": `{"exercise":` + strings.Replace(fileExercise, `{`, `{"is_custom":true,`, 1) + `}`,
	} {
		t.Run(name, func(t *testing.T) {
			res, sent := runExerciseCreate(t, content)
			assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			require.Len(t, sent, 1)
			assert.JSONEq(t, `{"exercise":`+fileExercise+`}`, sent[0])

			res, sent = runExerciseCreate(t, content, "--title", "New", "--type", "reps_only", "--muscle", "lats", "--equipment", "other")
			assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			require.Len(t, sent, 1)
			assert.JSONEq(t, `{"exercise":{"title":"New","exercise_type":"reps_only","muscle_group":"lats",
				"equipment_category":"other","other_muscles":["triceps"]}}`, sent[0])
		})
	}
}
