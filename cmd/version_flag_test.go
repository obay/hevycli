package cmd

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-321: --version prints what the version command prints, wherever it
// stands among the global flags. It used to fail with: unknown flag: --version.
func TestVersionFlagPrintsSameAsVersionCommand(t *testing.T) {
	tests := []struct {
		args   string
		sameAs string
	}{
		{"--version", "version"},
		{"--version -o json", "version -o json"},
		{"-o json --version", "version -o json"},
		{"--version --verbose", "version --verbose"},
		{"-v --version", "version -v"},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			c := newCLI(t, defaultURL)
			want := c.start(strings.Fields(tt.sameAs)...)
			require.Equal(t, 0, want.exitCode, "stderr: %s", want.stderr)
			require.True(t, strings.HasPrefix(want.stdout, "hevycli "+Version+"\n"), "stdout: %s", want.stdout)

			got := c.start(strings.Fields(tt.args)...)

			assert.Equal(t, 0, got.exitCode)
			assert.Empty(t, got.stderr)
			assert.Equal(t, want.stdout, got.stdout)
		})
	}
}

// The version flag must not take -v, which is short for --verbose.
func TestShortVStaysVerbose(t *testing.T) {
	res := newCLI(t, defaultURL).run("-v")

	assert.Equal(t, 0, res.exitCode)
	assert.Contains(t, res.stdout, "-v, --verbose")
	assert.Contains(t, res.stdout, "Usage:")
}
