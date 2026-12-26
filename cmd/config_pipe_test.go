package cmd

import (
	"os"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
)

// HEV-362: hevycli read the --config file twice. A pipe, such as
// --config <(op inject ...), gives its content only once, so the second read
// found an empty file and the settings in it were ignored without an error.
// These tests pass the pipe that the child has as its standard input.

func newPipeCLI(t *testing.T, config string) *cli {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no /dev/stdin")
	}
	c := newCLI(t, defaultURL)
	c.stdin = config
	return c
}

func TestConfigFromPipeIsUsed(t *testing.T) {
	server := newFakeAPI(t, respond(200, `{"workout_count": 42}`))
	c := newPipeCLI(t, "api:\n  key: pipe-key\n  base_url: "+server.URL+"\ndisplay:\n  output_format: json\n")

	res := c.run("workout", "count", "--config", "/dev/stdin")

	assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	assert.Contains(t, res.stdout, "42")
	assert.Equal(t, []string{"pipe-key"}, server.requestKeys())
	// Above all no advice to chmod the pipe, whose mode is not the user's.
	assert.Empty(t, res.stderr)
}

func TestInvalidConfigFromPipeIsAnError(t *testing.T) {
	c := newPipeCLI(t, "api: [")

	res := c.run("config", "show", "-o", "json", "--config", "/dev/stdin")

	assertErrorCode(t, res, "INVALID_INPUT")
}

// On macOS, opening /dev/stdin continues where the last read of it stopped,
// so a file redirected to it can be read only once too.
func TestConfigFromRedirectedFileIsUsed(t *testing.T) {
	server := newFakeAPI(t, respond(200, `{"workout_count": 42}`))
	c := newPipeCLI(t, "")
	other := t.TempDir() + "/other.yaml"
	writeConfig(t, other, "other-key", server.URL)
	f, err := os.Open(other)
	assert.NoError(t, err)
	defer f.Close()
	c.stdinFile = f

	res := c.run("workout", "count", "-o", "json", "--config", "/dev/stdin")

	assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	assert.Equal(t, []string{"other-key"}, server.requestKeys())
}

// HEV-388: nothing can be saved in a pipe. On Linux config set wrote the
// settings, API key included, into the pipe, where they were lost, and said it
// had succeeded.
func TestConfigSetRefusesPipe(t *testing.T) {
	c := newPipeCLI(t, "api:\n  key: pipe-key\n")

	res := c.run("config", "set", "units", "imperial", "--config", "/dev/stdin", "-o", "json")

	assertRefusesPipe(t, res)
}

func TestConfigInitRefusesPipeBeforeAsking(t *testing.T) {
	c := newPipeCLI(t, "api:\n  key: pipe-key\n")

	res := c.run("config", "init", "--config", "/dev/stdin", "-o", "json")

	assertRefusesPipe(t, res)
}

func assertRefusesPipe(t *testing.T, res cliResult) {
	t.Helper()
	assert.Empty(t, res.stdout)
	assertErrorCode(t, res, "INVALID_INPUT")
	assert.Contains(t, res.stderr, "/dev/stdin is a pipe")
}
