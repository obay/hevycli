package cmd

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// HEV-710: each way to turn the colour off works for every command, for results and for
// errors, and takes away nothing but the colour.
func TestColorCanBeTurnedOff(t *testing.T) {
	inColor := map[string]bool{"workout list": true, "workout get": true, "workout events": true, "routine list": true,
		"routine get": true, "exercise list": true, "exercise search": true, "folder list": true}
	for _, command := range allCommands(rootCmd) {
		for _, run := range axiRuns[command] {
			t.Run(command+"/"+run.name, func(t *testing.T) {
				t.Parallel()
				c := run.withTOON(t)
				args := run.arguments(t, command)
				start := func(flag, variable string) string {
					c.env = []string{cliColorEnv + "=1", "CLICOLOR_FORCE=1", "TERM=xterm-256color", "NO_COLOR=", variable}
					res := c.start(append(args, strings.Fields(flag)...)...)
					return res.stdout + res.stderr
				}

				colored := start("-o=table", "HEVYCLI_COLOR=true")

				if run.name == "result" && inColor[command] {
					assert.Contains(t, colored, "\x1b")
				}
				text := regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(colored, "")
				assert.Equal(t, text, start("-o=table --no-color", "HEVYCLI_COLOR=true"))
				assert.Equal(t, text, start("-o=table", "HEVYCLI_NO_COLOR=1"))
				assert.Equal(t, text, start("-o=table", "NO_COLOR=1"))
				// With the setting, the cells of a table have no space around them either, as always.
				assert.NotContains(t, start("-o=table", "HEVYCLI_COLOR=false"), "\x1b")
				assert.Equal(t, strings.Contains(colored, "\x1b"), strings.Contains(start("-o=table --no-color=false", "HEVYCLI_COLOR=false"), "\x1b"))
			})
		}
	}
}
