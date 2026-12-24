package cmd

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// prdExample returns the JSON block below heading in PRD.md, as written.
func prdExample(t *testing.T, heading string) string {
	t.Helper()
	raw, err := os.ReadFile("../PRD.md")
	require.NoError(t, err)
	doc := strings.ReplaceAll(string(raw), "\r\n", "\n")

	_, section, found := strings.Cut(doc, "\n"+heading+"\n")
	require.True(t, found, "PRD.md has no heading %q", heading)
	section, _, _ = strings.Cut(section, "\n### ")
	_, block, found := strings.Cut(section, "\n```json\n")
	require.True(t, found, "%q has no JSON block", heading)
	block, _, found = strings.Cut(block, "\n```")
	require.True(t, found, "the JSON block of %q is not closed", heading)
	return block
}

// HEV-153: the API returns the workouts of the PRD example, and workout list
// must print that example exactly. A field that is invented, misnamed or
// missing in the example makes the two differ.
func TestPRDWorkoutListExampleMatchesTheOutput(t *testing.T) {
	example := prdExample(t, "### 7.2 JSON Format (Machine Readable)")
	var list struct {
		Workouts json.RawMessage `json:"workouts"`
	}
	require.NoError(t, json.Unmarshal([]byte(example), &list))
	require.NotEmpty(t, list.Workouts)
	server := newFakeAPI(t, respond(http.StatusOK,
		`{"page":1,"page_count":127,"workouts":`+string(list.Workouts)+`}`))

	res := newCLI(t, server.URL).run("workout", "list", "--limit", "1", "--output", "json")

	require.Zero(t, res.exitCode, res.stderr)
	assert.Equal(t, example, strings.TrimSpace(res.stdout))
}
