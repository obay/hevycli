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

// runWrite sends a file with a create or update command. It returns the result and the
// bodies that the fake server received.
func runWrite(t *testing.T, kind string, write []string, content string, flags ...string) (cliResult, []string) {
	t.Helper()
	bodies := make(chan string, 10)
	server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		bodies <- string(body)
		respond(http.StatusOK, `{"`+kind+`":{"id":"x1","title":"New"}}`)(w, r)
	})
	args := append([]string{kind}, write...)
	args = append(args, "--file", inputFile(t, content), "-o", "json")

	res := newCLI(t, server.URL).run(append(args, flags...)...)

	var sent []string
	for len(bodies) > 0 {
		sent = append(sent, <-bodies)
	}
	return res, sent
}

// wholeUntilExercises is a file of each kind up to its exercises, which a test adds.
var wholeUntilExercises = map[string]string{
	"routine": `{"routine":{"title":"Old","notes":"Focus on form"`,
	"workout": `{"workout":{"title":"Old","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","is_private":true`,
}

// A routine or workout replaces the whole record in Hevy, so one without its exercises
// could remove them all. K21 in docs/plan.md: what is missing stops the command, and the
// error names the field and where it is.
func TestWriteStopsWhenRecordIsIncomplete(t *testing.T) {
	const whole = `{"exercise_template_id":"D04AC939","sets":[{"type":"warmup","reps":10},{"type":"normal","reps":8}]}`
	for _, kind := range []string{"routine", "workout"} {
		noExercises := `the ` + kind + ` has no "exercises"`
		tests := []struct{ name, fields, want string }{
			{"no exercises", ``, noExercises},
			{"exercises null", `,"exercises":null`, noExercises},
			{"exercises misspelled", `,"exercise":[` + whole + `]`, noExercises},
			{"exercises repeated as null", `,"exercises":[` + whole + `],"exercises":null`, noExercises},

			{"no template ID", `,"exercises":[{"sets":[]}]`, `exercise 1 has no "exercise_template_id"`},
			{"template ID null", `,"exercises":[` + whole + `,{"exercise_template_id":null,"sets":[]}]`,
				`exercise 2 has no "exercise_template_id"`},
			{"template ID empty", `,"exercises":[{"exercise_template_id":"","sets":[]}]`, `exercise 1 has no "exercise_template_id"`},
			{"template ID blank", `,"exercises":[{"exercise_template_id":" ","sets":[]}]`, `exercise 1 has no "exercise_template_id"`},
			{"template ID misspelled", `,"exercises":[` + whole + `,` + whole + `,{"template_id":"D04AC939","sets":[]}]`,
				`exercise 3 has no "exercise_template_id"`},
			{"exercise null", `,"exercises":[` + whole + `,null]`, `exercise 2 has no "exercise_template_id"`},

			{"no sets", `,"exercises":[` + whole + `,{"exercise_template_id":"79D0BB3A"}]`, `exercise 2 has no "sets"`},
			{"sets null", `,"exercises":[{"exercise_template_id":"79D0BB3A","sets":null}]`, `exercise 1 has no "sets"`},
			{"sets misspelled", `,"exercises":[` + whole + `,{"exercise_template_id":"79D0BB3A","set":[{"type":"normal"}]}]`,
				`exercise 2 has no "sets"`},

			{"no set type", `,"exercises":[` + whole + `,{"exercise_template_id":"79D0BB3A","sets":[{"type":"normal"},{"type":"normal"},{"reps":8}]}]`,
				`set 3 of exercise 2 has no "type"`},
			{"set type null", `,"exercises":[{"exercise_template_id":"79D0BB3A","sets":[{"type":null}]}]`, `set 1 of exercise 1 has no "type"`},
			{"set type empty", `,"exercises":[{"exercise_template_id":"79D0BB3A","sets":[{"type":""}]}]`, `set 1 of exercise 1 has no "type"`},
			{"set type misspelled", `,"exercises":[{"exercise_template_id":"79D0BB3A","sets":[{"type":"normal"},{"set_type":"normal"}]}]`,
				`set 2 of exercise 1 has no "type"`},
			{"set null", `,"exercises":[{"exercise_template_id":"79D0BB3A","sets":[null]}]`, `set 1 of exercise 1 has no "type"`},
		}
		for _, write := range writes {
			for _, flags := range overrides(kind, write.args[0]) {
				for _, tt := range tests {
					name := strings.Join(append([]string{kind, write.args[0]}, flags...), " ")
					t.Run(name+"/"+tt.name, func(t *testing.T) {
						res, sent := runWrite(t, kind, write.args, wholeUntilExercises[kind]+tt.fields+`}}`, flags...)

						message := refusedMessage(t, res, sent)
						assert.Contains(t, message, tt.want+"; nothing was sent")
					})
				}
			}
		}
	}
}

// With --title, a workout file with only its privacy was sent with empty times and no
// exercises.
func TestWorkoutUpdateStopsWhenFileHasOnlyPrivacy(t *testing.T) {
	res, sent := runWrite(t, "workout", []string{"update", "x1"}, `{"workout":{"is_private":true}}`, "--title", "New")

	assert.Contains(t, refusedMessage(t, res, sent), `the workout has no "exercises"`)
}

// An empty list that is written out states the intent, so it is sent as it is.
func TestWriteSendsEmptyLists(t *testing.T) {
	for _, kind := range []string{"routine", "workout"} {
		for _, write := range writes {
			for name, exercises := range map[string]string{
				"no exercises": `[]`,
				"no sets":      `[{"exercise_template_id":"D04AC939","sets":[]}]`,
			} {
				t.Run(kind+" "+write.args[0]+"/"+name, func(t *testing.T) {
					res, sent := runWrite(t, kind, write.args, wholeUntilExercises[kind]+`,"exercises":`+exercises+`}}`)

					assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
					require.Len(t, sent, 1)
					var body map[string]map[string]json.RawMessage
					require.NoError(t, json.Unmarshal([]byte(sent[0]), &body))
					assert.JSONEq(t, exercises, string(body[kind]["exercises"]))
				})
			}
		}
	}
}

// What get prints can be sent back as it is, inside the outer key, also when Hevy returns
// empty lists. A workout needs its privacy too, which get cannot print.
func TestGetOutputIsAccepted(t *testing.T) {
	const set = `{"index":0,"type":"normal","weight_kg":100,"reps":8,"distance_meters":null,"duration_seconds":null,"custom_metric":null}`
	for _, rec := range records {
		for _, write := range writes {
			for name, exercises := range map[string]string{
				"exercises with sets": `{"index":0,"title":"Squat","notes":"","exercise_template_id":"D04AC939","superset_id":null,"sets":[` + set + `]}`,
				"exercise, no sets":   `{"index":0,"title":"Squat","notes":"","exercise_template_id":"D04AC939","superset_id":null,"sets":[]}`,
				"no exercises":        ``,
			} {
				t.Run(rec.kind+" "+write.args[0]+"/"+name, func(t *testing.T) {
					server := newFakeAPI(t, respond(http.StatusOK, rec.reply(exercises)))
					got := newCLI(t, server.URL).run(rec.kind, "get", "x1", "-o", "json")
					require.Equal(t, 0, got.exitCode, "stderr: %s", got.stderr)
					record := strings.TrimSpace(got.stdout)
					if rec.kind == "workout" {
						record = strings.Replace(record, "{", `{"is_private":true,`, 1)
					}

					res, sent := runWrite(t, rec.kind, write.args, `{"`+rec.kind+`":`+record+`}`)

					assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
					assert.Len(t, sent, 1)
				})
			}
		}
	}
}
