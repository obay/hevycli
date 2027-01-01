package cmd

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/toon"
)

// The data of the fake server for the runs below, with what a text format gets wrong.
var (
	axiWorkout  = fullRecords[1].reply
	axiRoutine  = strings.TrimSuffix(strings.TrimPrefix(fullRecords[0].reply, `{"routine":`), "}")
	axiExercise = `{"id":"05293BCA","title":"Bench: \"Press\", 5\" bar","type":"weight_reps","primary_muscle_group":"chest",` +
		`"secondary_muscle_groups":["triceps","12"],"equipment":"barbell","is_custom":true}`
	axiFolder = `{"id":9007199254740991,"title":"true","index":0,"created_at":"2026-12-01T09:00:00Z","updated_at":"2026-12-02T09:00:00Z"}`
)

func axiPage(list string, items ...string) string {
	return `{"page":1,"page_count":1,"` + list + `":[` + strings.Join(items, ",") + `]}`
}

// axiRun is one run of a command: its arguments, and what the fake server answers.
type axiRun struct {
	name, args string
	status     int
	reply      string
}

// axiRuns has every command but help and completion, with a result, an empty result where
// there can be one, and an error.
var axiRuns = map[string][]axiRun{
	"workout list": {
		{"result", "", 200, axiPage("workouts", axiWorkout, `{"id":"w2","title":"","exercises":[]}`)},
		{"empty", "", 200, axiPage("workouts")},
		{"empty in a date range", "--since 2030-01-01", 200, axiPage("workouts", axiWorkout)},
		{"error", "", 403, `{"error":"some-limit: \"5\"","message":"First, line\nSecond: line"}`},
		{"refused value", "--limit 0", 200, ``},
	},
	"workout get": {
		{"result", "x1", 200, axiWorkout},
		{"error", "x1", 404, `{"error":"Workout not found"}`},
		{"no argument", "", 200, ``},
	},
	"workout count": {
		{"result", "", 200, `{"workout_count":42}`},
		{"empty", "", 200, `{"workout_count":0}`},
		{"error", "", 429, `{}`},
	},
	"workout events": {
		{"result", "--page 1", 200, axiPage("events", `{"type":"updated","workout":`+axiWorkout+`}`, `{"type":"deleted","id":"123","deleted_at":"2026-12-03T09:00:00Z"}`)},
		{"all", "--all", 200, axiPage("events", `{"type":"updated","workout":`+axiWorkout+`}`, `{"type":"deleted","id":"123","deleted_at":"2026-12-03T09:00:00Z"}`)},
		{"empty", "--page 1", 200, axiPage("events")},
		{"error", "--page 1", 500, `oops`},
	},
	"workout create": {
		{"result", "--file FILE", 200, axiWorkout},
		{"error", "--file FILE", 400, `{"error":"bad \"title\""}`},
		{"no file", "", 200, ``},
	},
	"workout update": {
		{"result", "x1 --file FILE", 200, axiWorkout},
		{"error", "x1 --file FILE", 500, ``},
	},
	"routine list": {
		{"result", "", 200, axiPage("routines", axiRoutine, `{"id":"r2","title":"Rest","folder_id":null,"exercises":[]}`)},
		{"empty", "", 200, axiPage("routines")},
		{"error", "", 401, `{}`},
	},
	"routine get": {
		{"result", "x1", 200, fullRecords[0].reply},
		{"error", "x1", 404, `{}`},
	},
	"routine create": {
		{"result", "--file FILE", 200, fullRecords[0].reply},
		{"error", "--file FILE", 403, `{"error":"routine-limit-exceeded"}`},
	},
	"routine update": {
		{"result", "x1 --file FILE", 200, fullRecords[0].reply},
		{"error", "x1 --file FILE", 404, `{}`},
	},
	"exercise list": {
		{"result", "", 200, axiPage("exercise_templates", axiExercise, `{"id":"1","title":"Plank","is_custom":false}`)},
		{"empty", "", 200, axiPage("exercise_templates")},
		{"error", "", 200, `<html>`},
	},
	"exercise get": {
		{"result", "05293BCA", 200, axiExercise},
		{"error", "05293BCA", 404, `{}`},
	},
	"exercise search": {
		{"result", "bench", 200, axiPage("exercise_templates", axiExercise)},
		{"empty", "no-such-thing", 200, axiPage("exercise_templates", axiExercise)},
		{"error", "bench", 500, `{}`},
	},
	"exercise create": {
		{"result", "--file FILE", 200, `{"id":123}`},
		{"error", "--file FILE", 400, `{"error":"no"}`},
	},
	"folder list": {
		{"result", "", 200, axiPage("routine_folders", axiFolder)},
		{"empty", "", 200, axiPage("routine_folders")},
		{"error", "", 500, `{}`},
	},
	"folder get": {
		{"result", "7", 200, axiFolder},
		{"error", "7", 404, `{}`},
		{"refused value", "seven", 200, ``},
	},
	"folder create": {
		{"result", "Push", 200, axiFolder},
		{"error", "Push", 400, `{"error":"no"}`},
	},
	"stats summary": {
		{"result", "--period all", 200, axiPage("workouts", axiWorkout)},
		{"empty", "", 200, axiPage("workouts")},
		{"error", "", 500, `{}`},
	},
	"stats progress": {
		{"result", "squat --period all", 200, axiPage("workouts", axiWorkout)},
		{"no match", "no-such-thing", 200, axiPage("workouts", axiWorkout)},
		{"error", "squat", 429, `{}`},
	},
	"stats records": {
		{"result", "", 200, axiPage("workouts", axiWorkout)},
		{"empty", "", 200, axiPage("workouts")},
		{"error", "", 500, `{}`},
	},
	"config show": {
		{"result", "", 200, ``},
		{"error", "--config /no/such/file.yaml", 200, ``},
	},
	"config set": {
		{"result", "units imperial", 200, ``},
		{"checked key", "api-key new-key", 200, axiPage("workouts")},
		{"unchecked key", "api-key new-key --validate=false", 200, ``},
		{"refused key", "api-key new-key", 401, `{}`},
		{"error", "units stones", 200, ``},
	},
	"config init":          {{"error", "", 200, ``}}, // these four were removed, and say so
	"exercise interactive": {{"error", "", 200, ``}},
	"routine builder":      {{"error", "", 200, ``}},
	"workout start":        {{"error", "", 200, ``}},
	"version": {
		{"result", "", 200, ``},
		{"error", "--bogus", 200, ``},
	},
}

