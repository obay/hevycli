package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-388: nothing can be saved in a pipe. The default file can be one too,
// here through a link to it.
func TestConfigSetRefusesADefaultFileThatIsAPipe(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no /dev/fd")
	}
	r, w, err := os.Pipe()
	require.NoError(t, err)
	defer func() { _ = r.Close() }()
	_, err = w.WriteString("api:\n  key: pipe-key\n")
	require.NoError(t, err)
	require.NoError(t, w.Close())
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, ".hevycli", "config.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.Symlink(fmt.Sprintf("/dev/fd/%d", r.Fd()), path))

	err = setCmd.RunE(setCmd, []string{"units", "imperial"})

	assert.ErrorContains(t, err, path+" is a pipe")
}

// The error for an unknown key lists the keys that the help lists, in order.
func TestConfigSetErrorListsEveryKeyInTheHelp(t *testing.T) {
	_, list, found := strings.Cut(setCmd.Long, "Available keys:\n")
	require.True(t, found, "the help has no list of keys")
	list, _, found = strings.Cut(list, "\n\n")
	require.True(t, found, "the list of keys in the help has no end")
	var keys []string
	for _, line := range strings.Split(list, "\n") {
		keys = append(keys, strings.Fields(line)[0])
	}
	t.Setenv("HOME", t.TempDir())

	err := setCmd.RunE(setCmd, []string{"bogus", "x"})

	assert.ErrorContains(t, err, "Available keys: "+strings.Join(keys, ", "))
}

// An empty value is how to clear the saved key.
func TestConfigSetWithAnEmptyAPIKeyClearsTheKey(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, ".hevycli", "config.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte("api:\n  key: saved-key\n"), 0o600))

	require.NoError(t, setCmd.RunE(setCmd, []string{"api-key", ""}))

	saved, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.NotContains(t, string(saved), "saved-key")
}
