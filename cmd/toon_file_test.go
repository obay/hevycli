package cmd

import (
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/obay/hevycli/internal/toon"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runTOON runs a command that writes, in a hevycli that uses TOON, with content as its
// file or its standard input. It returns the result and the bodies that were sent.
func runTOON(t *testing.T, content string, stdin bool, args ...string) (cliResult, []string) {
	t.Helper()
	var sent []string // the CLI has ended before this is read
	server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		sent = append(sent, string(body))
		reply := `{"` + args[0] + `":{"id":"x1","title":"Old"}}`
		if args[0] == "exercise" {
			reply = `{"id":123}`
		}
		respond(http.StatusOK, reply)(w, r)
	})
	c := newCLI(t, server.URL)
	c.env = []string{cliTOONEnv + "=1"}
	file := "-"
	if stdin {
		c.stdin = content
	} else {
		file = inputFile(t, content)
	}
	res := c.run(append(append([]string{}, args...), "--file", file, "-o", "json")...)
	return res, sent
}

// asTOON returns a JSON file as TOON, with the end mark of kind.
func asTOON(t *testing.T, kind, content string) string {
	t.Helper()
	text, err := toon.FromJSON([]byte(content))
	require.NoError(t, err)
	return string(text) + "\n" + toon.EndMark(kind) + "\n"
}

// fullRecords are what the API returns for a record with the values that a text format
// gets wrong. An edit makes them the file: from replaces the first, to is the second.
var fullRecords = []struct{ kind, reply, from, to string }{
	{"routine", `{"routine":{"id":"x1","title":"100","folder_id":9007199254740991,` +
		`"created_at":"2026-12-01T09:00:00Z","updated_at":"2026-12-02T09:00:00Z","exercises":[` + fullExercises + `]}}`,
		`"title": "100",`, `"title": "100", "notes": null,`},
	{"workout", `{"id":"x1","title":"100","description":"Felt good: 💪\n\n# \"Best\" day,\\n so far\n","routine_id":"12345",` +
		`"start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00+01:00","exercises":[` + fullExercises + `]}`,
		`"title": "100",`, `"title": "100", "is_private": true,`},
}

const fullExercises = `{"index":0,"title":"Squat","notes":"First line\nSecond: \"slow\", then 5\" more\n- [2]: {a}\n# 💪🏽 صدر ",` +
	`"exercise_template_id":"12345678","superset_id":0,"rest_seconds":90,"sets":[` +
	`{"index":0,"type":"warmup","weight_kg":62.123456789012344,"reps":10},` +
	`{"index":1,"type":"normal","weight_kg":0.1,"reps":8}]},` +
	`{"index":1,"title":"1E5","notes":"  100  ","exercise_template_id":"1E5","superset_id":0,"sets":[` +
	`{"index":0,"type":"normal","distance_meters":400,"duration_seconds":95,"custom_metric":1.5},` +
	`{"index":1,"type":"failure","rep_range":{"start":8,"end":12}},{"index":2,"type":"dropset","rep_range":{"start":8}}]},` +
	`{"index":2,"title":"Rest: \\n","notes":"null","exercise_template_id":"0123","sets":[]},` +
	`{"index":3,"title":"Many notes","notes":"true\n-5","pinned_notes":[{"id":"n1","content":"true"},{"id":"n2","content":"-5"}],` +
	`"exercise_template_id":"true","sets":[{"index":0,"type":"normal","weight_kg":-2.5,"reps":0}]}`

