package cmd

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The record that the files below change, without the end mark. Only the kind differs: a
// workout has its times too.
func toonRecord(kind string) string {
	times := ""
	if kind == "workout" {
		times = "start_time: 2026-12-01T09:00:00Z\nend_time: 2026-12-01T10:00:00Z\nis_private: true\n"
	}
	return times + `title: Old
exercises[1]:
  - exercise_template_id: D04AC939
    notes: Slow
    sets[1]{type,weight_kg,reps}:
      normal,60,8
`
}

// wrap puts a TOON record inside its outer name.
func wrap(kind, content string) string {
	return kind + ":\n  " + strings.ReplaceAll(strings.TrimSuffix(content, "\n"), "\n", "\n  ") + "\n"
}

// HEV-706: TOON itself loses or changes this text without a word, so hevycli refuses it.
// Each edit replaces a part of the record above.
func TestTOONThatLosesTextIsRefused(t *testing.T) {
	tests := []struct {
		name, from, to string
		want           string
	}{
		// The second line of a text looks like a field, and so does a misspelled name.
		{"second line of a note", "notes: Slow\n", "notes: Slow\n    Rest: 90\n", `"Rest" in item 1 of "exercises" is not a field`},
		{"second line of a note, lower case", "notes: Slow\n", "notes: Slow\n    rest: 90\n", `"rest" in item 1 of "exercises" is not a field`},
		{"second line of the title", "title: Old\n", "title: Old\nRest: 90\n", `"Rest" is not a field`},
		{"column with another name", "weight_kg", "weight", `"weight" in item 1 of "sets" in item 1 of "exercises" is not a field`},
		{"field of a set in an exercise", "notes: Slow\n", "notes: Slow\n    reps: 8\n", `"reps" in item 1 of "exercises" is not a field`},
		{"field of an exercise in the record", "title: Old\n", "title: Old\nsets: []\n", `"sets" is not a field`},
		{"unknown field that is null", "title: Old\n", "title: Old\nRest: null\n", `"Rest" is not a field`},
		{"field of a rep range", "sets[1]{type,weight_kg,reps}:\n      normal,60,8", "sets[1]:\n      - type: normal\n        rep_range:\n          min: 8",
			`"min" in "rep_range" in item 1 of "sets" in item 1 of "exercises" is not a field`},

		// A comment can be the second line of a text, or stand for what was left out.
		{"comment after a note", "notes: Slow\n", "notes: Slow\n    # Heavy\n", "starts with #"},
		{"comment for the other exercises", "      normal,60,8\n", "      normal,60,8\n  # ... other exercises unchanged\n", "starts with #"},
		{"comment between rows", "      normal,60,8\n", "      # warm up first\n      normal,60,8\n", "starts with #"},
		{"comment after the first field", "title: Old\n", "title: Old\n# Heavy\n", "starts with #"},

		// TOON keeps single quotes as apostrophes.
		{"title in single quotes", "title: Old", "title: '100'", `write it as "100"`},
		{"note in single quotes", "notes: Slow", "notes: 'Slow: \"down\"'", `write it as "Slow: \"down\""`},
		{"cell in single quotes", "normal,60", "'normal',60", `write it as "normal"`},
		{"number in single quotes", "60,8", "60,'8'", `write it as "8"`},
		{"item in single quotes", "exercises[1]:", "exercises[1]:\n  - 'Squat'\nx[1]:", `write it as "Squat"`},
		{"empty text in single quotes", "title: Old", "title: ''", `write it as ""`},
	}
	for _, kind := range []string{"routine", "workout"} {
		for _, tt := range tests {
			edited := strings.Replace(toonRecord(kind), tt.from, tt.to, 1)
			require.NotEqual(t, toonRecord(kind), edited)
			for name, content := range map[string]string{"alone": edited, "wrapped": wrap(kind, edited)} {
				for _, write := range writes {
					t.Run(strings.Join([]string{kind, write.args[0], tt.name, name}, "/"), func(t *testing.T) {
						t.Parallel()
						want := tt.want
						if name == "wrapped" && strings.HasPrefix(want, `"`) {
							want = strings.Replace(want, " is not", ` in "`+kind+`" is not`, 1)
						}
						args := append(append([]string{kind}, write.args...), "--title", "New")

						res, sent := runTOON(t, content+"end_of: "+kind, false, args...)

						message := refusedMessage(t, res, sent)
						assert.Contains(t, message, want)
						assert.Contains(t, message, "nothing was sent")
						assert.NotContains(t, message, "cut off")
					})
				}
			}
		}
	}
}

