package cmd

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/output"
)

// assertErrorCode checks that res exited with 1 and that the JSON error on
// stderr, which may follow progress lines, has wantCode and a message.
func assertErrorCode(t *testing.T, res cliResult, wantCode string) {
	t.Helper()
	assert.Equal(t, 1, res.exitCode)
	start := strings.Index(res.stderr, "{")
	require.GreaterOrEqual(t, start, 0, "stderr: %s", res.stderr)
	var got output.ErrorResponse
	require.NoError(t, json.Unmarshal([]byte(res.stderr[start:]), &got), "stderr: %s", res.stderr)
	assert.Equal(t, wantCode, got.Error.Code, "message: %s", got.Error.Message)
	assert.NotEmpty(t, got.Error.Message)
}

// README "Error Codes" (HEV-148): every JSON error has a code, and a mistake
// in what the user passed is INVALID_INPUT, whoever finds it: cobra, an
// argument check or the command itself.
func TestInvalidInputHasErrorCode(t *testing.T) {
	dir := t.TempDir()
	file := func(name, content string) string {
		path := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
		return path
	}
	missing := filepath.Join(dir, "missing.json")
	badJSON := file("bad.json", "{")
	noPrivacy := file("no-privacy.json", `{"workout":{"title":"Legs"}}`)
	blankWorkout := file("blank-workout.json", `{"workout":{"title":" ","is_private":true}}`)
	blankRoutine := file("blank-routine.json", `{"routine":{"title":" "}}`)
	blankExercise := file("blank-exercise.json", `{"exercise":{"title":" "}}`)
	badYAML := file("bad.yaml", "api: [")
	badValue := file("bad-value.yaml", "display:\n  color: maybe\n")

	for _, args := range []string{
		// Found by cobra or an Args check, before the command runs.
		"bogus",
		"workout bogus",
		"workout list --bogus",
		"workout list --limit abc",
		"workout get",
		"workout get w1 w2",
		"completion",
		"completion bash zsh",
		"completion tcsh",
		"workout create",
		"workout list --all --page 2",
		"workout list -o xml",
		"workout count extra",
		"help bogus",
		"workout events",

		// Found by the command.
		"workout list --limit 11",
		"workout list --page 0",
		"workout list --since yesterday",
		"workout list --until tomorrow",
		"workout list --since 2026-02-01 --until 2026-01-01",
		"workout events --since yesterday",
		"workout events --limit 11",
		"workout events --page 0",
		"workout events --all --type bogus",
		"workout create --file " + missing,
		"workout create --file " + badJSON,
		"workout update w1 --file " + missing,
		"workout update w1 --file " + badJSON,
		"workout update w1 --file " + noPrivacy,
		"workout create --file " + blankWorkout,
		"workout update w1 --file " + blankWorkout,
		"routine create --file " + blankRoutine,
		"routine update r1 --file " + blankRoutine,
		"exercise create --file " + blankExercise,
		"routine list --folder 0",
		"routine create --file " + missing,
		"routine create --file " + badJSON,
		"routine update r1 --file " + missing,
		"routine update r1 --file " + badJSON,
		"folder get abc",
		"exercise search bench --limit 0",
		"exercise create",
		"exercise create --title Press",
		"exercise create --file " + missing,
		"exercise create --file " + badJSON,
		"stats summary --period bogus",
		"stats progress Squat --period bogus",
		"stats records --limit 0",
		"config set bogus x",
		"config set units bogus",
		"config set base-url not-a-url",
		"config set color maybe",
		"config set default-output bogus",
		"workout count --config " + missing,
		"config show --config " + missing,
		"workout count --config " + badYAML,
		"config show --config " + badYAML,
		"config show --config " + badValue,
		"config show --config " + dir,
		"config show --config " + filepath.Join(badYAML, "x"),
		"config set units metric --config " + badYAML,
	} {
		t.Run(strings.ReplaceAll(args, dir, ""), func(t *testing.T) {
			res := newCLI(t, defaultURL).run(append(strings.Fields(args), "-o", "json")...)
			assertErrorCode(t, res, "INVALID_INPUT")
		})
	}

	t.Run("folder create with a blank title", func(t *testing.T) {
		res := newCLI(t, defaultURL).run("folder", "create", " ", "-o", "json")
		assertErrorCode(t, res, "INVALID_INPUT")
	})

	t.Run("config init without a key", func(t *testing.T) {
		c := newCLI(t, defaultURL)
		c.stdin = "y\n\n" // overwrite, then no key
		assertErrorCode(t, c.run("config", "init", "-o", "json"), "INVALID_INPUT")
	})
}

// A failure that is neither the API's nor the user's input has a code too.
func TestOtherFailuresHaveGeneralErrorCode(t *testing.T) {
	t.Run("no data", func(t *testing.T) {
		server := newFakeAPI(t, respond(http.StatusOK, `{"page":1,"page_count":0,"workouts":[]}`))
		res := newCLI(t, server.URL).run("stats", "progress", "Squat", "-o", "json")
		assertErrorCode(t, res, "GENERAL_ERROR")
	})

	t.Run("unreadable config", func(t *testing.T) {
		c := newCLI(t, defaultURL)
		require.NoError(t, os.WriteFile(c.defaultConfig(), []byte("api: ["), 0o600))
		assertErrorCode(t, c.run("workout", "count", "-o", "json"), "GENERAL_ERROR")
	})

	// The user did not name this file on the command line.
	t.Run("config set with an unreadable default config", func(t *testing.T) {
		c := newCLI(t, defaultURL)
		require.NoError(t, os.WriteFile(c.defaultConfig(), []byte("api: ["), 0o600))
		assertErrorCode(t, c.run("config", "set", "units", "metric", "-o", "json"), "GENERAL_ERROR")
	})

	// The --config file is valid; the environment is not.
	t.Run("invalid environment variable with --config", func(t *testing.T) {
		c := newCLI(t, defaultURL)
		c.env = []string{"HEVYCLI_COLOR=maybe"}
		assertErrorCode(t, c.run("config", "show", "--config", c.defaultConfig(), "-o", "json"), "GENERAL_ERROR")
	})
}
