package cmd

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-128: piped or redirected output holds the results and nothing else, so
// neither stream carries the progress line, whatever number of pages it takes.
func TestExerciseSearchPipesOnlyTheResults(t *testing.T) {
	const pageCount = 3
	server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		respond(http.StatusOK, fmt.Sprintf(
			`{"page":%s,"page_count":%d,"exercise_templates":[{"id":"T%s","title":"Exercise %s"}]}`,
			page, pageCount, page, page))(w, r)
	})

	res := newCLI(t, server.URL).run("exercise", "search", "Exercise 3", "-o", "table")
	require.Equal(t, api.ExitSuccess, res.exitCode, "stderr: %s", res.stderr)

	require.Len(t, server.requestKeys(), pageCount, "the search must take several pages to show progress")
	assert.Contains(t, res.stdout, "Exercise 3")
	assert.Contains(t, res.stdout, "Found 1 exercise(s)")
	assert.NotContains(t, res.stdout, "Searching")
	assert.NotContains(t, res.stdout, "\r")
	assert.Empty(t, res.stderr)
}

// HEV-161: with --quiet, the table is the whole output. The count line under it
// is for a person, who still gets it without --quiet.
func TestExerciseSearchQuietPrintsOnlyTheTable(t *testing.T) {
	const countLine = "\nFound 1 exercise(s)\n"
	server := newFakeAPI(t, respond(http.StatusOK,
		`{"page":1,"page_count":1,"exercise_templates":[{"id":"T1","title":"Squat"}]}`))
	c := newCLI(t, server.URL)

	normal := c.run("exercise", "search", "squat", "-o", "table")
	require.Equal(t, api.ExitSuccess, normal.exitCode, "stderr: %s", normal.stderr)
	table, found := strings.CutSuffix(normal.stdout, countLine)
	require.True(t, found, "stdout: %s", normal.stdout)
	require.Contains(t, table, "Squat")

	quiet := c.run("exercise", "search", "squat", "-o", "table", "--quiet")
	require.Equal(t, api.ExitSuccess, quiet.exitCode, "stderr: %s", quiet.stderr)
	assert.Equal(t, table, quiet.stdout)
	assert.Empty(t, quiet.stderr)
}
