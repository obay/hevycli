package cmd

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// E12 in docs/plan.md: a workout or routine is read alone, without the outer key, as get
// prints it. What is sent is the same as with the key, from a file and from standard input.
func TestRecordAloneIsSentLikeWrapped(t *testing.T) {
	const exercises = `"exercises":[{"index":0,"title":"Squat","exercise_template_id":"D04AC939","superset_id":0,` +
		`"notes":"Slow","sets":[{"index":0,"type":"normal","weight_kg":62.25,"reps":8}]},` +
		`{"exercise_template_id":"79D0BB3A","sets":[]}]`
	tests := []struct{ kind, name, record string }{
		{"routine", "small", fileRecords[0].fields},
		{"routine", "as get prints it", `{"id":"x1","title":"Old","folder_id":42,"created_at":"2026-12-01T09:00:00Z",` +
			`"updated_at":"2026-12-02T09:00:00Z",` + exercises + `}`},
		{"routine", "own notes", `{"title":"Old","notes":"Focus on form",` + exercises + `}`},
		{"routine", "keys in capitals", `{"TITLE":"Old","Exercises":[]}`},
		{"routine", "without a title", `{"exercises":[]}`}, // --title gives it
		{"workout", "small", fileRecords[1].fields},
		{"workout", "as get prints it", `{"id":"x1","title":"Old","description":"Felt good","routine_id":"r1","is_private":true,` +
			`"start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","created_at":"2026-12-01T10:00:00Z",` +
			`"updated_at":"2026-12-02T09:00:00Z",` + exercises + `}`},
	}
	for _, tt := range tests {
		for _, write := range writes {
			for _, flags := range overrides(tt.kind, write.args[0])[1:] {
				t.Run(tt.kind+" "+write.args[0]+" "+strings.Join(flags, " ")+"/"+tt.name, func(t *testing.T) {
					args := append(append([]string{tt.kind}, write.args...), flags...)
					wrapped, want := runWithStdin(t, "", append(args, "--file", inputFile(t, `{"`+tt.kind+`":`+tt.record+`}`))...)
					require.Equal(t, 0, wrapped.exitCode, "stderr: %s", wrapped.stderr)
					require.Len(t, want, 1)

					res, sent := runWithStdin(t, "", append(args, "--file", inputFile(t, tt.record))...)
					assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
					assert.Equal(t, want, sent)

					res, sent = runWithStdin(t, tt.record, append(args, "--file", "-")...)
					assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
					assert.Equal(t, want, sent)
				})
			}
		}
	}
}

// A workout and a routine both have a title and exercises. So a record that stands alone
// must show that it is of the right kind, or the command stops.
func TestRecordAloneOfTheWrongKindIsRefused(t *testing.T) {
	const times = `"start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z",`
	tests := []struct{ kind, name, record, want string }{
		{"routine", "workout", `{` + times + `"title":"Old","exercises":[]}`, `"start_time"`},
		{"routine", "only an end", `{"title":"Old","end_time":"2026-12-01T10:00:00Z","exercises":[]}`, `"end_time"`},
		{"routine", "routine_id", `{"title":"Old","routine_id":"r1","exercises":[]}`, `"routine_id"`},
		{"routine", "description", `{"title":"Old","description":"","exercises":[]}`, `"description"`},
		{"routine", "is_private", `{"title":"Old","is_private":false,"exercises":[]}`, `"is_private"`},
		{"routine", "null", `{"title":"Old","start_time":null,"exercises":[]}`, `"start_time"`},
		{"routine", "in capitals", `{"title":"Old","START_TIME":"2026-12-01T09:00:00Z","exercises":[]}`, `"start_time"`},

		{"workout", "routine", `{"title":"Old","folder_id":42,"is_private":true,"exercises":[]}`, `"folder_id"`},
		{"workout", "folder_id with times", `{` + times + `"title":"Old","folder_id":null,"is_private":true,"exercises":[]}`, `"folder_id"`},
		{"workout", "routine without a folder", `{"title":"Old","is_private":true,"exercises":[]}`, `no "start_time"`},
		{"workout", "no end", `{"title":"Old","start_time":"2026-12-01T09:00:00Z","is_private":true,"exercises":[]}`, `no "end_time"`},
		{"workout", "blank start", `{"title":"Old","start_time":" ","end_time":"2026-12-01T10:00:00Z","is_private":true,"exercises":[]}`, `no "start_time"`},
		{"workout", "null end", `{"title":"Old","start_time":"2026-12-01T09:00:00Z","end_time":null,"is_private":true,"exercises":[]}`, `no "end_time"`},
	}
	for _, tt := range tests {
		for _, write := range writes {
			for _, flags := range overrides(tt.kind, write.args[0]) {
				name := strings.Join(append([]string{tt.kind, write.args[0]}, flags...), " ")
				t.Run(name+"/"+tt.name, func(t *testing.T) {
					res, sent := runWrite(t, tt.kind, write.args, tt.record, flags...)

					message := refusedMessage(t, res, sent)
					assert.Contains(t, message, tt.want)
					assert.Contains(t, message, "nothing was sent")
				})
			}
		}
	}
}

