package cmd

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-266: under go test -cover, commands that exit at the same moment in one
// coverage directory can pick the same temporary file name, and Go prints an
// error to the stderr that tests compare. So each command gets a directory of
// its own, and its coverage still reaches the directory go test reads.
func TestCommandsDoNotShareACoverageDirectory(t *testing.T) {
	if testing.CoverMode() == "" {
		t.Skip("needs go test -cover")
	}
	shared := t.TempDir()
	t.Setenv("GOCOVERDIR", shared)
	c := newCLI(t, "http://127.0.0.1:0")
	c.env = []string{"GOCOVERDEBUG=1"} // Go prints the directory it writes to

	used := map[string]bool{shared: true}
	for range 2 {
		res := c.run("--help")
		require.Equal(t, 0, res.exitCode, res.stderr)
		dir := regexp.MustCompile(`GOCOVERDIR is (.+)`).FindStringSubmatch(res.stderr)
		require.NotNil(t, dir, res.stderr)
		assert.False(t, used[dir[1]], "a command wrote to a coverage directory already in use")
		used[dir[1]] = true
	}

	counters, err := filepath.Glob(filepath.Join(shared, "covcounters.*"))
	require.NoError(t, err)
	assert.Len(t, counters, 2, "coverage counters, one file per command")
	meta, err := filepath.Glob(filepath.Join(shared, "covmeta.*"))
	require.NoError(t, err)
	assert.Len(t, meta, 1, "coverage meta-data files")
	entries, err := os.ReadDir(shared)
	require.NoError(t, err)
	assert.Len(t, entries, 3, "nothing else is left behind")
}
