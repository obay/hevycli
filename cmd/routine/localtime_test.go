package routine

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/config"
	"github.com/obay/hevycli/internal/output"
)

// withLocal pins time.Local for the duration of a test, so the result does
// not depend on the timezone of the machine running it.
func withLocal(t *testing.T, loc *time.Location) {
	t.Helper()
	orig := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = orig })
}

// captureStdout returns what fn writes to os.Stdout.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	require.NoError(t, err)
	orig := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = orig }()

	fn()

	require.NoError(t, w.Close())
	var buf bytes.Buffer
	_, err = io.Copy(&buf, r)
	require.NoError(t, err)
	return buf.String()
}

// A routine as the Hevy API returns it: timestamps in UTC. 23:30 UTC on
// Aug 31 is Sep 1 in Tokyo, so a missing conversion shows the wrong day.
const utcRoutineJSON = `{
  "id": "b459cba5-cd6d-463c-abd6-54f8eafcadcb",
  "title": "Push Day",
  "folder_id": 42,
  "updated_at": "2026-08-31T23:30:00Z",
  "created_at": "2026-07-31T22:15:00Z",
  "exercises": []
}`

func utcRoutine(t *testing.T) api.Routine {
	t.Helper()
	var r api.Routine
	require.NoError(t, json.Unmarshal([]byte(utcRoutineJSON), &r))
	return r
}

var jst = time.FixedZone("JST", 9*60*60)

func TestRoutineList_ShowsUpdatedInLocalTimezone(t *testing.T) {
	withLocal(t, jst)

	table := routineTable([]api.Routine{utcRoutine(t)}, config.DefaultConfig())

	require.Len(t, table.Rows(), 1)
	assert.Equal(t, "2026-09-01", table.Rows()[0][4])
}

func TestRoutineGet_ShowsCreatedAndUpdatedInLocalTimezone(t *testing.T) {
	withLocal(t, jst)

	r := utcRoutine(t)
	formatter := output.NewFormatter(output.Options{Format: output.FormatTable, NoColor: true})
	out := captureStdout(t, func() {
		printRoutineDetails(&r, cmdutil.Printer{Format: output.FormatTable, Formatter: formatter, Config: config.DefaultConfig()})
	})

	assert.Contains(t, out, "Created: 2026-08-01\n")
	assert.Contains(t, out, "Updated: 2026-09-01\n")
}

func TestRoutineJSON_KeepsUTCTimestamps(t *testing.T) {
	withLocal(t, jst)

	formatter := output.NewFormatter(output.Options{Format: output.FormatJSON})
	out, err := formatter.Format(utcRoutine(t))
	require.NoError(t, err)

	assert.Contains(t, out, `"updated_at": "2026-08-31T23:30:00Z"`)
	assert.Contains(t, out, `"created_at": "2026-07-31T22:15:00Z"`)
}
