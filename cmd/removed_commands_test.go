package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-650: a script or instructions from before the screens were removed can
// still name them. The error says that the command is gone and what to use, also
// when the command is given its old flags.
func TestRemovedCommandsNameTheReplacement(t *testing.T) {
	tests := []struct {
		args        []string
		command     string
		replacement string
	}{
		{[]string{"workout", "start"}, "workout start", "hevycli workout create"},
		{[]string{"workout", "start", "--routine", "r1", "--no-save"}, "workout start", "hevycli workout create"},
		{[]string{"routine", "builder"}, "routine builder", "hevycli routine create"},
		{[]string{"exercise", "interactive"}, "exercise interactive", "hevycli exercise search"},
		{[]string{"exercise", "i"}, "exercise interactive", "hevycli exercise search"},
		{[]string{"exercise", "browse"}, "exercise interactive", "hevycli exercise search"},
		{[]string{"config", "init"}, "config init", "hevycli config set api-key"},
	}
	for _, tt := range tests {
		for _, format := range []string{"table", "json"} {
			t.Run(tt.args[1]+"/"+format, func(t *testing.T) {
				server := newFakeAPI(t, respond(http.StatusOK, `{}`))
				c := newCLI(t, server.URL)

				res := c.run(append(tt.args[:len(tt.args):len(tt.args)], "-o", format)...)

				assert.Equal(t, api.ExitGeneralError, res.exitCode)
				assert.Empty(t, res.stdout)
				assert.Contains(t, res.stderr, "hevycli "+tt.command+" was removed")
				assert.Contains(t, res.stderr, tt.replacement)
				assert.Empty(t, server.requestKeys(), "requests sent")
				if format == "json" {
					var body struct {
						Error struct{ Code string }
					}
					require.NoError(t, json.Unmarshal([]byte(res.stderr), &body), res.stderr)
					assert.Equal(t, "INVALID_INPUT", body.Error.Code)
				}
			})
		}
	}
}

// The help lists only commands that work.
func TestHelpDoesNotListRemovedCommands(t *testing.T) {
	c := newCLI(t, defaultURL)
	for group, removed := range map[string]string{
		"workout": "start", "routine": "builder", "exercise": "interactive", "config": "init",
	} {
		res := c.run(group, "--help")
		assert.Zero(t, res.exitCode, res.stderr)
		assert.NotContains(t, helpSubcommands(res.stdout), removed)
		assert.NotContains(t, res.stdout, "hevycli "+group+" "+removed)
	}
}
