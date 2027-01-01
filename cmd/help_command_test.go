package cmd

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// HEV-221: "hevycli help" fails on a command that does not exist. cobra
// printed the usage of hevycli and exited 0, so a script read a typo as a
// success.
func TestHelpRejectsUnknownCommand(t *testing.T) {
	tests := []struct {
		args    string
		wantErr string
	}{
		{"help bogus", `unknown command "bogus" for "hevycli"`},
		{"help workuot", "unknown command \"workuot\" for \"hevycli\"\n\nDid you mean this?\n\tworkout\n"},
		{"help workout bogus", `unknown command "bogus" for "hevycli workout"`},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			c := newCLI(t, defaultURL)

			res := c.run(strings.Fields(tt.args)...)
			assert.Equal(t, 1, res.exitCode)
			assert.Empty(t, res.stdout)
			assert.Equal(t, "Error: "+tt.wantErr+"\n", res.errorText())

			assertJSONError(t, c.run(strings.Fields(tt.args+" -o json")...), tt.wantErr)
		})
	}
}

func TestHelpPrintsHelpOfKnownCommand(t *testing.T) {
	tests := []struct {
		args      string
		wantUsage string
	}{
		{"help", "hevycli [command]"},
		{"help workout", "hevycli workout [command]"},
		{"help workout list", "hevycli workout list [flags]"},
		{"help workout list -o json", "hevycli workout list [flags]"},
		// An argument of a known command is not a mistyped command.
		{"help workout get w1", "hevycli workout get "},
		{"help completion bash", "hevycli completion "},
		{"help help", "hevycli help [command]"},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			res := newCLI(t, defaultURL).run(strings.Fields(tt.args)...)
			assert.Equal(t, 0, res.exitCode)
			assert.Empty(t, res.stderr)
			assert.Contains(t, res.stdout, "  "+tt.wantUsage)
		})
	}
}