var (
	jsonTimestamp = regexp.MustCompile(`"timestamp": *"[^"]+"`)
	axiTimestamp  = regexp.MustCompile(`(?m)^  timestamp: "[^"]+"$`)
)

// withTOON returns a hevycli that uses TOON, against a server that answers as run says.
func (run axiRun) withTOON(t *testing.T) *cli {
	t.Helper()
	c := newCLI(t, newFakeAPI(t, respond(run.status, run.reply)).URL)
	c.env = []string{cliTOONEnv + "=1"}
	return c
}

// arguments returns what follows hevycli for the command, with a file where it needs one.
func (run axiRun) arguments(t *testing.T, command string) []string {
	t.Helper()
	args := append(strings.Fields(command), strings.Fields(run.args)...)
	for i, arg := range args {
		if arg != "FILE" {
			continue
		}
		for _, write := range fileWrites {
			if write.args[0] == args[0] && write.args[1] == args[1] {
				args[i] = inputFile(t, write.content)
			}
		}
	}
	return args
}

// allCommands returns the paths of all commands below parent, except the groups, help and
// completion: what these print is help or a shell script, the same in every format.
func allCommands(parent *cobra.Command) []string {
	var paths []string
	for _, c := range parent.Commands() {
		path := strings.TrimPrefix(c.CommandPath(), "hevycli ")
		switch {
		case c.HasSubCommands():
			paths = append(paths, allCommands(c)...)
		case path != "help" && path != "completion":
			paths = append(paths, path)
		}
	}
	return paths
}

