package cmd

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// showJSON is what config show prints as JSON for a config file that newCLI
// wrote, with key as the API key and format as the configured output format.
func showJSON(t *testing.T, c *cli, key, format string) string {
	t.Helper()
	path, err := json.Marshal(c.defaultConfig())
	require.NoError(t, err)
	return fmt.Sprintf(`{
		"config_file": %s,
		"api": {"key": %q, "base_url": %q},
		"display": {
			"output_format": %q,
			"color": true,
			"units": "metric",
			"date_format": "2006-01-02",
			"time_format": "15:04"
		}
	}`, path, key, defaultURL, format)
}

// HEV-52: config show printed YAML whatever --output said.
func TestConfigShowJSON(t *testing.T) {
	t.Run("masks the API key", func(t *testing.T) {
		c := newCLI(t, defaultURL)

		res := c.run("config", "show", "-o", "json")

		assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
		assert.JSONEq(t, showJSON(t, c, "***-key", "table"), res.stdout)
		assert.NotContains(t, res.stdout, testAPIKey)
		assert.Empty(t, res.stderr)
	})

	t.Run("shows the API key with --show-secrets", func(t *testing.T) {
		c := newCLI(t, defaultURL)

		res := c.run("config", "show", "--show-secrets", "-o", "json")

		assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
		assert.JSONEq(t, showJSON(t, c, testAPIKey, "table"), res.stdout)
	})

	t.Run("when the config file asks for it", func(t *testing.T) {
		c := newCLI(t, defaultURL)
		setFileFormat(t, c, "json")

		res := c.run("config", "show")

		assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
		assert.JSONEq(t, showJSON(t, c, "***-key", "json"), res.stdout)
	})

	t.Run("without a home directory or an API key", func(t *testing.T) {
		c := newCLI(t, defaultURL)
		c.home = ""

		res := c.run("config", "show", "-o", "json")

		assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
		var got map[string]any
		require.NoError(t, json.Unmarshal([]byte(res.stdout), &got), "stdout: %s", res.stdout)
		assert.Contains(t, got, "config_file")
		assert.Nil(t, got["config_file"])
		assert.Equal(t, map[string]any{"key": "", "base_url": "https://api.hevyapp.com/v1"}, got["api"])
	})
}

// The human formats stay YAML, and --output wins over the config file.
func TestConfigShowHumanFormatsAreYAML(t *testing.T) {
	for _, format := range []string{"table", "plain"} {
		t.Run(format, func(t *testing.T) {
			c := newCLI(t, defaultURL)
			setFileFormat(t, c, "json")

			res := c.run("config", "show", "-o", format)

			assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			assert.Contains(t, res.stdout, "# Configuration file: "+c.defaultConfig()+"\n")
			assert.Contains(t, res.stdout, "key: '***-key'\n")
			assert.Contains(t, res.stdout, "output_format: json\n")
		})
	}
}
