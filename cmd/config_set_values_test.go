package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// HEV-76: config set base-url saved any value, and every API command then
// failed with NETWORK_ERROR.
func TestConfigSetRejectsBaseURLThatCannotWork(t *testing.T) {
	for _, value := range []string{
		"not-a-url",
		"api.hevyapp.com/v1",
		"localhost:8080",
		"ftp://api.hevyapp.com/v1",
		"https://",
		"https:///v1",
		"http://:8080",
		"https://api.hevyapp.com:port/v1",
		"https://api.hevyapp.com/v1?a=b", // request paths are appended to it
		"https://api.hevyapp.com/v1#top",
		" ",
		" https://api.hevyapp.com/v1",
		"https://api.hevyapp.com/v1 ", // requests would go to /v1%20/...
		"https://api.hevyapp.com/v 1",
		"https://api.hevyapp.com/v1\u00a0",
		"https://api.hevyapp.com:65536/v1",
	} {
		t.Run(value, func(t *testing.T) {
			t.Parallel()
			c := newCLI(t, defaultURL)
			before := readFile(t, c.defaultConfig())

			res := c.run("config", "set", "base-url", value)

			assert.Equal(t, 1, res.exitCode, "stdout: %s", res.stdout)
			assert.Contains(t, res.stderr, "invalid base URL")
			assert.Contains(t, res.stderr, "http:// or https://")
			assert.Equal(t, before, readFile(t, c.defaultConfig()), "the config file changed")
		})
	}
}

func TestConfigSetSavesUsableBaseURL(t *testing.T) {
	for _, value := range []string{
		"https://proxy.example.invalid/v1",
		"http://localhost:8080",
		"http://[::1]:8080/v1",
	} {
		t.Run(value, func(t *testing.T) {
			t.Parallel()
			c := newCLI(t, defaultURL)

			res := c.run("config", "set", "base-url", value)

			assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			assert.Contains(t, readFile(t, c.defaultConfig()), "base_url: "+value+"\n")
		})
	}
}

// An empty base-url stays allowed: it means the default API.
func TestConfigSetEmptyBaseURLMeansDefault(t *testing.T) {
	c := newCLI(t, defaultURL)

	res := c.run("config", "set", "base-url", "")
	assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)

	res = c.run("config", "show")
	assert.Contains(t, res.stdout, "base_url: https://api.hevyapp.com/v1")
}

// HEV-76: config set color saved false for any value it did not know.
func TestConfigSetRejectsUnknownColor(t *testing.T) {
	for _, value := range []string{"maybe", "ture", "2", ""} {
		t.Run(value, func(t *testing.T) {
			t.Parallel()
			c := newCLI(t, defaultURL)
			before := readFile(t, c.defaultConfig())

			res := c.run("config", "set", "color", value)

			assert.Equal(t, 1, res.exitCode, "stdout: %s", res.stdout)
			assert.Contains(t, res.stderr, "invalid color")
			assert.Contains(t, res.stderr, "must be true or false")
			assert.Equal(t, before, readFile(t, c.defaultConfig()), "the config file changed")
		})
	}
}

func TestConfigSetSavesColor(t *testing.T) {
	for value, want := range map[string]string{
		"true": "true", "1": "true", "yes": "true", "on": "true", "TRUE": "true",
		"false": "false", "0": "false", "no": "false", "off": "false", "False": "false",
	} {
		t.Run(value, func(t *testing.T) {
			t.Parallel()
			c := newCLI(t, defaultURL)

			res := c.run("config", "set", "color", value)

			assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			assert.Contains(t, readFile(t, c.defaultConfig()), "color: "+want+"\n")
		})
	}
}