// Every command prints in axi the value that it prints as JSON: the same fields, in the
// same order, with the same values, and exits with the same code. A result and an error
// are on stdout, with nothing else.
func TestAXIHasWhatJSONHas(t *testing.T) {
	commands := allCommands(rootCmd)
	require.Greater(t, len(commands), 25)
	for command := range axiRuns {
		assert.Contains(t, commands, command, "a case for a command that does not exist")
	}
	for _, command := range commands {
		runs := axiRuns[command]
		names := map[string]bool{}
		for _, run := range runs {
			names[run.name] = true
			t.Run(command+"/"+run.name, func(t *testing.T) {
				t.Parallel()
				c := run.withTOON(t)
				args := run.arguments(t, command)

				want := c.start(append(args, "-o", "json")...)
				got := c.start(append(args, "-o", "axi")...)

				assert.Equal(t, want.exitCode, got.exitCode)
				if run.name == "result" {
					assert.Zero(t, want.exitCode, want.stderr)
				}
				assert.Empty(t, got.stderr)
				value := want.stdout
				if want.exitCode != 0 {
					assert.Empty(t, want.stdout)
					value = jsonTimestamp.ReplaceAllString(want.stderr, `"timestamp":"now"`)
					assert.Len(t, axiTimestamp.FindAllString(got.stdout, -1), 1)
					got.stdout = axiTimestamp.ReplaceAllString(got.stdout, "  timestamp: now")
				} else {
					assert.Empty(t, want.stderr)
				}
				mark := ""
				if strings.HasSuffix(command, " get") && want.exitCode == 0 && (args[0] == "workout" || args[0] == "routine") {
					mark = "end_of: " + args[0] + "\n"
				}

				value = strings.ReplaceAll(value, `-o json"`, `-o axi"`) // the next commands

				// The text shows the order, which reading it back loses.
				text, err := toon.FromJSON([]byte(value))
				require.NoError(t, err, value)
				assert.Equal(t, string(text)+"\n"+mark, got.stdout)
				back, err := toon.ToJSON([]byte(strings.TrimSuffix(got.stdout, mark)))
				require.NoError(t, err, got.stdout)
				assert.JSONEq(t, value, string(back))
			})
		}
		found, _, err := rootCmd.Find(strings.Fields(command))
		require.NoError(t, err)
		assert.True(t, names["result"] || found.Short == "Removed", "%s has no run with a result", command)
		assert.True(t, names["error"], "%s has no run with an error", command)
	}
}

// Written by hand, not by the library.
func TestAXIText(t *testing.T) {
	const (
		set      = `{"index":0,"type":"warmup","weight_kg":60,"reps":10},{"index":1,"type":"normal","weight_kg":102.5,"reps":8}`
		exercise = `{"index":0,"title":"Squat","notes":"Slow\nThen: fast","exercise_template_id":"12345678","sets":[` + set + `]}`
		workout  = `{"id":"w1","title":"Push Day","start_time":"2026-12-17T10:00:00Z","end_time":"2026-12-17T11:15:00Z","exercises":[` + exercise + `]}`
	)
	const exerciseText = `exercises[1]:
  - index: 0
    title: Squat
    notes: "Slow\nThen: fast"
    exercise_template_id: "12345678"
    sets[2]{index,type,weight_kg,reps}:
      0,warmup,60,10
      1,normal,102.5,8
`
	tests := []struct {
		args   string
		status int
		reply  string
		want   string
	}{
		{"routine get r1", 200, `{"routine":{"id":"r1","title":"100","folder_id":42,"exercises":[` + exercise + `]}}`,
			"id: r1\ntitle: \"100\"\nfolder_id: 42\n" + exerciseText + "end_of: routine\n"},
		{"workout get w1", 200, workout,
			"id: w1\ntitle: Push Day\nstart_time: \"2026-12-17T10:00:00Z\"\nend_time: \"2026-12-17T11:15:00Z\"\n" + exerciseText + "end_of: workout\n"},
		{"workout list", 200, axiPage("workouts"), "count: 0\nworkouts: []\nhelp[1]: hevycli workout create --file <workout.json> -o axi\n"},
		{"workout count", 200, `{"workout_count":42}`, "workout_count: 42\n"},
		{"folder list", 200, axiPage("routine_folders", `{"id":7,"title":"Push, Pull","index":0}`, `{"id":8,"title":"Legs","index":1}`),
			"count: 2\nroutine_folders[2]{id,title,index}:\n  7,\"Push, Pull\",0\n  8,Legs,1\nhelp[1]: hevycli routine list --folder <folder-id> -o axi\n"},
		{"workout get abc", 404, `{}`,
			"error:\n  code: NOT_FOUND\n  message: \"failed to fetch workout: Resource not found\"\n  status: 404\n  timestamp: now\nhelp[1]: hevycli workout list -o axi\n"},
		{"config set units metric", 200, ``, "set: units\n"},
		{"config set api-key new", 200, axiPage("workouts"), "set: api-key\nvalidated: true\n"},
		{"version", 200, ``, "version: dev\ncommit: none\nbuilt: unknown\n"},
		{"--version", 200, ``, "version: dev\ncommit: none\nbuilt: unknown\n"},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			c := axiRun{status: tt.status, reply: tt.reply}.withTOON(t)

			res := c.start(append(strings.Fields(tt.args), "-o", "axi")...)

			assert.Empty(t, res.stderr)
			assert.Equal(t, tt.want, axiTimestamp.ReplaceAllString(res.stdout, "  timestamp: now"))
		})
	}
}

