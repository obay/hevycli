package cmd

import (
	"encoding/json"
	"net/http"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// helpOf returns the help list of a result or an error in JSON.
func helpOf(t *testing.T, text string) []string {
	t.Helper()
	var got struct{ Help []string }
	require.NoError(t, json.Unmarshal([]byte(text), &got), text)
	return got.Help
}

// nextLines returns the commands below Next: at the end of the view for people.
func nextLines(text string) []string {
	_, lines, found := strings.Cut(text, "\nNext:\n")
	if !found {
		return nil
	}
	var steps []string
	for _, line := range strings.Split(strings.TrimSuffix(lines, "\n"), "\n") {
		steps = append(steps, strings.TrimPrefix(line, "  "))
	}
	return steps
}

func pageOf(page, count string, list string, items ...string) string {
	return `{"page":` + page + `,"page_count":` + count + `,"` + list + `":[` + strings.Join(items, ",") + `]}`
}

// The commands that a list, a create or an error ends with.
func TestNextSteps(t *testing.T) {
	const noKey = "--config NOKEY"
	deleted := `{"type":"deleted","id":"123","deleted_at":"2026-12-03T09:00:00Z"}`
	updated := `{"type":"updated","workout":` + axiWorkout + `}`
	tests := []struct {
		args   string
		status int
		reply  string
		want   []string
	}{
		// Lists
		{"workout list", 200, pageOf("1", "3", "workouts", axiWorkout), []string{"hevycli workout get <workout-id>", "hevycli workout list --page 2"}},
		{"workout list --page 2 --limit 5", 200, pageOf("2", "3", "workouts", axiWorkout), []string{"hevycli workout get <workout-id>", "hevycli workout list --limit 5 --page 3"}},
		{"workout list --page 3", 200, pageOf("3", "3", "workouts", axiWorkout), []string{"hevycli workout get <workout-id>"}},
		{"workout list --all", 200, axiPage("workouts", axiWorkout), []string{"hevycli workout get <workout-id>"}},
		{"workout list", 200, pageOf("1", "0", "workouts"), []string{"hevycli workout create --file <workout.json>"}},
		{"workout list --page 9", 200, pageOf("9", "3", "workouts"), []string{"hevycli workout list"}},
		{"workout list --since 2030-01-01", 200, axiPage("workouts", axiWorkout), []string{"hevycli workout list"}},
		{"workout events --page 1 --type updated", 200, pageOf("1", "2", "events", updated), []string{"hevycli workout get <workout-id>", "hevycli workout events --type updated --page 2"}},
		{"workout events --page 1", 200, axiPage("events", deleted), []string{"hevycli workout list"}},
		{"workout events --all", 200, axiPage("events"), []string{"hevycli workout list"}},
		{"routine list", 200, pageOf("1", "2", "routines", axiRoutine), []string{"hevycli routine get <routine-id>", "hevycli routine list --page 2"}},
		{"routine list", 200, axiPage("routines"), []string{"hevycli routine create --file <routine.json>"}},
		{"routine list --folder 99", 200, axiPage("routines", axiRoutine), []string{"hevycli routine list", "hevycli folder list"}},
		{"exercise list", 200, pageOf("1", "2", "exercise_templates", axiExercise), []string{"hevycli exercise search <query>", "hevycli exercise get <exercise-id>", "hevycli exercise list --page 2"}},
		{"exercise list --custom", 200, axiPage("exercise_templates"), []string{"hevycli exercise search <query>"}},
		{"exercise search bench", 200, axiPage("exercise_templates", axiExercise), []string{"hevycli exercise get <exercise-id>"}},
		{"exercise search bench --limit 1 --muscle chest --custom", 200, pageOf("1", "2", "exercise_templates", axiExercise),
			[]string{"hevycli exercise get <exercise-id>", "hevycli exercise search bench --muscle chest --custom --limit 2"}},
		{"exercise search bench --limit 1", 200, axiPage("exercise_templates", axiExercise), []string{"hevycli exercise get <exercise-id>"}},
		{"exercise search bench --equipment plate", 200, axiPage("exercise_templates", axiExercise), []string{"hevycli exercise search bench"}},
		{"exercise search plank", 200, axiPage("exercise_templates", axiExercise), []string{"hevycli exercise search <query>", "hevycli exercise create --help"}},
		{"folder list", 200, axiPage("routine_folders", axiFolder), []string{"hevycli routine list --folder <folder-id>"}},
		{"folder list", 200, axiPage("routine_folders"), []string{"hevycli folder create <title>"}},

		// Creates
		{"workout create --file FILE", 200, axiWorkout, []string{"hevycli workout get x1"}},
		{"routine create --file FILE", 200, fullRecords[0].reply, []string{"hevycli routine get x1", "hevycli routine update x1 --file <routine.json>"}},
		{"exercise create --file FILE", 200, `{"id":123}`, []string{"hevycli exercise list --custom"}},
		{"folder create Push", 200, `{"id":7,"title":"Push","index":0}`, []string{"hevycli routine create --folder 7 --file <routine.json>"}},

		// Errors
		{"workout get x1", 404, `{}`, []string{"hevycli workout list"}},
		{"routine update x1 --file FILE", 404, `{}`, []string{"hevycli routine list"}},
		{"exercise get x1", 404, `{}`, []string{"hevycli exercise search <query>"}},
		{"folder get 7", 404, `{}`, []string{"hevycli folder list"}},
		{"routine create --folder 7 --file FILE", 404, `{}`, []string{"hevycli folder list"}},
		{"workout count", 404, `{}`, []string{"hevycli config show"}},
		{"workout list", 401, `{}`, []string{"hevycli config set api-key <key>"}},
		{"workout list " + noKey, 200, ``, []string{"hevycli config set api-key <key> --config NOKEY"}},
		{"config set api-key SECRET", 401, `{}`, []string{"hevycli config set api-key <key>"}},
		{"config set api-key SECRET", 500, `{}`, []string{"hevycli config set api-key <key>"}},
		{"workout list", 403, `{}`, []string{"hevycli config show"}},
		{"routine create --file FILE", 403, `{"message":"limit"}`, []string{"hevycli routine list"}},
		{"workout list --page 2", 429, `{}`, []string{"hevycli workout list --page 2"}},
		{"stats progress squat --period year", 500, `{}`, []string{"hevycli stats progress squat --period year"}},
		{"stats progress plank", 200, axiPage("workouts", axiWorkout), []string{"hevycli stats records --limit 100", "hevycli exercise search plank"}},
		{"workout create --file FILE", 500, `{}`, []string{"hevycli workout list --all"}},
		{"workout update x1 --file FILE", 500, `{}`, []string{"hevycli workout get x1"}},
		{"exercise create --file FILE", 500, `{}`, []string{"hevycli exercise list --custom"}},
		{"folder create Push", 500, `{}`, []string{"hevycli folder list --all"}},
		{"routine create --file FILE", 400, `{}`, []string{"hevycli routine create --help"}},
		{"routine create --file FILE", 429, `{}`, []string{"hevycli routine create --file FILE"}},
		{"workout get", 200, ``, []string{"hevycli workout get --help"}},
		{"workout list --limit 0", 200, ``, []string{"hevycli workout list --help"}},
		{"workout list --bogus", 200, ``, []string{"hevycli workout list --help"}},
		{"workout bogus", 200, ``, []string{"hevycli workout --help"}},
		{"bogus", 200, ``, []string{"hevycli --help"}},
		{"workout start", 200, ``, []string{"hevycli workout --help"}},
		{"config set units stones", 200, ``, []string{"hevycli config set --help"}},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			t.Parallel()
			run := axiRun{args: tt.args, status: tt.status, reply: tt.reply}
			c := run.withTOON(t) // lists have these lines for people once axi is switched on
			args := strings.Fields(tt.args)
			for i, arg := range args {
				switch arg {
				case "FILE":
					args[i] = run.arguments(t, args[0]+" "+args[1])[i+2]
				case "NOKEY":
					args[i] = inputFile(t, "display:\n  color: true\n")
				}
			}
			unpath := func(steps []string) []string {
				for i := range steps {
					for j, arg := range strings.Fields(tt.args) {
						if arg == "FILE" || arg == "NOKEY" {
							steps[i] = strings.ReplaceAll(strings.ReplaceAll(steps[i], "'"+args[j]+"'", arg), args[j], arg)
						}
					}
				}
				return steps
			}

			asJSON := c.start(append(args, "-o", "json")...)
			view := c.start(args...)

			var withFormat []string
			for _, step := range tt.want {
				if !strings.HasSuffix(step, "--help") {
					step = strings.Replace(step+" -o json", " --config NOKEY -o json", " -o json --config NOKEY", 1)
				}
				withFormat = append(withFormat, step)
			}
			assert.Equal(t, withFormat, unpath(helpOf(t, asJSON.stdout+asJSON.stderr)))
			assert.Equal(t, tt.want, unpath(nextLines(view.stdout+view.stderr)))
			assert.NotContains(t, asJSON.stdout+asJSON.stderr+view.stdout+view.stderr, "SECRET")
			for _, text := range []string{asJSON.stdout, asJSON.stderr} {
				assert.NotContains(t, strings.Join(regexp.MustCompile(`(?s)"help": \[.*`).FindAllString(text, 1), ""), `\u003c`, "a person reads <, not its code")
			}
		})
	}
}

