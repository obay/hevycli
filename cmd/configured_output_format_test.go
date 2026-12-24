package cmd

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setFileFormat adds output_format: value to the default config file of c.
func setFileFormat(t *testing.T, c *cli, value string) {
	t.Helper()
	content, err := os.ReadFile(c.defaultConfig())
	require.NoError(t, err)
	content = append(content, "display:\n  output_format: "+value+"\n"...)
	require.NoError(t, os.WriteFile(c.defaultConfig(), content, 0o600))
}

// HEV-171: an unknown format from the environment or the config file was read
// as table. The error names the source, so the user knows what to correct.
func TestUnknownConfiguredOutputFormatIsAnError(t *testing.T) {
	const rest = ": must be json, table or plain\n"

	for _, args := range []string{"workout count", "config show"} {
		for _, name := range []string{"HEVYCLI_OUTPUT_FORMAT", "HEVYCLI_DISPLAY_OUTPUT_FORMAT"} {
			t.Run(args+" "+name, func(t *testing.T) {
				server := newFakeAPI(t, respond(http.StatusOK, `{"workout_count": 42}`))
				c := newCLI(t, server.URL)
				setFileFormat(t, c, "json") // valid, but the environment overrides it
				c.env = []string{name + "=xml"}

				res := c.run(strings.Fields(args)...)

				assert.Equal(t, 1, res.exitCode)
				assert.Empty(t, res.stdout)
				assert.Equal(t, `Error: invalid output format "xml" in `+name+rest, res.stderr)
				assert.Empty(t, server.requestKeys())
			})
		}

		t.Run(args+" default file", func(t *testing.T) {
			c := newCLI(t, defaultURL)
			setFileFormat(t, c, "JSON")

			res := c.run(strings.Fields(args)...)

			assert.Equal(t, 1, res.exitCode)
			assert.Empty(t, res.stdout)
			assert.Equal(t, `Error: invalid output format "JSON" in `+c.defaultConfig()+rest, res.stderr)
		})

		t.Run(args+" --config file", func(t *testing.T) {
			c := newCLI(t, defaultURL)
			other := filepath.Join(t.TempDir(), "other.yaml")
			require.NoError(t, os.WriteFile(other, []byte("display:\n  output_format: xml\n"), 0o600))

			res := c.run(append(strings.Fields(args), "--config", other)...)

			assert.Equal(t, 1, res.exitCode)
			assert.Empty(t, res.stdout)
			assert.Equal(t, `Error: invalid output format "xml" in `+other+rest, res.stderr)
		})
	}
}

// The value that wins is the only one that matters.
func TestUnknownConfiguredOutputFormatIsOverridden(t *testing.T) {
	t.Run("by the flag", func(t *testing.T) {
		server := newFakeAPI(t, respond(http.StatusOK, `{"workout_count": 42}`))
		c := newCLI(t, server.URL)
		setFileFormat(t, c, "xml")
		c.env = []string{"HEVYCLI_OUTPUT_FORMAT=xml"}

		res := c.run("workout", "count", "-o", "json")

		assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
		assert.True(t, strings.HasPrefix(res.stdout, "{"), "stdout: %s", res.stdout)
	})

	t.Run("by the environment", func(t *testing.T) {
		server := newFakeAPI(t, respond(http.StatusOK, `{"workout_count": 42}`))
		c := newCLI(t, server.URL)
		setFileFormat(t, c, "xml")
		c.env = []string{"HEVYCLI_OUTPUT_FORMAT=json"}

		res := c.run("workout", "count")

		assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
		assert.True(t, strings.HasPrefix(res.stdout, "{"), "stdout: %s", res.stdout)
	})
}

// An empty value sets nothing, so it still means the default, table.
func TestEmptyConfiguredOutputFormatIsTheDefault(t *testing.T) {
	server := newFakeAPI(t, respond(http.StatusOK, `{"workout_count": 42}`))
	c := newCLI(t, server.URL)
	setFileFormat(t, c, `""`)
	c.env = []string{"HEVYCLI_OUTPUT_FORMAT="}

	res := c.run("workout", "count")

	assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	assert.Contains(t, res.stdout, "42")

	res = c.run("config", "show")
	assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	assert.Contains(t, res.stdout, "output_format: table\n")
}

// hevycli itself must be able to repair a bad value.
func TestUnknownConfiguredOutputFormatCanBeRepaired(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		stdin string
	}{
		{"config set", []string{"config", "set", "default-output", "json"}, ""},
		{"config init", []string{"config", "init"}, "y\nnew-key\nmetric\njson\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// the count, and the list that config init checks the key with
			server := newFakeAPI(t, respond(http.StatusOK,
				`{"workout_count": 42, "page": 1, "page_count": 1, "workouts": []}`))
			c := newCLI(t, server.URL)
			setFileFormat(t, c, "xml")
			c.stdin = tt.stdin

			res := c.run(tt.args...)
			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)

			res = c.run("workout", "count")
			assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			assert.True(t, strings.HasPrefix(res.stdout, "{"), "stdout: %s", res.stdout)
		})
	}
}

// Commands that never use the format keep working. A shell runs completion at
// startup and __complete on every Tab.
func TestUnknownConfiguredOutputFormatIsIgnoredWhereUnused(t *testing.T) {
	for _, args := range []string{
		"version",
		"completion zsh",
		"__complete workout li",
		"help",
		"workout",
		"workout list --help",
	} {
		t.Run(args, func(t *testing.T) {
			c := newCLI(t, defaultURL)
			c.env = []string{"HEVYCLI_OUTPUT_FORMAT=xml"}

			res := c.run(strings.Fields(args)...)

			assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			assert.NotEmpty(t, res.stdout)
			assert.NotContains(t, res.stderr, "invalid output format")
		})
	}
}
