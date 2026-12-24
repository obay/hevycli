package cmd

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-149: config.yaml is the only default config file, so the file that is
// read is the one that config show names and config set writes. A file next to
// it with another extension, or none, is left alone.
func TestOnlyConfigYAMLIsTheDefaultFile(t *testing.T) {
	const content = `{"api":{"key":"stray-key"},"display":{"units":"metric"}}`
	for _, name := range []string{"config.json", "config.yml", "config.toml", "config"} {
		t.Run(name, func(t *testing.T) {
			c := newCLI(t, defaultURL)
			require.NoError(t, os.Remove(c.defaultConfig()))
			stray := filepath.Join(filepath.Dir(c.defaultConfig()), name)
			require.NoError(t, os.WriteFile(stray, []byte(content), 0o600))

			res := c.run("config", "set", "units", "imperial")
			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)

			res = c.run("config", "show", "--show-secrets")
			assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			assert.Contains(t, res.stdout, "# Configuration file: "+c.defaultConfig())
			assert.Contains(t, res.stdout, "units: imperial")
			assert.NotContains(t, res.stdout, "stray-key")
			assert.NotContains(t, readFile(t, c.defaultConfig()), "stray-key")
			assert.Equal(t, content, readFile(t, stray), "the other file changed")
		})
	}
}

// Service accounts and containers can have a home directory that holds no
// config file and never can, such as /dev/null. The API key then comes from
// the environment.
func TestDefaultFileThatCannotExistIsNotAnError(t *testing.T) {
	server := newFakeAPI(t, respond(http.StatusOK, `{"workout_count":7}`))
	env := []string{"HEVYCLI_API_KEY=env-key", "HEVYCLI_API_BASE_URL=" + server.URL}

	t.Run("home is not a directory", func(t *testing.T) {
		c := newCLI(t, server.URL)
		c.home = filepath.Join(t.TempDir(), "file")
		require.NoError(t, os.WriteFile(c.home, nil, 0o600))
		c.env = env

		res := c.run("workout", "count", "-o", "json")

		assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	})

	t.Run("home cannot be searched", func(t *testing.T) {
		skipWithoutPermissionBits(t)
		if os.Geteuid() == 0 {
			t.Skip("root can search every directory")
		}
		c := newCLI(t, server.URL)
		require.NoError(t, os.Chmod(c.home, 0))
		t.Cleanup(func() { _ = os.Chmod(c.home, 0o700) }) // so that TempDir can remove it
		c.env = env

		res := c.run("workout", "count", "-o", "json")

		assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	})

	t.Run("config.yaml is a directory", func(t *testing.T) {
		c := newCLI(t, server.URL)
		require.NoError(t, os.Remove(c.defaultConfig()))
		require.NoError(t, os.Mkdir(c.defaultConfig(), 0o700))
		c.env = env

		res := c.run("workout", "count", "-o", "json")

		assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	})
}