// What get prints is edited and sent back. In axi it is a whole file as it is, and Hevy
// receives the same as from JSON.
func TestAXIFromGetIsSentBack(t *testing.T) {
	for _, full := range fullRecords {
		var sent [][]string
		for _, format := range []string{"json", "axi"} {
			got := axiRun{status: http.StatusOK, reply: full.reply}.withTOON(t).start(full.kind, "get", "x1", "-o", format)
			require.Equal(t, 0, got.exitCode, got.stdout+got.stderr)
			edited := got.stdout
			for _, notes := range []string{`"notes": "true\n-5",`, `    notes: "true\n-5"` + "\n"} { // not together with pinned_notes
				edited = strings.Replace(edited, notes, "", 1)
			}
			if full.kind == "workout" { // get cannot print it, and update needs it
				edited = strings.Replace(edited, `"title": "100",`, `"title": "100", "is_private": true,`, 1)
				edited = strings.Replace(edited, "title: \"100\"\n", "title: \"100\"\nis_private: true\n", 1)
			}

			res, bodies := runTOON(t, edited, true, full.kind, "update", "x1", "--title", "Edited")

			require.Equal(t, 0, res.exitCode, res.stderr)
			require.Len(t, bodies, 1)
			assert.Contains(t, bodies[0], `"title":"Edited"`)
			sent = append(sent, bodies)
		}
		assert.Equal(t, sent[0], sent[1])
	}
}

// A mistake in the command line is found before the command starts, and is still in axi,
// wherever the command line asks for it.
func TestEarlyErrorsAreAXI(t *testing.T) {
	for _, args := range []string{
		"workout get -o axi", "workout list --bogus -o axi", "workout list -o axi --bogus", "bogus -o axi",
		"workout list --limit abc --output=axi", "completion bash zsh -o axi", "config bogus -oaxi",
	} {
		t.Run(args, func(t *testing.T) {
			res := axiRun{status: 200}.withTOON(t).start(strings.Fields(args)...)

			assert.Equal(t, 1, res.exitCode)
			assert.Empty(t, res.stderr)
			assert.True(t, strings.HasPrefix(res.stdout, "error:\n  code: INVALID_INPUT\n  message: "), "stdout: %s", res.stdout)
		})
	}
}

