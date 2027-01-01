package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

const twoRecords = `{"page":1,"page_count":1,"workouts":[{"id":"w1","title":"Legs","start_time":"2026-01-02T10:00:00Z",
"exercises":[{"title":"Squat","sets":[{"type":"normal","weight_kg":100,"reps":5}]}]}]}`

// HEV-125: a --limit below 1 is an error that names the flag, found before
// any request. A negative one used to panic, and 0 to report no records.
func TestStatsRecordsRejectsALimitBelowOne(t *testing.T) {
	for _, limit := range []string{"-1", "0"} {
		for _, format := range []string{"json", "table"} {
			t.Run(limit+" "+format, func(t *testing.T) {
				server := newFakeAPI(t, respond(http.StatusOK, twoRecords))

				res := newCLI(t, server.URL).run("stats", "records", "--limit", limit, "-o", format)

				want := "invalid --limit " + limit + ": must be a positive integer"
				assert.Equal(t, api.ExitGeneralError, res.exitCode)
				assert.Empty(t, res.stdout)
				assert.Empty(t, server.requestKeys(), "requests sent")
				if format == "table" {
					assert.Equal(t, "Error: "+want+"\n", res.errorText())
					return
				}
				var got struct {
					Error struct {
						Message string `json:"message"`
					} `json:"error"`
				}
				require.NoError(t, json.Unmarshal([]byte(res.stderr), &got), "stderr: %s", res.stderr)
				assert.Equal(t, want, got.Error.Message)
			})
		}
	}
}

func TestStatsRecordsLimit(t *testing.T) {
	for limit, want := range map[string]int{"1": 1, "2": 2, "3": 2} {
		t.Run(limit, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, twoRecords))

			res := newCLI(t, server.URL).run("stats", "records", "--limit", limit, "-o", "json")

			require.Zero(t, res.exitCode, res.stderr)
			var got struct {
				Records []json.RawMessage `json:"personal_records"`
			}
			require.NoError(t, json.Unmarshal([]byte(res.stdout), &got), res.stdout)
			assert.Len(t, got.Records, want)
		})
	}
}
