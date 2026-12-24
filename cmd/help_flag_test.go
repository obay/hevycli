package cmd

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-172: --help prints the help of the command on the line, wherever it
// stands among the flags and command names. cobra used to take the word after
// it as its value, so "--help -o json" failed with: unknown command "json".
func TestHelpFlagWorksInAnyOrder(t *testing.T) {
	tests := []struct {
		args   string
		sameAs string
	}{
		{"--help -o json", "--help"},
		{"-h -o json", "--help"},
		{"--help --output json", "--help"},
		{"--help --config other.yaml", "--help"},
		{"-o json --help", "--help"},
		{"--help workout list", "workout list --help"},
		{"--help -o json workout list", "workout list --help"},
		{"workout --help -o json", "workout --help"},
		{"workout --help list", "workout list --help"},
		{"workout -h -o json list", "workout list --help"},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			c := newCLI(t, defaultURL)
			want := c.run(strings.Fields(tt.sameAs)...)
			require.Equal(t, 0, want.exitCode, "stderr: %s", want.stderr)
			require.Contains(t, want.stdout, "Usage:")

			got := c.run(strings.Fields(tt.args)...)

			assert.Equal(t, 0, got.exitCode)
			assert.Empty(t, got.stderr)
			assert.Equal(t, helpIntro(want.stdout), helpIntro(got.stdout))
		})
	}
}

// helpIntro returns help up to its flag list. That part names the command;
// the flag list can vary with the values of the flags given.
func helpIntro(help string) string {
	intro, _, _ := strings.Cut(help, "Flags:")
	return intro
}