// An agent sets its format once. The flag wins over the variable, and that over the file.
func TestAXIIsSelectedOnce(t *testing.T) {
	const axi, human = "workout_count: 42\n", "Total workouts: 42\n"
	const asJSON = "{\n  \"workout_count\": 42\n}\n"
	count := axiRun{status: http.StatusOK, reply: `{"workout_count":42}`}

	c := count.withTOON(t)
	assert.Equal(t, human, c.start("workout", "count").stdout, "the default is for people")

	res := c.start("config", "set", "default-output", "axi")
	require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	assert.Equal(t, axi, c.start("workout", "count").stdout, "file")
	assert.Equal(t, "set: units\n", c.start("config", "set", "units", "metric").stdout, "file, config set")
	assert.Equal(t, "", c.start("workout", "count", "--bogus").stderr, "file, early error")

	c.env = append(c.env, "HEVYCLI_OUTPUT_FORMAT=json")
	assert.Equal(t, asJSON, c.start("workout", "count").stdout, "the variable wins over the file")
	assert.Equal(t, axi, c.start("workout", "count", "-o", "axi").stdout, "the flag wins over the variable")

	c = count.withTOON(t)
	c.env = append(c.env, "HEVYCLI_OUTPUT_FORMAT=axi")
	assert.Equal(t, axi, c.start("workout", "count").stdout, "variable")
	assert.Equal(t, "set: units\n", c.start("config", "set", "units", "metric").stdout, "variable, config set")
	assert.Equal(t, "", c.start("workout", "count", "--bogus").stderr, "variable, early error")
	assert.Equal(t, human, c.start("workout", "count", "-o", "table").stdout, "the flag wins")
}

// TOON cannot hold a whole number beyond 2^53 - 1. A read says which format can. After a
// write, the record is saved: whoever sends it again has it twice.
func TestAXIRefusesLargeWholeNumbers(t *testing.T) {
	const (
		folder  = `{"id":7,"title":"Push","index":9007199254740992}`
		routine = `{"id":"r1","title":"Old","folder_id":9007199254740993,"exercises":[]}`
		workout = `{"id":"w1","title":"Old","start_time":"2026-12-17T10:00:00Z","end_time":"2026-12-17T11:15:00Z",` +
			`"exercises":[{"index":0,"title":"Squat","exercise_template_id":"A","superset_id":9007199254740993,"sets":[]}]}`
	)
	tests := []struct{ command, args, reply, field, readBack string }{
		{"folder get", "7", folder, `"index"`, ""},
		{"folder list", "", axiPage("routine_folders", folder), `"index" in item 1 of "routine_folders"`, ""},
		{"routine get", "r1", `{"routine":` + routine + `}`, `"folder_id"`, ""},
		{"folder create", "Push", folder, `"index"`, "hevycli folder get 7 -o json"},
		{"routine create", "--file FILE", `{"routine":` + routine + `}`, `"folder_id"`, "hevycli routine get r1 -o json"},
		{"routine update", "r1 --file FILE", `{"routine":` + routine + `}`, `"folder_id"`, "hevycli routine get r1 -o json"},
		{"workout create", "--file FILE", workout, `"superset_id" in item 1 of "exercises"`, "hevycli workout get w1 -o json"},
		{"workout update", "w1 --file FILE", workout, `"superset_id" in item 1 of "exercises"`, "hevycli workout get w1 -o json"},
	}
	for _, tt := range tests {
		t.Run(tt.command, func(t *testing.T) {
			run := axiRun{args: tt.args, status: http.StatusOK, reply: tt.reply}
			c := run.withTOON(t)

			res := c.start(append(run.arguments(t, tt.command), "-o", "axi")...)

			assert.Equal(t, 1, res.exitCode)
			assert.Empty(t, res.stderr)
			back, err := toon.ToJSON([]byte(res.stdout))
			require.NoError(t, err, "only the error is printed: %s", res.stdout)
			var got struct{ Error struct{ Message string } }
			require.NoError(t, json.Unmarshal(back, &got))
			assert.Contains(t, got.Error.Message, tt.field+" is a number beyond 9007199254740991")
			assert.Contains(t, got.Error.Message, "-o json")
			assert.Equal(t, tt.readBack != "", strings.Contains(got.Error.Message, "was saved"), got.Error.Message)
			if tt.readBack != "" {
				assert.Contains(t, got.Error.Message, "do not send it again")
				assert.Contains(t, got.Error.Message, tt.readBack)
			}
		})
	}
}

