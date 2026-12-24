package cmd

import (
	"net/http"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// envSettings sets every setting to a value that is not in any config file
// here, except the API address, which commands connect to.
func envSettings(baseURL string) []string {
	return []string{
		"HEVYCLI_API_KEY=env-key",
		"HEVYCLI_API_BASE_URL=" + baseURL,
		"HEVYCLI_OUTPUT_FORMAT=plain",
		"HEVYCLI_DISPLAY_OUTPUT_FORMAT=plain",
		"HEVYCLI_UNITS=imperial",
		"HEVYCLI_DISPLAY_UNITS=imperial",
		"HEVYCLI_COLOR=false",
		"HEVYCLI_DISPLAY_COLOR=false",
		"HEVYCLI_DISPLAY_DATE_FORMAT=env-date",
		"HEVYCLI_DISPLAY_TIME_FORMAT=env-time",
	}
}

func readConfig(t *testing.T, c *cli) string {
	t.Helper()
	content, err := os.ReadFile(c.defaultConfig())
	require.NoError(t, err)
	return string(content)
}

const emptyWorkouts = `{"page": 1, "page_count": 1, "workouts": []}`

// HEV-74: config set saved the values of HEVYCLI_* variables, the API key
// among them, over what the config file held.
func TestConfigSetSavesNoEnvironmentValues(t *testing.T) {
	t.Run("into an existing file", func(t *testing.T) {
		c := newCLI(t, "https://file.example.invalid")
		c.env = envSettings("https://env.example.invalid")

		res := c.run("config", "set", "date-format", "02/01/2006")

		require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
		assert.YAMLEq(t, `
api: {key: default-file-key, base_url: "https://file.example.invalid"}
display: {output_format: table, color: true, units: metric, date_format: 02/01/2006, time_format: "15:04"}
`, readConfig(t, c))
	})

	t.Run("into a new file", func(t *testing.T) {
		c := &cli{t: t, home: t.TempDir(), env: envSettings("https://env.example.invalid")}

		res := c.run("config", "set", "date-format", "02/01/2006")

		require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
		assert.YAMLEq(t, `
api: {base_url: "https://api.hevyapp.com/v1"}
display: {output_format: table, color: true, units: metric, date_format: 02/01/2006, time_format: "15:04"}
`, readConfig(t, c))
	})
}

// A new key is checked with the API that commands use, which the environment
// can set, but that address is not saved either.
func TestConfigSetChecksTheKeyWithTheEnvironmentAddress(t *testing.T) {
	fromFile := newFakeAPI(t, respond(http.StatusOK, emptyWorkouts))
	fromEnv := newFakeAPI(t, respond(http.StatusOK, emptyWorkouts))
	c := newCLI(t, fromFile.URL)
	c.env = envSettings(fromEnv.URL)

	res := c.run("config", "set", "api-key", "new-key")

	require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	assert.Equal(t, []string{"new-key"}, fromEnv.requestKeys())
	assert.Empty(t, fromFile.requestKeys())
	saved := readConfig(t, c)
	assert.Contains(t, saved, "key: new-key\n")
	assert.Contains(t, saved, "base_url: "+fromFile.URL+"\n")
}

// HEV-74: config init saved HEVYCLI_API_BASE_URL.
func TestConfigInitSavesNoEnvironmentValues(t *testing.T) {
	const answers = "new-key\nmetric\ntable\n"
	const display = `display: {output_format: table, color: true, units: metric, date_format: "2006-01-02", time_format: "15:04"}`

	t.Run("over an existing file", func(t *testing.T) {
		server := newFakeAPI(t, respond(http.StatusOK, emptyWorkouts))
		c := newCLI(t, "https://file.example.invalid")
		c.env = envSettings(server.URL)
		c.stdin = "y\n" + answers

		res := c.run("config", "init")

		require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
		assert.Equal(t, []string{"new-key"}, server.requestKeys())
		assert.YAMLEq(t, "api: {key: new-key, base_url: \"https://file.example.invalid\"}\n"+display, readConfig(t, c))
	})

	// A key in the environment is not an existing configuration to overwrite.
	t.Run("into a new file", func(t *testing.T) {
		server := newFakeAPI(t, respond(http.StatusOK, emptyWorkouts))
		c := &cli{t: t, home: t.TempDir(), env: envSettings(server.URL), stdin: answers}

		res := c.run("config", "init")

		require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
		assert.NotContains(t, res.stdout, "Existing configuration found")
		assert.Equal(t, []string{"new-key"}, server.requestKeys())
		assert.YAMLEq(t, "api: {key: new-key, base_url: \"https://api.hevyapp.com/v1\"}\n"+display, readConfig(t, c))
	})
}
