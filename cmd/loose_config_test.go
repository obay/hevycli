package cmd

import (
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const looseConfigWarning = "Warning: other users on this computer may be able to read the API key"

func skipWithoutPermissionBits(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no owner, group and other permission bits")
	}
}

// HEV-106: a config file that holds the API key and that group or others can
// read is reported on stderr, with the command that fixes it. Standard output
// is the same as for a private file.
func TestLooseConfigFileWarns(t *testing.T) {
	skipWithoutPermissionBits(t)
	server := newFakeAPI(t, respond(http.StatusOK, `{"workout_count":7}`))

	tests := []struct {
		name string
		mode os.FileMode
		key  string // in the file
		env  []string
		args []string
		want bool
	}{
		{name: "others can read", mode: 0o604, key: "file-key", want: true},
		{name: "group can read", mode: 0o640, key: "file-key", want: true},
		{name: "key in use comes from the environment", mode: 0o644, key: "file-key", env: []string{"HEVYCLI_API_KEY=env-key"}, want: true},
		{name: "private", mode: 0o600, key: "file-key"},
		{name: "read-only for the owner", mode: 0o400, key: "file-key"},
		{name: "no key in the file", mode: 0o644, key: `""`, env: []string{"HEVYCLI_API_KEY=env-key"}},
		{name: "quiet", mode: 0o644, key: "file-key", args: []string{"--quiet"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newCLI(t, server.URL)
			c.env = tt.env
			path := c.defaultConfig()
			writeConfig(t, path, tt.key, server.URL)
			args := append([]string{"workout", "count", "-o", "json"}, tt.args...)
			private := c.run(args...)
			require.Equal(t, 0, private.exitCode, "stderr: %s", private.stderr)
			require.NoError(t, os.Chmod(path, tt.mode)) // whatever the umask

			res := c.run(args...)

			assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			assert.Equal(t, private.stdout, res.stdout)
			if tt.want {
				assert.Contains(t, res.stderr, looseConfigWarning)
				assert.Contains(t, res.stderr, "chmod 600 '"+path+"'")
				assert.NotContains(t, res.stderr, tt.key)
			} else {
				assert.Empty(t, res.stderr)
			}
		})
	}
}

// Every command that uses the key warns, once. config init and config set are
// left out: they make the file private when they save it.
func TestLooseConfigFileWarnsOncePerCommand(t *testing.T) {
	skipWithoutPermissionBits(t)
	server := newFakeAPI(t, respond(http.StatusUnauthorized, `{}`))
	lines := map[string][]string{"config show": {"config", "show"}}
	for path := range apiCommands {
		if path != "config init" && path != "config set" {
			lines[path] = commandLine(t, path)
		}
	}
	for path, args := range lines {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			c := newCLI(t, server.URL)
			require.NoError(t, os.Chmod(c.defaultConfig(), 0o644))

			res := c.run(args...)

			assert.Equal(t, 1, strings.Count(res.stderr, looseConfigWarning), "stderr: %s", res.stderr)
			assert.NotContains(t, res.stdout, looseConfigWarning)
		})
	}
}

// The warning names the --config file, quoted so that the command can be
// pasted into a shell.
func TestLooseConfigFlagFileWarns(t *testing.T) {
	skipWithoutPermissionBits(t)
	c := newCLI(t, defaultURL)
	other := filepath.Join(t.TempDir(), "Ann's config.yaml")
	writeConfig(t, other, "other-key", defaultURL)
	require.NoError(t, os.Chmod(other, 0o644))

	res := c.run("config", "show", "--config", other)

	assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	assert.Contains(t, res.stderr, "chmod 600 '"+strings.ReplaceAll(other, "'", `'\''`)+"'")
}