// The exit evidence of increment 3 in docs/plan.md: what get printed is edited and sent
// back as TOON and as JSON, from a file and from standard input, alone and wrapped, and
// Hevy receives the same bytes each time.
func TestRecordIsSentTheSameAsTOON(t *testing.T) {
	for _, full := range fullRecords {
		got := newCLI(t, newFakeAPI(t, respond(http.StatusOK, full.reply)).URL).start(full.kind, "get", "x1", "-o", "json")
		require.Equal(t, 0, got.exitCode, "stderr: %s", got.stderr)
		alone := strings.Replace(got.stdout, full.from, full.to, 1)
		require.NotEqual(t, got.stdout, alone)
		alone = strings.Replace(alone, `"sets": []`, `"superset_id": null, "pinned_notes": [], "sets": []`, 1)
		alone = strings.Replace(alone, `"notes": "null",`, ``, 1) // not together with pinned_notes
		wrapped := `{"` + full.kind + `":` + alone + `}`

		for _, write := range writes {
			args := append([]string{full.kind}, write.args...)
			res, want := runTOON(t, alone, false, args...)
			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			require.Len(t, want, 1)
			for _, value := range []string{`"title":"100"`, `"weight_kg":62.123456789012344`, `"pinned_notes":[]`, `"sets":[]`,
				`"exercise_template_id":"12345678"`, `"exercise_template_id":"1E5"`, `"notes":"  100  "`, `then 5\" more\n- [2]: {a}\n# 💪🏽 صدر "`} {
				assert.Contains(t, want[0], value)
			}

			files := map[string]string{
				"JSON wrapped": wrapped,
				"TOON alone":   asTOON(t, full.kind, alone),
				"TOON wrapped": asTOON(t, full.kind, wrapped),
			}
			for name, content := range files {
				for _, stdin := range []bool{false, true} {
					from := map[bool]string{false: "file", true: "stdin"}[stdin]
					t.Run(full.kind+" "+write.args[0]+"/"+name+"/"+from, func(t *testing.T) {
						res, sent := runTOON(t, content, stdin, args...)

						assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
						assert.Equal(t, want, sent)
					})
				}
			}
		}
	}
}

// Written by hand, not by the library, with what an agent changes between the two.
func TestHandwrittenTOONIsSent(t *testing.T) {
	const routine = `# Made for January
title: "100"
exercises[2]:
  - exercise_template_id: "12345678"
    notes: "Slow\nThen fast: go"
    sets[2]{type,weight_kg,reps,rep_range{start,end}}:
      warmup, 62.50, 10, null, null
      normal, null, null, 8, 12
  - exercise_template_id: D04AC939
    sets: []

end_of: routine`
	const exercise = `exercise:
  title: "21"
  exercise_type: duration
  muscle_group: chest
  equipment_category: barbell
  other_muscles[2]: triceps,shoulders
end_of: exercise
`
	tests := []struct{ name, content, want string }{
		{"routine create", routine, `{"routine":{"title":"100","folder_id":null,"exercises":[` +
			`{"exercise_template_id":"12345678","notes":"Slow\nThen fast: go","sets":[{"type":"warmup","weight_kg":62.5,"reps":10,"rep_range":{}},` +
			`{"type":"normal","rep_range":{"start":8,"end":12}}]},{"exercise_template_id":"D04AC939","sets":[]}]}}`},
		{"exercise create", exercise, `{"exercise":{"title":"21","exercise_type":"duration","equipment_category":"barbell",` +
			`"muscle_group":"chest","other_muscles":["triceps","shoulders"]}}`},
	}
	for _, tt := range tests {
		for _, content := range []string{tt.content, strings.ReplaceAll(tt.content, "\n", "\r\n"), tt.content + "\n\n  \n"} {
			for _, stdin := range []bool{false, true} {
				res, sent := runTOON(t, content, stdin, strings.Fields(tt.name)...)

				assert.Equal(t, 0, res.exitCode, "%s, stderr: %s", tt.name, res.stderr)
				assert.Equal(t, []string{tt.want}, sent)
			}
		}
	}
}

// cutRecords have an optional field at every end, which nothing but the end mark misses.
var cutRecords = map[string]map[string]string{
	"sets as a table": {"routine": cutRoutine + `"sets":[{"type":"warmup","reps":10},{"type":"normal","reps":8}]}]}`,
		"workout": cutWorkout + `"sets":[{"type":"warmup","reps":10},{"type":"normal","reps":8}]}]}`},
	"sets as a list": {"routine": cutRoutine + `"sets":[{"type":"warmup"},{"type":"normal","weight_kg":60,"reps":8}]}]}`,
		"workout": cutWorkout + `"sets":[{"type":"warmup"},{"type":"normal","weight_kg":60,"reps":8}]}]}`},
}

const (
	cutRoutine = `{"title":"Old","folder_id":42,` + cutExercises
	cutWorkout = `{"title":"Old","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","is_private":true,` + cutExercises

	cutExercises = `"exercises":[{"exercise_template_id":"D04AC939","notes":"Slow","sets":[]},{"exercise_template_id":"79D0BB3A","superset_id":0,`
)