// Which outputs end with next steps, in every format: lists, creates and errors. What get
// prints is edited and sent back, so it has none. --quiet leaves them out, except of errors.
func TestWhatHasNextSteps(t *testing.T) {
	ends := regexp.MustCompile(`(list|events|search|create)$`)
	for command, runs := range axiRuns {
		for _, run := range runs {
			t.Run(command+"/"+run.name, func(t *testing.T) {
				t.Parallel()
				c := run.withTOON(t)
				args := run.arguments(t, command)

				asJSON := c.start(append(args, "-o", "json")...)
				quiet := c.start(append(args, "-o", "json", "--quiet")...)
				view := c.start(args...)
				quietView := c.start(append(args, "--quiet")...)
				plain := c.start(append(args, "-o", "plain")...)

				failed := asJSON.exitCode != 0
				if !failed && command != "version" && command != "config set" {
					assert.Equal(t, ends.MatchString(command), len(helpOf(t, asJSON.stdout)) > 0, asJSON.stdout)
					without := regexp.MustCompile(`(?s),\n  "help": \[.*?\n  \]\n\}\n$`).ReplaceAllString(asJSON.stdout, "\n}\n")
					assert.Equal(t, without, quiet.stdout, "--quiet leaves out the help, and nothing else")
				}
				if failed {
					assert.NotEmpty(t, helpOf(t, asJSON.stderr+asJSON.stdout))
					assert.NotEmpty(t, helpOf(t, quiet.stderr+quiet.stdout))
				}
				assert.Equal(t, failed || ends.MatchString(command), nextLines(view.stdout+view.stderr) != nil, view.stdout)
				assert.Equal(t, failed, nextLines(quietView.stdout+quietView.stderr) != nil, quietView.stdout)
				assert.Nil(t, nextLines(plain.stdout+plain.stderr), "plain never has any")
				if failed {
					assert.NotContains(t, view.stdout, "Next:")
				}
			})
		}
	}
}

