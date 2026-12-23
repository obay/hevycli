package cmd

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/output"
)

// assertJSONError checks that res failed with exit code 1 and printed only
// the JSON error object, whose message starts with wantErr.
func assertJSONError(t *testing.T, res cliResult, wantErr string) {
	t.Helper()
	assert.Equal(t, 1, res.exitCode)
	assert.Empty(t, res.stdout)
	var got output.ErrorResponse
	require.NoError(t, json.Unmarshal([]byte(res.stderr), &got), "stderr: %s", res.stderr)
	assert.True(t, strings.HasPrefix(got.Error.Message, wantErr), "message: %s", got.Error.Message)
	_, err := time.Parse(time.RFC3339, got.Error.Timestamp)
	assert.NoError(t, err)
}

// HEV-104: an error in the arguments or flags is found before the command
// starts, and is still a JSON object when the command line asks for JSON,
// wherever on the line it asks.
func TestEarlyErrorsAreJSON(t *testing.T) {
	tests := []struct {
		args    string
		wantErr string
	}{
		{"workout get -o json", "missing required argument: <workout-id>"},
		{"workout get --output=json", "missing required argument: <workout-id>"},
		{"workout get -qo json", "missing required argument: <workout-id>"},
		{"workout get w1 w2 -ojson", "too many arguments provided"},
		{"workout list -o json --bogus", "unknown flag: --bogus"},
		// Flag parsing stops at the first error, before it reaches -o.
		{"workout list --bogus -o json", "unknown flag: --bogus"},
		{"workout list --bogus x -o json", "unknown flag: --bogus"},
		{"workout list -z -o json", "unknown shorthand flag: 'z' in -z"},
		{"workout list --limit abc -o json", `invalid argument "abc" for "--limit" flag`},
		{"workout list --all=maybe -o json", `invalid argument "maybe" for "--all" flag`},
		{"bogus -o json", `unknown command "bogus" for "hevycli"`},
		{"workout bogus -o json", `unknown command "bogus" for "hevycli workout"`},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			res := newCLI(t, defaultURL).run(strings.Fields(tt.args)...)
			assertJSONError(t, res, tt.wantErr)
		})
	}
}

func TestEarlyErrorsUseConfiguredFormat(t *testing.T) {
	const wantErr = "missing required argument: <workout-id>"

	t.Run("environment", func(t *testing.T) {
		c := newCLI(t, defaultURL)
		c.env = []string{"HEVYCLI_OUTPUT_FORMAT=json"}
		assertJSONError(t, c.run("workout", "get"), wantErr)
	})

	t.Run("config file", func(t *testing.T) {
		c := newCLI(t, defaultURL)
		other := filepath.Join(t.TempDir(), "other.yaml")
		res := c.run("config", "set", "default-output", "json", "--config", other)
		require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)

		assertJSONError(t, c.run("workout", "get", "--config", other), wantErr)
		assertJSONError(t, c.run("workout", "list", "--bogus", "--config", other), "unknown flag: --bogus")
	})

	t.Run("flag wins", func(t *testing.T) {
		c := newCLI(t, defaultURL)
		c.env = []string{"HEVYCLI_OUTPUT_FORMAT=json"}
		res := c.run("workout", "get", "-o", "table")
		assert.Equal(t, 1, res.exitCode)
		assert.Equal(t, "Error: "+wantErr+"\n", res.stderr)
	})
}

// "-o json" that is another flag's value, or comes after "--", asks for nothing.
func TestEarlyErrorsStayTextWithoutOutputFlag(t *testing.T) {
	for _, args := range []string{
		"workout update --file -o json extra",
		"workout get w1 -- -o json",
	} {
		t.Run(args, func(t *testing.T) {
			res := newCLI(t, defaultURL).run(strings.Fields(args)...)
			assert.Equal(t, 1, res.exitCode)
			assert.Equal(t, "Error: too many arguments provided\n", res.stderr)
		})
	}
}

// config init skips the setup that other commands run first, so the errors it
// returns itself were plain text too. Its prompts stay on stdout.
func TestConfigInitErrorsAreJSON(t *testing.T) {
	c := newCLI(t, defaultURL)
	c.stdin = "y\n\n" // overwrite, then no key

	res := c.run("config", "init", "-o", "json")

	assert.Equal(t, 1, res.exitCode)
	var got output.ErrorResponse
	require.NoError(t, json.Unmarshal([]byte(res.stderr), &got), "stderr: %s", res.stderr)
	assert.Equal(t, "API key is required", got.Error.Message)
}

// cobra rejects an unknown top-level command before it defines --help, and
// an undefined --help makes pflag print a usage list and stop parsing.
func TestUnknownCommandWithHelpPrintsOnlyTheError(t *testing.T) {
	const wantErr = `unknown command "wrokout" for "hevycli"`

	for _, args := range []string{"wrokout --help", "wrokout -h"} {
		t.Run(args, func(t *testing.T) {
			res := newCLI(t, defaultURL).run(strings.Fields(args)...)
			assert.Equal(t, 1, res.exitCode)
			assert.Empty(t, res.stdout)
			assert.True(t, strings.HasPrefix(res.stderr, "Error: "+wantErr), "stderr: %s", res.stderr)
		})
	}
	for _, args := range []string{
		"wrokout -o json --help",
		"wrokout --help -o json",
		"wrokout -h -o json",
	} {
		t.Run(args, func(t *testing.T) {
			assertJSONError(t, newCLI(t, defaultURL).run(strings.Fields(args)...), wantErr)
		})
	}
}
