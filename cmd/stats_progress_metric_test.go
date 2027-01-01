package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-176: an unknown --metric is an error that names the valid ones, found
// before any request. It used to fetch every workout and then say that there is
// no data for the exercise.
func TestStatsProgressRejectsAnUnknownMetric(t *testing.T) {
	for _, metric := range []string{"bogus", ""} {
		for _, format := range []string{"json", "table"} {
			t.Run("metric="+metric+" "+format, func(t *testing.T) {
				server := newFakeAPI(t, respond(http.StatusOK, twoRecords))

				res := newCLI(t, server.URL).run("stats", "progress", "Squat", "--metric", metric, "-o", format)

				want := `invalid --metric "` + metric + `": must be weight, volume, reps or 1rm`
				assert.Equal(t, api.ExitGeneralError, res.exitCode)
				assert.Empty(t, res.stdout)
				assert.Empty(t, server.requestKeys(), "requests sent")
				if format == "table" {
					assert.Equal(t, "Error: "+want+"\n", res.errorText())
					return
				}
				assertErrorCode(t, res, "INVALID_INPUT")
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

// Every metric that the help lists works.
func TestStatsProgressAcceptsEachMetric(t *testing.T) {
	for metric, want := range map[string]float64{"weight": 100, "volume": 500, "reps": 5, "1rm": 112.5} {
		t.Run(metric, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, twoRecords))

			res := newCLI(t, server.URL).run("stats", "progress", "Squat", "--metric", metric, "-o", "json")

			require.Zero(t, res.exitCode, res.stderr)
			var got struct {
				Metric     string `json:"metric"`
				DataPoints []struct {
					Value float64 `json:"value"`
				} `json:"data_points"`
			}
			require.NoError(t, json.Unmarshal([]byte(res.stdout), &got), res.stdout)
			assert.Equal(t, metric, got.Metric)
			require.Len(t, got.DataPoints, 1)
			assert.Equal(t, want, got.DataPoints[0].Value)
		})
	}
}