// A file that was cut off is never sent, wherever the cut is. internal/cmdutil has the
// same test for a cut after every byte.
func TestCutTOONIsNotSent(t *testing.T) {
	for shape, byKind := range cutRecords {
		for kind, alone := range byKind {
			files := map[string]string{
				"alone":   asTOON(t, kind, alone),
				"wrapped": asTOON(t, kind, `{"`+kind+`":`+alone+`}`),
			}
			for name, content := range files {
				for _, write := range writes {
					t.Run(kind+" "+write.args[0]+"/"+shape+"/"+name, func(t *testing.T) {
						t.Parallel()
						args := append(append([]string{kind}, write.args...), "--title", "New")
						res, sent := runTOON(t, content, false, args...)
						require.Equal(t, 0, res.exitCode, "the whole file, stderr: %s", res.stderr)
						require.Len(t, sent, 1)

						lines := strings.SplitAfter(strings.TrimSuffix(content, "\n"), "\n")
						for n := range lines {
							res, sent := runTOON(t, strings.Join(lines[:n], ""), false, args...)

							message := refusedMessage(t, res, sent)
							if n > 0 {
								assert.Contains(t, message, "the file may be cut off", "after line %d", n)
							}
						}
					})
				}
			}
		}
	}
}

// toonFiles are all commands that take a file, each with a whole TOON file for it,
// without the end mark.
var toonFiles = []struct {
	args    []string
	content string
}{
	{[]string{"routine", "create"}, "title: Old\nexercises: []\n"},
	{[]string{"routine", "update", "x1"}, "routine:\n  title: Old\n  exercises: []\n"},
	{[]string{"workout", "create"}, "title: Old\nstart_time: 2026-12-01T09:00:00Z\nend_time: 2026-12-01T10:00:00Z\nexercises: []\n"},
	{[]string{"workout", "update", "x1"}, "workout:\n  title: Old\n  start_time: 2026-12-01T09:00:00Z\n" +
		"  end_time: 2026-12-01T10:00:00Z\n  is_private: true\n  exercises: []\n"},
	{[]string{"exercise", "create"}, "exercise:\n  title: Old\n  exercise_type: duration\n  muscle_group: chest\n  equipment_category: none\n"},
}

// An agent that adds the missing mark to a file that was cut sends it without its end. So
// the error first says what may have happened, and only then how the mark is written.
func TestTOONNeedsItsEndMark(t *testing.T) {
	for _, file := range toonFiles {
		kind := file.args[0]
		mark := "end_of: " + kind
		others := map[string]string{"routine": "workout", "workout": "exercise", "exercise": "routine"}
		tests := []struct{ name, content, want string }{
			{"none", file.content, "the file may be cut off"},
			{"cut", file.content + "end_of: " + kind[:4], "the file may be cut off"},
			{"no name", file.content + "end_of:", "the file may be cut off"},
			{"broken too", "x[2]: 1\n" + file.content, "line 1: "},
			{"indented", file.content + "  " + mark, "the file may be cut off"},
			{"not last", mark + "\n" + file.content, "the file may be cut off"},
			{"only in a text", file.content + `x: "\n` + mark + `"`, "the file may be cut off"},
			{"two files", file.content + mark + "\n" + file.content + mark, "line "},
			{"two marks", file.content + mark + "\n" + mark, "line "},
			{"other record", file.content + "end_of: " + others[kind], others[kind] + `, not a`},
		}
		for _, tt := range tests {
			t.Run(strings.Join(file.args, " ")+"/"+tt.name, func(t *testing.T) {
				res, sent := runTOON(t, tt.content, false, append(file.args, "--title", "New")...)

				message := refusedMessage(t, res, sent)
				assert.Contains(t, message, tt.want)
				assert.Contains(t, message, "nothing was sent")
				if cut := strings.Index(message, "cut off"); cut >= 0 {
					assert.Greater(t, strings.Index(message, mark), strings.Index(message, "to its end"), "the line to add comes last: %s", message)
				}
			})
		}
		t.Run(strings.Join(file.args, " ")+"/whole", func(t *testing.T) {
			for _, last := range []string{mark, mark + "\n", `end_of: "` + kind + `"`} {
				res, sent := runTOON(t, file.content+last, false, file.args...)

				assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
				require.Len(t, sent, 1)
				assert.NotContains(t, sent[0], "end_of")
			}
		})
	}
}

