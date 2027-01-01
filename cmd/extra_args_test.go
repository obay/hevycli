package cmd

import (
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// commandsWithoutArgs returns the path below c of every command whose usage
// line names no argument, such as "workout list".
func commandsWithoutArgs(c *cobra.Command) []string {
	var paths []string
	for _, sub := range c.Commands() {
		if sub.HasSubCommands() {
			paths = append(paths, commandsWithoutArgs(sub)...)
		} else if !strings.ContainsAny(sub.Use, "<[") && !sub.Hidden { // a hidden one was removed
			paths = append(paths, strings.TrimPrefix(sub.CommandPath(), "hevycli "))
		}
	}
	return paths
}

// HEV-118: a command that takes no arguments ran as if an extra one were not
// there, so "workout list 2026-12-01", with --since forgotten, listed
// everything and exited 0.
func TestExtraArgumentIsAnError(t *testing.T) {
	paths := commandsWithoutArgs(rootCmd)
	require.Subset(t, paths, []string{
		"workout list", "workout count", "stats summary", "version",
	})
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, `{}`))
			c := newCLI(t, server.URL)
			before, err := os.ReadFile(c.defaultConfig())
			require.NoError(t, err)

			res := c.run(append(strings.Fields(path), "2026-12-01", "more")...)

			assert.Equal(t, 1, res.exitCode)
			assert.Empty(t, res.stdout)
			assert.Equal(t, `Error: unexpected argument "2026-12-01": "hevycli `+path+
				`" takes no arguments`+"\n", res.errorText())
			assert.Empty(t, server.requestKeys(), "nothing may reach the API")
			after, err := os.ReadFile(c.defaultConfig())
			require.NoError(t, err)
			assert.Equal(t, string(before), string(after), "the config file must not change")
		})
	}
}

func TestExtraArgumentErrorIsJSONWhenAsked(t *testing.T) {
	res := newCLI(t, defaultURL).run("workout", "list", "2026-12-01", "-o", "json")

	assert.Equal(t, 1, res.exitCode)
	assert.Empty(t, res.stdout)
	assert.Contains(t, res.stderr, `unexpected argument \"2026-12-01\"`)
	assert.True(t, strings.HasPrefix(res.stderr, "{"), "stderr: %s", res.stderr)
}