// Scripts read the rows of a list line by line, up to the line with the count. That view
// changes once, in the last part of increment 3, with TOON switched on.
func TestListsForPeopleStayAsTheyAre(t *testing.T) {
	for _, command := range humanNotYet {
		run := axiRuns[command][0]
		c := newCLI(t, newFakeAPI(t, respond(run.status, run.reply)).URL)

		res := c.start(run.arguments(t, command)...)

		require.Zero(t, res.exitCode, res.stderr)
		assert.NotContains(t, res.stdout, "Next:", command)
		assert.NotContains(t, res.stdout, "hevycli ", command)
	}
}

// Every step is a command that hevycli has, with flags that it has.
func TestNextStepsExist(t *testing.T) {
	checked := map[string]bool{}
	for command, runs := range axiRuns {
		for _, run := range runs {
			res := run.withTOON(t).start(append(run.arguments(t, command), "-o", "json")...)
			if command == "version" || command == "config set" {
				continue
			}
			for _, step := range helpOf(t, res.stdout+res.stderr) {
				assertCommandLine(t, step)
				checked[step] = true
			}
		}
	}
	assert.Greater(t, len(checked), 15)
}

// assertCommandLine fails unless hevycli has the command of line, and the command its
// flags and arguments.
func assertCommandLine(t *testing.T, line string) {
	t.Helper()
	words := shellWords(t, line)
	require.Equal(t, "hevycli", words[0], line)
	command, rest, err := rootCmd.Find(words[1:])
	require.NoError(t, err, line)
	var args []string
	for i := 0; i < len(rest); i++ {
		name, _, hasValue := strings.Cut(rest[i], "=")
		if !strings.HasPrefix(name, "-") {
			args = append(args, rest[i])
			continue
		}
		flag := command.Flag(strings.TrimLeft(name, "-"))
		if len(name) == 2 {
			flag = command.Flags().ShorthandLookup(name[1:])
			if flag == nil {
				flag = command.InheritedFlags().ShorthandLookup(name[1:])
			}
		}
		if !assert.NotNil(t, flag, "%s: no flag %s", line, name) {
			return
		}
		if !hasValue && flag.NoOptDefVal == "" {
			i++ // its value
		}
		if flag.Name == "help" {
			return
		}
	}
	if command.Args != nil {
		assert.NoError(t, command.Args(command, args), line)
	}
}

