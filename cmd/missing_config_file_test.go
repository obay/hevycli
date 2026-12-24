package cmd

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-75: a --config file that does not exist was ignored, so a typo in its
// name ran the command with the default settings. The API key is in the
// environment here, so that nothing else stops the command.
func TestMissingConfigFlagFileIsAnError(t *testing.T) {
	lines := map[string][]string{"config show": {"config", "show"}}
	for path := range apiCommands {
		if path != "config init" && path != "config set" { // these create the file
			lines[path] = commandLine(t, path)
		}
	}
	for path, args := range lines {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			server := newFakeAPI(t, respond(http.StatusUnauthorized, `{}`))
			c := newCLI(t, server.URL)
			c.env = []string{"HEVYCLI_API_KEY=env-key", "HEVYCLI_API_BASE_URL=" + server.URL}
			typo := filepath.Join(t.TempDir(), "typo.yaml")

			res := c.run(append(args, "--config", typo)...)

			assert.Equal(t, 1, res.exitCode)
			assert.Empty(t, res.stdout)
			assert.Equal(t, "Error: failed to load config: the --config file does not exist: "+typo+"\n", res.stderr)
			assert.Empty(t, server.requestKeys(), "a request was sent")
			assert.NoFileExists(t, typo)
		})
	}
}

// The environment still chooses the output format when the file is missing.
func TestMissingConfigFlagFileErrorIsJSON(t *testing.T) {
	typo := filepath.Join(t.TempDir(), "typo.yaml")
	const wantErr = "failed to load config: the --config file does not exist: "

	t.Run("flag", func(t *testing.T) {
		res := newCLI(t, defaultURL).run("workout", "count", "-o", "json", "--config", typo)
		assertJSONError(t, res, wantErr+typo)
	})
	t.Run("environment", func(t *testing.T) {
		c := newCLI(t, defaultURL)
		c.env = []string{"HEVYCLI_OUTPUT_FORMAT=json"}
		assertJSONError(t, c.run("workout", "count", "--config", typo), wantErr+typo)
	})
}

// Only a file that --config names must exist: the default file is optional.
func TestMissingDefaultConfigFileIsNotAnError(t *testing.T) {
	server := newFakeAPI(t, respond(http.StatusOK, `{"workout_count": 42}`))
	c := newCLI(t, server.URL)
	require.NoError(t, os.Remove(c.defaultConfig()))
	c.env = []string{"HEVYCLI_API_KEY=env-key", "HEVYCLI_API_BASE_URL=" + server.URL}

	res := c.run("workout", "count")

	assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	assert.Contains(t, res.stdout, "42")
	assert.Equal(t, 0, c.run("config", "show").exitCode)
}

// config init creates the file that --config names; for config set, see
// TestConfigSetCreatesConfigFlagFile.
func TestConfigInitCreatesConfigFlagFile(t *testing.T) {
	server := newFakeAPI(t, respond(http.StatusOK, `{"page":1,"page_count":1,"workouts":[]}`))
	c := newCLI(t, defaultURL)
	c.env = []string{"HEVYCLI_API_BASE_URL=" + server.URL}
	c.stdin = "typed-key\nimperial\njson\n"
	other := filepath.Join(t.TempDir(), "new-dir", "new.yaml")

	res := c.run("config", "init", "--config", other)

	require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	assert.Contains(t, readFile(t, other), "key: typed-key")
}
