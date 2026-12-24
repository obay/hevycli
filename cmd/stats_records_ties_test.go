package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-197: records with the same value came out in random order, so --limit
// kept different ones each run. Ties go by exercise name, then weight before
// estimated 1RM, whatever order the workouts are in.
func TestStatsRecordsOrdersTies(t *testing.T) {
	// One rep, so the weight and the estimated 1RM of an exercise tie as well.
	const exercise = `{"title":%q,"sets":[{"type":"normal","weight_kg":%d,"reps":1}]}`
	exercises := []string{fmt.Sprintf(exercise, "Zercher Squat", 120)} // heaviest, so first despite its name
	want := []string{"Zercher Squat weight", "Zercher Squat estimated_1rm"}
	tied := strings.Split("GCKAIEBLHDJF", "")
	for _, name := range tied {
		exercises = append(exercises, fmt.Sprintf(exercise, name, 100))
	}
	slices.Sort(tied)
	for _, name := range tied {
		want = append(want, name+" weight", name+" estimated_1rm")
	}
	server := newFakeAPI(t, respond(http.StatusOK, `{"page":1,"page_count":1,"workouts":[{"id":"w1","title":"Full Body",`+
		`"start_time":"2024-01-01T10:00:00Z","end_time":"2024-01-01T11:00:00Z","exercises":[`+strings.Join(exercises, ",")+`]}]}`))
	cli := newCLI(t, server.URL)

	for _, limit := range []int{100, 5} { // all of them, and a cut in the middle of the ties
		t.Run(fmt.Sprintf("limit %d", limit), func(t *testing.T) {
			res := cli.run("stats", "records", "--limit", strconv.Itoa(limit), "-o", "json")

			require.Zero(t, res.exitCode, res.stderr)
			var out struct {
				PersonalRecords []struct {
					Exercise   string `json:"exercise"`
					RecordType string `json:"record_type"`
				} `json:"personal_records"`
			}
			require.NoError(t, json.Unmarshal([]byte(res.stdout), &out), res.stdout)
			var got []string
			for _, r := range out.PersonalRecords {
				got = append(got, r.Exercise+" "+r.RecordType)
			}
			assert.Equal(t, want[:min(limit, len(want))], got)
		})
	}
}