// The checks of a file hold for TOON too, and no error shows a name from the Go code.
func TestTOONIsChecked(t *testing.T) {
	const start = "title: Old\nstart_time: 2026-12-01T09:00:00Z\nend_time: 2026-12-01T10:00:00Z\nis_private: true\n"
	const exercise = "exercises[1]:\n  - exercise_template_id: D04AC939\n"
	tests := []struct{ kind, name, content, want string }{
		{"routine", "title is a number", "title: 100\nexercises: []", `"title" is a number, but has to be text: put it in double quotes, such as "100"`},
		{"routine", "title is a number, wrapped", "routine:\n  title: 100\n  exercises: []",
			`"title" in "routine" is a number, but has to be text: put it in double quotes, such as "100"`},
		{"routine", "ID made of digits", "title: Old\nexercises[1]:\n  - exercise_template_id: 12345678\n    sets: []",
			`"exercise_template_id" in item 1 of "exercises" is a number, but has to be text: put it in double quotes, such as "100"`},
		{"routine", "ID like 1E5", "title: Old\nexercises[1]:\n  - exercise_template_id: 1E5\n    sets: []", `put it in double quotes, such as "100"`},
		{"routine", "weight in quotes", "title: Old\n" + exercise + "    sets[2]{type,weight_kg}:\n      normal,60\n      normal,\"60\"",
			`"weight_kg" in item 2 of "sets" in item 1 of "exercises" is text, but has to be a number`},
		{"routine", "decimal reps", "title: Old\n" + exercise + "    sets[1]{type,reps}:\n      normal,8.5", `"reps" in item 1 of "sets"`},
		{"routine", "row missing", "title: Old\n" + exercise + "    sets[2]{type,reps}:\n      normal,8", "line 4: "},
		{"routine", "folder_id beyond 2^53", "title: Old\nfolder_id: 9007199254740992\nexercises: []", `"folder_id" is a number beyond 9007199254740991`},
		{"routine", "folder_id beyond 2^53, negative", "title: Old\nfolder_id: -9007199254740993\nexercises: []", `use JSON`},
		{"routine", "notes on two lines", "title: Old\nnotes: First\nSecond set: slow\nexercises: []", `"Second set" is not the name of a field`},
		{"routine", "notes with an escape but no quotes", "title: Old\nnotes: First\\nSecond\nexercises: []", `line 2: `},
		{"routine", "notes with a quote after a comma", "title: Old\nnotes: Slow, \"down\\nup\"\nexercises: []", `line 2: `},
		{"routine", "no exercises", "title: Old", `the routine has no "exercises"`},
		{"routine", "exercises null", "title: Old\nexercises: null", `the routine has no "exercises"`},
		{"routine", "no sets", "title: Old\n" + strings.TrimSuffix(exercise, "\n"), `exercise 1 has no "sets"`},
		{"routine", "set without type", "title: Old\n" + exercise + "    sets[1]{reps}:\n      8", `set 1 of exercise 1 has no "type"`},
		{"routine", "a workout", start + "exercises: []", `"start_time"`},
		{"routine", "a workout, wrapped", "workout:\n  title: Old\n  exercises: []", "the file holds a workout, not a routine"},
		{"routine", "a list", "routine[1]{title}:\n  Old", `"routine" in the file holds a list, not a routine`},
		{"routine", "only the mark", "", `the file has no "routine" key`},
		{"routine", "broken JSON", "\"title\": \"Old\",\n\"exercises\": []", "line 1: "},

		{"workout", "a routine", "title: Old\nfolder_id: null\nexercises: []", `"folder_id"`},
		{"workout", "a routine without a folder", "title: Old\nexercises: []", `no "start_time"`},
		{"workout", "a routine, wrapped", "routine:\n  title: Old\n  exercises: []", "the file holds a routine, not a workout"},
		{"workout", "description is true", start + "description: true\nexercises: []", `"description" is true or false, but has to be text`},
		{"workout", "is_private in quotes", strings.Replace(start, "true", `"true"`, 1) + "exercises: []", `"is_private" is text, but has to be true or false`},

		{"exercise", "alone", "title: Old\nexercise_type: duration", `the file has no "exercise" key`},
		{"exercise", "title is a number", "exercise:\n  title: 21", `"title" in "exercise" is a number, but has to be text: put it in double quotes, such as "100"`},
	}
	for _, tt := range tests {
		commands := [][]string{{"create"}}
		if tt.kind != "exercise" {
			commands = append(commands, []string{"update", "x1"})
		}
		for _, command := range commands {
			t.Run(tt.kind+" "+command[0]+"/"+tt.name, func(t *testing.T) {
				res, sent := runTOON(t, tt.content+"\nend_of: "+tt.kind, false, append([]string{tt.kind}, append(command, "--title", "New")...)...)

				message := refusedMessage(t, res, sent)
				assert.Contains(t, message, tt.want)
				assert.Contains(t, message, "nothing was sent")
				assert.NotRegexp(t, `Go (value|struct)|api\.|cut off`, message)
			})
		}
	}
}

