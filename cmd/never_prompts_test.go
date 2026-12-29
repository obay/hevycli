//go:build darwin || linux

package cmd

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/ttytest"
)

// terminalLimit is how long a command may run in a terminal before the test
// says that it waits for the user.
const terminalLimit = 5 * time.Second

// runInTerminal executes hevycli with args as run does, but in a terminal where
// nobody types. stdout holds all output. The test fails if hevycli does not end
// by itself.
func (c *cli) runInTerminal(args ...string) cliResult {
	c.t.Helper()
	cmd, cleanUp := c.command(args...)
	cmd.Env = append(cmd.Env, "TERM=xterm-256color")
	shown := ttytest.RunCommand(c.t, cmd, terminalLimit)
	cleanUp()
	return cliResult{exitCode: cmd.ProcessState.ExitCode(), stdout: shown}
}

// everyCommand returns root and every command below it, hidden ones too.
func everyCommand(root *cobra.Command) []*cobra.Command {
	all := []*cobra.Command{root}
	for _, sub := range root.Commands() {
		all = append(all, everyCommand(sub)...)
	}
	return all
}

// requiredFlags returns the flags that c cannot run without, each with file as
// its value.
func requiredFlags(c *cobra.Command, file string) []string {
	var flags []string
	c.Flags().VisitAll(func(f *pflag.Flag) {
		if len(f.Annotations[cobra.BashCompOneRequiredFlag]) > 0 {
			flags = append(flags, "--"+f.Name, file)
		}
	})
	return flags
}

// HEV-650: hevycli is for agents and scripts, so no command may open a screen or
// ask for anything, not even in a terminal. A command that needs an argument
// says which one is missing.
func TestNoCommandWaitsForTheUser(t *testing.T) {
	for _, command := range everyCommand(rootCmd) {
		path := strings.Fields(command.CommandPath())[1:]
		runs := [][]string{path}
		// A missing flag is an error of its own, which hides what comes after it.
		if flags := requiredFlags(command, inputFile(t, `{}`)); flags != nil {
			runs = append(runs, append(path[:len(path):len(path)], flags...))
		}
		for _, args := range runs {
			t.Run(strings.Join(append([]string{"hevycli"}, path...), " "), func(t *testing.T) {
				t.Parallel()
				server := newFakeAPI(t, respond(http.StatusOK, `{"page":1,"page_count":1}`))

				res := newCLI(t, server.URL).runInTerminal(args...)

				if strings.Contains(command.Use, "<") {
					assert.Equal(t, api.ExitGeneralError, res.exitCode, "exit code")
					assert.Regexp(t, `missing required argument|please specify a shell`, res.stdout)
				}
				assert.NotContains(t, res.stdout, "\x1b", "a terminal control sequence")
			})
		}
	}
}

// A setting named without its value is a missing argument too.
func TestConfigSetWithoutAValueIsAnError(t *testing.T) {
	res := newCLI(t, defaultURL).runInTerminal("config", "set", "date-format")

	assert.Equal(t, api.ExitGeneralError, res.exitCode, "exit code")
	assert.Contains(t, res.stdout, "missing required arguments: <key> <value>")
}