// The outer key of another record says what the file holds, also when fields beside it
// would make a record that stands alone. Sending those would lose what is behind the key.
func TestOuterKeyOfAnotherRecordDecides(t *testing.T) {
	for _, rec := range fileRecords {
		others := map[string]string{
			rec.other:                  "a " + rec.other,
			strings.ToUpper(rec.other): "a " + rec.other,
			"exercise":                 "an exercise",
		}
		for key, holds := range others {
			content := strings.Replace(rec.fields, `{`, `{"`+key+`":{"title":"Kept"},`, 1)
			for _, write := range writes {
				for _, flags := range overrides(rec.kind, write.args[0]) {
					name := strings.Join(append([]string{rec.kind, write.args[0]}, flags...), " ")
					t.Run(name+"/"+key, func(t *testing.T) {
						res, sent := runWrite(t, rec.kind, write.args, content, flags...)

						assert.Contains(t, refusedMessage(t, res, sent),
							"the file holds "+holds+", not a "+rec.kind+"; nothing was sent")
					})
				}
			}
		}
	}
}

// The other checks of a file hold for a record that stands alone too.
func TestRecordAloneIsChecked(t *testing.T) {
	const workout = `"start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","is_private":true,`
	for kind, start := range map[string]string{"routine": `{`, "workout": `{` + workout} {
		tests := []struct{ name, record, want string }{
			{"no exercises", start + `"title":"Old"}`, `the ` + kind + ` has no "exercises"`},
			{"exercises null", start + `"title":"Old","exercises":null}`, `the ` + kind + ` has no "exercises"`},
			{"exercises misspelled", start + `"title":"Old","exercise":[]}`, `the ` + kind + ` has no "exercises"`},
			{"no sets", start + `"title":"Old","exercises":[{"exercise_template_id":"D04AC939"}]}`, `exercise 1 has no "sets"`},
			{"notes disagree", start + `"title":"Old","exercises":[{"exercise_template_id":"D04AC939","sets":[],` +
				`"notes":"New","pinned_notes":[{"content":"Old"}]}]}`, `"notes" and "pinned_notes" disagree`},
			{"truncated", start + `"title":"Old","exercises":[]`, "unexpected end of JSON input"},
			{"wrong type", start + `"title":5,"exercises":[]}`, "title"},
		}
		for _, write := range writes {
			for _, tt := range tests {
				t.Run(kind+" "+write.args[0]+"/"+tt.name, func(t *testing.T) {
					res, sent := runWrite(t, kind, write.args, tt.record, "--title", "New")

					assert.Contains(t, refusedMessage(t, res, sent), tt.want)
				})
			}
		}
	}
}

// The API makes a workout public when is_private is left out, and get does not print it.
func TestWorkoutAloneNeedsItsPrivacyToUpdate(t *testing.T) {
	record := strings.Replace(fileRecords[1].fields, `"is_private":true,`, ``, 1)

	res, sent := runWrite(t, "workout", []string{"update", "x1"}, record)

	assert.Contains(t, refusedMessage(t, res, sent), `"is_private" is required`)
}

// What get prints is sent back without a change by hand: a routine as it is, a workout
// with its privacy.
func TestGetOutputGoesStraightBack(t *testing.T) {
	const exercise = `{"index":0,"title":"Squat","exercise_template_id":"D04AC939","sets":[{"index":0,"type":"normal","reps":8}]}`
	for _, rec := range records {
		for _, write := range writes {
			t.Run(rec.kind+" "+write.args[0], func(t *testing.T) {
				server := newFakeAPI(t, respond(http.StatusOK, rec.reply(exercise)))
				got := newCLI(t, server.URL).run(rec.kind, "get", "x1", "-o", "json")
				require.Equal(t, 0, got.exitCode, "stderr: %s", got.stderr)
				record := got.stdout
				if rec.kind == "workout" {
					record = strings.Replace(record, "{", `{"is_private":true,`, 1)
				}

				res, sent := runWithStdin(t, record, append(append([]string{rec.kind}, write.args...), "--file", "-")...)

				assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
				require.Len(t, sent, 1)
				assert.Contains(t, sent[0], `"exercise_template_id":"D04AC939"`)
			})
		}
	}
}

// The help of each command says that the file can be what get printed.
func TestHelpSaysRecordCanStandAlone(t *testing.T) {
	for _, rec := range records {
		for _, write := range writes {
			help := newCLI(t, defaultURL).run(rec.kind, write.args[0], "--help")

			require.Zero(t, help.exitCode, help.stderr)
			assert.Contains(t, help.stdout, `"hevycli `+rec.kind+` get <`+rec.kind+`-id> -o json"`)
			assert.Contains(t, help.stdout, `without the outer "`+rec.kind+`" key`)
		}
	}
}