// A hevycli that reads TOON reads JSON as before, and gives the same errors for it.
func TestJSONIsReadTheSameWithTOON(t *testing.T) {
	timestamp := regexp.MustCompile(`"timestamp": "[^"]*"`)
	for _, write := range fileWrites {
		files := []string{write.content, "\r\n\t " + write.content, "\ufeff" + write.content, strings.TrimSuffix(write.content, "}"), `{}`, `{`, `{"title":5}`,
			``, " \n", `[]`, `[1]`, `"x"`, `-1`, `true`, `null`, `{"` + write.args[0] + `":[]}`, `{"` + write.args[0] + `":{"title":5}}`}
		for _, content := range files {
			t.Run(strings.Join(write.args, " ")+"/"+content, func(t *testing.T) {
				before, want := runWithStdin(t, content, append(write.args, "--file", "-", "-o", "json")...)

				res, sent := runTOON(t, content, true, write.args...)

				before.stderr = timestamp.ReplaceAllString(before.stderr, "")
				res.stderr = timestamp.ReplaceAllString(res.stderr, "")
				assert.Equal(t, before, res)
				assert.Equal(t, want, sent)
			})
		}
	}
}

// Switched off means refused, until the last pull request of increment 3: a release from
// main must not read a TOON file, whatever the user sets, and says nothing about TOON.
func TestTOONIsSwitchedOff(t *testing.T) {
	for _, file := range toonFiles {
		t.Run(strings.Join(file.args, " "), func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, `{}`))
			c := newCLI(t, server.URL)
			c.env = []string{"HEVYCLI_READ_TOON=1", "HEVYCLI_READTOON=true", "HEVYCLI_TOON=1", "HEVYCLI_TOON_ON=1"}
			path := filepath.Join(t.TempDir(), "record.toon")
			content := file.content + "end_of: " + file.args[0] + "\n"
			require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
			c.stdin = content

			for _, from := range []string{path, "-"} {
				res := c.start(append(file.args, "--file", from, "--title", "New", "-o", "json")...)

				message := refusedMessage(t, res, server.requestKeys())
				assert.Contains(t, message, "failed to parse JSON: line 1: invalid character")
				assert.NotContains(t, message, "end_of")
			}

			help := c.start(file.args[0], file.args[1], "--help")
			require.Zero(t, help.exitCode, help.stderr)
			assert.NotRegexp(t, `(?i)toon|end_of`, help.stdout)
		})
	}
}

// Only tests turn the switch on.
func TestNoProgramCodeTurnsTOONOn(t *testing.T) {
	on := regexp.MustCompile(`\bOn( bool)?( *,[^=\n]*)? *:?=[^=]|&(toon\.)?On\b`)
	declared := 0
	err := filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && path != ".." && strings.HasPrefix(entry.Name(), ".") {
			return filepath.SkipDir
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		declared += strings.Count(string(source), "var On bool\n")
		assert.False(t, on.Match(source), "%s turns it on", path)
		return nil
	})

	require.NoError(t, err)
	assert.Equal(t, 1, declared, "the switch is declared once, without a value")
}