// The error says how to write what was probably meant.
func TestTOONThatLosesTextSaysWhatToDo(t *testing.T) {
	tests := []struct{ name, from, to, want string }{
		{"unknown field", "notes: Slow\n", "notes: Slow\n    Rest: 90\n", `in double quotes, such as "First\nSecond"`},
		{"the fields there are", "weight_kg", "weight", "type, weight_kg, reps, distance_meters, duration_seconds, custom_metric, rep_range"},
		{"comment", "notes: Slow\n", "notes: Slow\n    # Heavy\n", `line 5: `},
		{"comment that is text", "notes: Slow\n", "notes: Slow\n    # Heavy\n", `in double quotes, such as "First\nSecond"`},
		{"comment that is none", "notes: Slow\n", "notes: Slow\n    # Heavy\n", `remove the line`},
		{"single quotes", "title: Old", "title: '100'", `line 1: `},
		{"single quotes that are meant", "title: Old", "title: '100'", `"'100'"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := strings.Replace(toonRecord("routine"), tt.from, tt.to, 1)

			res, sent := runTOON(t, content+"end_of: routine", false, "routine", "create")

			assert.Contains(t, refusedMessage(t, res, sent), tt.want)
		})
	}
}

// A field beside the outer name would be dropped, whatever its name.
func TestTOONFieldBesideTheOuterNameIsRefused(t *testing.T) {
	for _, field := range []string{"notes: Slow", "folder_id: 42", "title: New", "workout: null"} {
		for name, content := range map[string]string{
			"before": field + "\n" + wrap("routine", toonRecord("routine")),
			"after":  wrap("routine", toonRecord("routine")) + field + "\n",
		} {
			t.Run(field+"/"+name, func(t *testing.T) {
				res, sent := runTOON(t, content+"end_of: routine", false, "routine", "update", "x1")

				message := refusedMessage(t, res, sent)
				assert.Contains(t, message, `"`+strings.Split(field, ":")[0]+`" beside "routine"`)
				assert.Contains(t, message, "nothing was sent")
			})
		}
	}
}

// exercise create has the same rules. The names that exercise get prints are not those
// that it reads, so they are unknown too.
func TestExerciseAsTOONThatLosesTextIsRefused(t *testing.T) {
	const whole = "exercise:\n  title: Old\n  exercise_type: duration\n  muscle_group: chest\n  equipment_category: none\n"
	tests := []struct{ name, from, to, want string }{
		{"unknown field", "  title: Old\n", "  title: Old\n  Grip: wide\n", `"Grip" in "exercise" is not a field`},
		{"name that get prints", "exercise_type", "type: duration\n  exercise_type", `"type" in "exercise" is not a field`},
		{"field beside the outer name", "exercise:", "type: duration\nexercise:", `"type" beside "exercise"`},
		{"comment", "  title: Old\n", "  title: Old\n  # Wide\n", "starts with #"},
		{"single quotes", "Old", "'Old'", `write it as "Old"`},
		{"single quotes in a list", "  title: Old\n", "  title: Old\n  other_muscles[2]: neck,'triceps'\n", `write it as "triceps"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, sent := runTOON(t, strings.Replace(whole, tt.from, tt.to, 1)+"end_of: exercise", false, "exercise", "create", "--title", "New")

			assert.Contains(t, refusedMessage(t, res, sent), tt.want)
		})
	}
}

// What TOON takes as it is written, and get prints so, is no mistake.
func TestTOONThatKeepsItsTextIsSent(t *testing.T) {
	tests := []struct{ name, from, to, want string }{
		{"hash in a text", "title: Old", "title: Push # heavy", `"title":"Push # heavy"`},
		{"hash in quotes", "title: Old", `title: "# heavy"`, `"title":"# heavy"`},
		{"hash in a second line in quotes", "notes: Slow", `notes: "Slow\n# heavy"`, `"notes":"Slow\n# heavy"`},
		{"comments before the first field", "title: Old", "# My routine\n\n  # for January\ntitle: Old", `"title":"Old"`},
		{"tilde", "title: Old", "title: ~", `"title":"~"`},
		{"comma at the end", "title: Old", "title: Push,", `"title":"Push,"`},
		{"apostrophe inside", "title: Old", "title: Don't stop", `"title":"Don't stop"`},
		{"apostrophe at the start", "title: Old", "title: '90s squats", `"title":"'90s squats"`},
		{"apostrophe at the end", "title: Old", "title: Lifters'", `"title":"Lifters'"`},
		{"one apostrophe", "title: Old", "title: '", `"title":"'"`},
		{"single quotes in double quotes", "title: Old", `title: "'100'"`, `"title":"'100'"`},
		{"name in capitals", "title: Old", "Title: Old", `"title":"Old"`},
		{"fields that only get prints", "title: Old", "id: x1\ncreated_at: 2026-12-01T09:00:00Z\nupdated_at: null\ntitle: Old", `"title":"Old"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := strings.Replace(toonRecord("routine"), tt.from, tt.to, 1)

			res, sent := runTOON(t, content+"end_of: routine", false, "routine", "update", "x1")

			require.Zero(t, res.exitCode, res.stderr)
			require.Len(t, sent, 1)
			assert.Contains(t, sent[0], tt.want)
		})
	}
}

// The library writes a text in single quotes as it is, which hevycli refuses in a file.
// So the output has double quotes around it, or get output could not be sent back.
func TestAXIQuotesTextInSingleQuotes(t *testing.T) {
	const reply = `{"routine":{"id":"x1","title":"'100'","exercises":[` +
		`{"index":0,"title":"'Squat'","notes":"'slow'","exercise_template_id":"'D04'","sets":[]},` +
		`{"index":1,"title":"Press","notes":"it's 'slow'","exercise_template_id":"D05","sets":[]}]}}`
	c := newCLI(t, newFakeAPI(t, respond(http.StatusOK, reply)).URL)
	c.env = []string{cliTOONEnv + "=1"}
	got := c.start("routine", "get", "x1", "-o", "axi")
	require.Zero(t, got.exitCode, got.stdout)
	for _, want := range []string{`title: "'100'"`, `"'Squat'"`, `"'slow'"`, `"'D04'"`, `it's 'slow'`} {
		assert.Contains(t, got.stdout, want)
	}

	res, sent := runTOON(t, got.stdout, true, "routine", "update", "x1")

	require.Zero(t, res.exitCode, res.stderr)
	assert.Equal(t, []string{`{"routine":{"title":"'100'","exercises":[` +
		`{"exercise_template_id":"'D04'","notes":"'slow'","sets":[]},` +
		`{"exercise_template_id":"D05","notes":"it's 'slow'","sets":[]}]}}`}, sent)
}