// Switched off means refused, as an unknown value, until the last pull request of
// increment 3. A release from main must not print TOON, whatever the user sets.
func TestAXIIsSwitchedOff(t *testing.T) {
	const flagError = `Error: invalid argument "axi" for "-o, --output" flag: must be json, table or plain` + "\n"
	newRun := func(t *testing.T) *cli {
		c := newCLI(t, newFakeAPI(t, respond(http.StatusOK, `{"workout_count":42}`)).URL)
		c.env = []string{"HEVYCLI_TOON=1", "HEVYCLI_TOON_ON=1", "HEVYCLI_AXI=1"}
		return c
	}

	t.Run("flag", func(t *testing.T) {
		for _, command := range append(allCommands(rootCmd), "completion", "bogus", "--version") {
			res := newRun(t).start(append(strings.Fields(command), "-o", "axi")...)

			assert.Equal(t, 1, res.exitCode, command)
			assert.Empty(t, res.stdout, command)
			if command == "bogus" { // cobra looks for the command first
				assert.True(t, strings.HasPrefix(res.stderr, `Error: unknown command "bogus"`), res.stderr)
				continue
			}
			assert.Equal(t, flagError, res.errorText(), command)
		}
	})

	for _, name := range []string{"HEVYCLI_OUTPUT_FORMAT", "HEVYCLI_DISPLAY_OUTPUT_FORMAT", "file"} {
		t.Run(name, func(t *testing.T) {
			c := newRun(t)
			source := name
			if name == "file" {
				setFileFormat(t, c, "axi")
				source = c.defaultConfig()
			} else {
				c.env = append(c.env, name+"=axi")
			}

			res := c.start("workout", "count")
			assert.Equal(t, 1, res.exitCode)
			assert.Empty(t, res.stdout)
			assert.Equal(t, `Error: invalid output format "axi" in `+source+": must be json, table or plain\n", res.errorText())

			for args, want := range map[string]string{
				"workout get":             "Error: missing required argument: <workout-id>\n",
				"workout list --bogus":    "Error: unknown flag: --bogus\n",
				"config set units stones": "Error: invalid units: stones (must be metric or imperial)\n",
			} {
				res := c.start(strings.Fields(args)...)
				assert.Equal(t, 1, res.exitCode, args)
				assert.Empty(t, res.stdout, args)
				assert.Equal(t, want, res.errorText(), args)
			}
			for args, want := range map[string]string{
				"version":                 "hevycli dev\n",
				"--version":               "hevycli dev\n",
				"config set units metric": "Set units successfully\n",
			} {
				res := c.start(strings.Fields(args)...)
				assert.Equal(t, cliResult{stdout: want}, res, args)
			}
		})
	}

	t.Run("config set", func(t *testing.T) {
		res := newRun(t).start("config", "set", "default-output", "axi")

		assert.Equal(t, 1, res.exitCode)
		assert.Empty(t, res.stdout)
		assert.Equal(t, "Error: invalid output format: axi (must be json, table, or plain)\n", res.errorText())
	})

	// What these print as JSON is new, and comes with axi.
	t.Run("text with -o json", func(t *testing.T) {
		for args, want := range map[string]string{
			"version": "hevycli dev\n", "--version": "hevycli dev\n", "config set units metric": "Set units successfully\n",
			"version --verbose": "hevycli dev\n  commit: none\n  built:  unknown\n",
		} {
			assert.Equal(t, cliResult{stdout: want}, newRun(t).start(append(strings.Fields(args), "-o", "json")...), args)
		}
	})

	t.Run("help", func(t *testing.T) {
		for _, command := range append(allCommands(rootCmd), "", "workout", "routine", "exercise", "folder", "stats", "config", "completion") {
			res := newRun(t).start(append(strings.Fields(command), "--help")...)

			require.Equal(t, 0, res.exitCode, command)
			assert.NotRegexp(t, `(?i)toon|\baxi\b|end_of`, res.stdout, command)
		}
		assert.NotRegexp(t, `(?i)toon|\baxi\b|end_of`, newRun(t).start("--json-help").stdout)
	})
}
