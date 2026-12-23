package cmd

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const defaultURL = "https://default.invalid/v1"

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(data)
}

// HEV-39: every command that calls the API takes the key and the base URL
// from the --config file, and nothing from the default file.
func TestCommandsUseConfigFlag(t *testing.T) {
	for path := range apiCommands {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			defaultAPI := newFakeAPI(t, respond(http.StatusUnauthorized, `{}`))
			otherAPI := newFakeAPI(t, respond(http.StatusUnauthorized, `{}`))
			c := newCLI(t, defaultAPI.URL)
			c.stdin = "y\ntyped-key\n" // config init: overwrite, then the key
			other := filepath.Join(t.TempDir(), "other.yaml")
			writeConfig(t, other, "other-key", otherAPI.URL)

			wantKey := "other-key"
			if path == "config init" || path == "config set" {
				wantKey = "typed-key" // these validate the key they are given
			}

			res := c.run(append(commandLine(t, path), "--config", other)...)

			assert.Empty(t, defaultAPI.requestKeys(), "requests went to the default file's API")
			require.NotEmpty(t, otherAPI.requestKeys(), "stderr: %s", res.stderr)
			assert.Equal(t, wantKey, otherAPI.requestKeys()[0])
		})
	}
}

func TestConfigShowReadsConfigFlag(t *testing.T) {
	c := newCLI(t, defaultURL)
	other := filepath.Join(t.TempDir(), "other.yaml")
	writeConfig(t, other, "other-key", "https://other.invalid/v1")

	res := c.run("config", "show", "--show-secrets", "--config", other)

	assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	assert.Contains(t, res.stdout, "# Configuration file: "+other)
	assert.Contains(t, res.stdout, "key: other-key")
	assert.Contains(t, res.stdout, "base_url: https://other.invalid/v1")
}

func TestConfigSetWritesConfigFlag(t *testing.T) {
	c := newCLI(t, defaultURL)
	before := readFile(t, c.defaultConfig())
	other := filepath.Join(t.TempDir(), "other.yaml")
	writeConfig(t, other, "other-key", "https://other.invalid/v1")

	res := c.run("config", "set", "units", "imperial", "--config", other)

	assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	assert.Equal(t, before, readFile(t, c.defaultConfig()), "the default file changed")
	got := readFile(t, other)
	assert.Contains(t, got, "units: imperial")
	assert.Contains(t, got, "key: other-key")
	assert.Contains(t, got, "base_url: https://other.invalid/v1")
}

// The file and its directory need not exist, HOME is not needed, and the
// file is YAML whatever its name, so what is written can be read back.
func TestConfigSetCreatesConfigFlagFile(t *testing.T) {
	for _, name := range []string{"new.yaml", "new.json", "hevyrc"} {
		t.Run(name, func(t *testing.T) {
			c := newCLI(t, defaultURL)
			c.env = []string{"HOME="}
			other := filepath.Join(t.TempDir(), "new-dir", name)

			res := c.run("config", "set", "units", "imperial", "--config", other)
			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)

			res = c.run("config", "show", "--config", other)
			assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			assert.Contains(t, res.stdout, "units: imperial")
		})
	}
}

// --config can name any file, so a file that is not a hevycli config must
// survive a wrong path.
func TestConfigSetKeepsFileItCannotRead(t *testing.T) {
	c := newCLI(t, defaultURL)
	other := filepath.Join(t.TempDir(), "notes.txt")
	const content = "shopping: [eggs\n"
	require.NoError(t, os.WriteFile(other, []byte(content), 0o600))

	res := c.run("config", "set", "units", "imperial", "--config", other)

	assert.Equal(t, 1, res.exitCode)
	assert.Contains(t, res.stderr, "failed to load config")
	assert.Equal(t, content, readFile(t, other))
}

func TestConfigInitWritesConfigFlag(t *testing.T) {
	server := newFakeAPI(t, respond(http.StatusOK, `{"page":1,"page_count":1,"workouts":[]}`))
	c := newCLI(t, defaultURL)
	before := readFile(t, c.defaultConfig())
	other := filepath.Join(t.TempDir(), "other.yaml")
	writeConfig(t, other, "other-key", server.URL)
	c.stdin = "y\ntyped-key\nimperial\njson\n"

	res := c.run("config", "init", "--config", other)

	assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	assert.Contains(t, res.stdout, "Configuration saved to "+other)
	assert.Equal(t, before, readFile(t, c.defaultConfig()), "the default file changed")
	got := readFile(t, other)
	assert.Contains(t, got, "key: typed-key")
	assert.Contains(t, got, "units: imperial")
	assert.Contains(t, got, "base_url: "+server.URL)
}

func TestConfigInitAsksBeforeOverwritingFileItCannotRead(t *testing.T) {
	c := newCLI(t, defaultURL)
	other := filepath.Join(t.TempDir(), "notes.txt")
	const content = "shopping: [eggs\n"
	require.NoError(t, os.WriteFile(other, []byte(content), 0o600))
	c.stdin = "n\n"

	res := c.run("config", "init", "--config", other)

	assert.Contains(t, res.stdout, "Existing configuration found at "+other)
	assert.Contains(t, res.stdout, "Configuration unchanged.")
	assert.Equal(t, content, readFile(t, other))
}
