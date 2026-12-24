package cmd

import (
	"encoding/json"
	"net/http"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-57: the help promised a max volume record that was never shown. The
// record types in the help are the ones the command returns, no more, no less.
func TestStatsRecordsHelpListsTheRecordTypesShown(t *testing.T) {
	helpText := map[string]string{ // record_type in JSON: its line in the help
		"weight":        "Max weight lifted",
		"estimated_1rm": "Estimated 1RM (one-rep max)",
	}
	// Two sets, so weight, 1RM and session volume all have a value.
	server := newFakeAPI(t, respond(http.StatusOK, `{"page":1,"page_count":1,"workouts":[{"id":"w1","title":"Legs",`+
		`"start_time":"2024-01-01T10:00:00Z","end_time":"2024-01-01T11:00:00Z","exercises":[`+
		`{"title":"Squat","sets":[{"type":"normal","weight_kg":100,"reps":5},{"type":"normal","weight_kg":90,"reps":8}]}]}]}`))
	cli := newCLI(t, server.URL)

	res := cli.run("stats", "records", "-o", "json")
	require.Zero(t, res.exitCode, res.stderr)
	var got struct {
		PersonalRecords []struct {
			RecordType string `json:"record_type"`
		} `json:"personal_records"`
	}
	require.NoError(t, json.Unmarshal([]byte(res.stdout), &got), res.stdout)
	var shown []string
	for _, r := range got.PersonalRecords {
		require.Contains(t, helpText, r.RecordType, "add the new record type to this test and to the help")
		shown = append(shown, helpText[r.RecordType])
	}

	help := cli.run("stats", "records", "--help")
	require.Zero(t, help.exitCode, help.stderr)
	var promised []string
	for _, m := range regexp.MustCompile(`(?m)^  - (.+)$`).FindAllStringSubmatch(help.stdout, -1) {
		promised = append(promised, m[1])
	}

	assert.ElementsMatch(t, shown, promised)
}
