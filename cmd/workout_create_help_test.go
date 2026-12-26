package cmd

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-429: the help offered to create a workout "with basic parameters", but
// --file is required, so a JSON file is the only way to create one.
func TestWorkoutCreateHelpOffersOnlyAJSONFile(t *testing.T) {
	server := newFakeAPI(t, respond(http.StatusOK, `{}`))
	cli := newCLI(t, server.URL)

	res := cli.run("workout", "create", "--title", "Legs", "--private")
	require.NotZero(t, res.exitCode, "a workout without --file must be refused; if it no longer is, the help must say so")
	require.Contains(t, res.stdout+res.stderr, `required flag(s) "file" not set`)

	help := cli.run("workout", "create", "--help")
	require.Zero(t, help.exitCode, help.stderr)
	summary, _, _ := strings.Cut(help.stdout, "\n")
	assert.Equal(t, "Create a new workout from a JSON file.", summary)
}
