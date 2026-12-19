package config

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runConfigCommand runs `config <args...>` with HOME unset, in an empty
// working directory, and returns what the command printed to stdout and the
// error it returned.
func runConfigCommand(t *testing.T, args ...string) (string, error) {
	t.Helper()
	t.Setenv("HOME", "")
	t.Chdir(t.TempDir())

	r, w, err := os.Pipe()
	require.NoError(t, err)
	stdout := os.Stdout
	os.Stdout = w
	t.Cleanup(func() { os.Stdout = stdout })

	Cmd.SilenceErrors, Cmd.SilenceUsage = true, true
	Cmd.SetArgs(args)
	runErr := Cmd.Execute()

	require.NoError(t, w.Close())
	os.Stdout = stdout
	out, err := io.ReadAll(r)
	require.NoError(t, err)
	return string(out), runErr
}

// assertOneClearError checks that the error names the problem once, without
// a second "failed to create config directory" prefix in front of it.
func assertOneClearError(t *testing.T, err error) {
	t.Helper()
	require.Error(t, err)
	msg := err.Error()
	assert.True(t, strings.HasPrefix(msg, "cannot locate the config directory: "),
		"error should start with the reason, got %q", msg)
	assert.NotContains(t, msg, "failed to create config directory")
}

func TestConfigInitWithoutHomeGivesOneClearErrorAndNoBanner(t *testing.T) {
	out, err := runConfigCommand(t, "init")

	assertOneClearError(t, err)
	assert.Empty(t, out, "config init should print nothing before failing")
}

func TestConfigSetWithoutHomeGivesOneClearError(t *testing.T) {
	_, err := runConfigCommand(t, "set", "units", "imperial")

	assertOneClearError(t, err)
}
