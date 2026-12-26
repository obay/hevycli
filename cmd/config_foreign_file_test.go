package cmd

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-85: config set replaced a valid YAML file that belongs to something
// else, and lost every setting in it that hevycli does not know.
func TestConfigSetRefusesFileWithUnknownSettings(t *testing.T) {
	for _, tt := range []struct {
		name, content, unknown string
	}{
		{"another program's file", "services:\n  web:\n    image: nginx\n", "services"},
		{"unknown setting without a value", "volumes:\n", "volumes"},
		{"beside hevycli's settings", "api:\n  key: file-key\nservices:\n  web: {}\nversion: 3\n", "services, version"},
		{"inside a hevycli section", "display:\n  units: metric\n  theme: dark\n", "display.theme"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := newCLI(t, defaultURL)
			other := filepath.Join(t.TempDir(), "compose.yml")
			require.NoError(t, os.WriteFile(other, []byte(tt.content), 0o600))

			res := c.run("config", "set", "units", "imperial", "--config", other, "-o", "json")

			assertErrorCode(t, res, "INVALID_INPUT")
			assert.Contains(t, res.stderr, other)
			assert.Contains(t, res.stderr, tt.unknown)
			assert.Equal(t, tt.content, readFile(t, other))
		})
	}
}

func TestConfigSetRefusesDefaultFileWithUnknownSettings(t *testing.T) {
	c := newCLI(t, defaultURL)
	const content = "api:\n  key: file-key\nservices: [web]\n"
	require.NoError(t, os.WriteFile(c.defaultConfig(), []byte(content), 0o600))

	res := c.run("config", "set", "units", "imperial")

	assert.Equal(t, 1, res.exitCode)
	assert.Contains(t, res.stderr, "services")
	assert.Equal(t, content, readFile(t, c.defaultConfig()))
}

// HEV-384: only the first YAML document was checked for unknown settings, so
// config set replaced a file whose other settings are in a later document.
func TestConfigSetRefusesFileWithMoreThanOneDocument(t *testing.T) {
	for name, content := range map[string]string{
		"empty first document":            "---\n# c\n---\nservices: {}\n",
		"hevycli settings first":          "api:\n  key: file-key\n---\nservices: {}\n",
		"hevycli settings in both":        "api:\n  key: file-key\n---\ndisplay:\n  units: metric\n",
		"later document that is not YAML": "api:\n  key: file-key\n---\nservices: [\n",
	} {
		t.Run(name, func(t *testing.T) {
			c := newCLI(t, defaultURL)
			other := filepath.Join(t.TempDir(), "other.yml")
			require.NoError(t, os.WriteFile(other, []byte(content), 0o600))

			res := c.run("config", "set", "units", "imperial", "--config", other, "-o", "json")

			assertErrorCode(t, res, "INVALID_INPUT")
			assert.Contains(t, res.stderr, other)
			assert.Contains(t, res.stderr, "more than one YAML document")
			assert.Equal(t, content, readFile(t, other))
		})
	}
}

// Every spelling of a setting that hevycli reads is one it knows.
func TestConfigSetAcceptsEverySettingItReads(t *testing.T) {
	for name, content := range map[string]string{
		"all settings": "api: {key: file-key, base_url: \"https://file.invalid\"}\n" +
			"display: {output_format: table, color: true, units: metric, date_format: \"2006\", time_format: \"15\"}\n",
		"upper case":                   "API:\n  Key: file-key\n",
		"dotted":                       "api.key: file-key\n",
		"empty section":                "api: {key: file-key}\ndisplay:\n",
		"empty file":                   "",
		"one document between markers": "---\napi: {key: file-key}\n...\n",
	} {
		t.Run(name, func(t *testing.T) {
			c := newCLI(t, defaultURL)
			require.NoError(t, os.WriteFile(c.defaultConfig(), []byte(content), 0o600))

			res := c.run("config", "set", "units", "imperial")

			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			got := readFile(t, c.defaultConfig())
			assert.Contains(t, got, "units: imperial")
			if content != "" {
				assert.Contains(t, got, "key: file-key")
			}
		})
	}
}

// HEV-85: config init asked only about a file that has an API key or does not
// load, and replaced any other without a question.
func TestConfigInitAsksBeforeReplacingAnyFile(t *testing.T) {
	for name, content := range map[string]string{
		"another program's file":     "services:\n  web:\n    image: nginx\n",
		"hevycli config without key": "display:\n  color: false\n  date_format: 02/01/2006\n",
		"empty file":                 "",
	} {
		t.Run(name, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, emptyWorkouts))
			c := newCLI(t, defaultURL)
			c.env = []string{"HEVYCLI_API_KEY=env-key", "HEVYCLI_API_BASE_URL=" + server.URL}
			// "n" to the question; without one, it is taken as the API key.
			c.stdin = "n\nmetric\ntable\n"
			other := filepath.Join(t.TempDir(), "other.yml")
			require.NoError(t, os.WriteFile(other, []byte(content), 0o600))

			res := c.run("config", "init", "--config", other)

			assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			assert.Contains(t, res.stdout, "Do you want to overwrite it?")
			assert.Contains(t, res.stdout, "Configuration unchanged.")
			assert.Equal(t, content, readFile(t, other))
			assert.Empty(t, server.requestKeys())
		})
	}
}
