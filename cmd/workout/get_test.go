package workout

import (
	"bytes"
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

// The Hevy API returns start_time in UTC. 23:30 UTC on Aug 31 is 08:30 on
// Sep 1 in Tokyo, so a missing conversion shows up as the wrong day and hour.
func utcWorkout() *api.Workout {
	start := time.Date(2026, 8, 31, 23, 30, 0, 0, time.UTC)
	return &api.Workout{
		ID:        "w1",
		Title:     "Morning Push",
		StartTime: start,
		EndTime:   start.Add(time.Hour),
	}
}

func TestPrintWorkoutDetails_ShowsStartTimeInLocalTimezone(t *testing.T) {
	withLocal(t, time.FixedZone("JST", 9*60*60))

	cfg := config.DefaultConfig()
	formatter := output.NewFormatter(output.Options{Format: output.FormatTable, NoColor: true})

	out := captureStdout(t, func() {
		printWorkoutDetails(utcWorkout(), cmdutil.Printer{Format: output.FormatTable, Formatter: formatter, Config: cfg})
	})

	assert.Contains(t, out, "Date: 2026-09-01 08:30\n")
}

func TestWorkoutJSON_KeepsUTCStartTime(t *testing.T) {
	withLocal(t, time.FixedZone("JST", 9*60*60))

	formatter := output.NewFormatter(output.Options{Format: output.FormatJSON})

	out, err := formatter.Format(utcWorkout())
	require.NoError(t, err)

	assert.Contains(t, out, `"start_time": "2026-08-31T23:30:00Z"`)
}