// shellWords splits line as a shell does. A placeholder such as <workout-id> is a word.
func shellWords(t *testing.T, line string) []string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("needs a POSIX shell")
	}
	line = regexp.MustCompile(`<([a-z.-]+)>`).ReplaceAllString(line, "$1")
	for _, redirect := range []string{" < ", " > "} {
		line, _, _ = strings.Cut(line, redirect)
	}
	out, err := exec.Command("sh", "-c", `show() { for word; do printf '%s\0' "$word"; done; }; show `+line).Output()
	require.NoError(t, err, line)
	return strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
}

// A step that repeats what the user typed, or an ID from Hevy, can be given to a shell.
func TestNextStepsAreQuoted(t *testing.T) {
	const query = `it's "5" $(touch x); a&b`
	c := newCLI(t, newFakeAPI(t, respond(500, `{}`)).URL)

	res := c.start("exercise", "search", query, "--muscle", "", "--limit=3", "-o", "json")
	assert.Equal(t, []string{"hevycli", "exercise", "search", query, "--limit", "3", "--muscle", "", "-o", "json"},
		shellWords(t, helpOf(t, res.stderr)[0]))

	res = c.start("exercise", "search", "-o", "json", "--", "-5")
	assert.Equal(t, []string{"hevycli", "exercise", "search", "-o", "json", "--", "-5"}, shellWords(t, helpOf(t, res.stderr)[0]))

	// zsh replaces an unquoted =ls with the path of ls.
	res = c.start("exercise", "search", "=ls", "--muscle", "=ls", "--equipment", "a=b", "-o", "json")
	assert.Equal(t, "hevycli exercise search '=ls' --equipment a=b --muscle '=ls' -o json", helpOf(t, res.stderr)[0])

	res = c.start("exercise", "list", "--all=false", "-o", "json")
	assert.Equal(t, "hevycli exercise list --all=false -o json", helpOf(t, res.stderr)[0])

	c = newCLI(t, newFakeAPI(t, respond(http.StatusOK, `{"routine":{"id":"r 1;\u001b[31m","title":"x","exercises":[]}}`)).URL)
	res = c.start("routine", "create", "--file", inputFile(t, fileWrites[0].content), "--title", "x")
	assert.Equal(t, []string{"hevycli", "routine", "get", "r 1; [31m"}, shellWords(t, nextLines(res.stdout)[0]))
}

// A record that was saved and could not be printed must not be sent again: the next step
// reads it.
func TestNextStepAfterASavedRecordThatDoesNotFit(t *testing.T) {
	run := axiRun{args: "Push", status: http.StatusOK, reply: `{"id":7,"title":"Push","index":9007199254740992}`}

	res := run.withTOON(t).start("folder", "create", "Push", "-o", "axi")

	assert.Equal(t, 1, res.exitCode)
	assert.Contains(t, res.stdout, "\nhelp[1]: hevycli folder get 7 -o json\n")
}

// HEVYCLI_API_KEY wins over the config file, so config set would not change the key.
func TestNextStepForAKeyFromTheEnvironment(t *testing.T) {
	c := newCLI(t, newFakeAPI(t, respond(http.StatusUnauthorized, `{}`)).URL)
	c.env = []string{"HEVYCLI_API_KEY=from-variable"}

	assert.Equal(t, []string{"hevycli config show"}, nextLines(c.start("workout", "count").stderr))
	assert.Equal(t, []string{"hevycli config set api-key <key>"}, nextLines(c.start("config", "set", "api-key", "new").stderr))
}

// A list that changed while its pages were read, on both tries, can be read the next time.
func TestNextStepAfterPagesThatChanged(t *testing.T) {
	c := newCLI(t, newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		count := "2"
		if page != "1" {
			count = "3"
		}
		list, item := "workouts", axiWorkout
		if strings.HasSuffix(r.URL.Path, "/exercise_templates") {
			list, item = "exercise_templates", axiExercise
		}
		respond(http.StatusOK, pageOf(page, count, list, item))(w, r)
	}).URL)
	for _, command := range []string{"workout list --all", "exercise list --custom", "exercise search bench", "stats records --limit 5"} {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			args := strings.Fields(command)
			asJSON := c.start(append(args, "-o", "json")...)
			require.Contains(t, asJSON.stderr, "the number of pages changed during the fetch")
			assert.Equal(t, []string{"hevycli " + command + " -o json"}, helpOf(t, asJSON.stderr))
			assert.Equal(t, []string{"hevycli " + command}, nextLines(c.start(args...).stderr))
		})
	}
}
