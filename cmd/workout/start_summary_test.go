package workout

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-624: the session runs in the terminal's alternate screen, and everything drawn
// there is gone when it closes. The closing summary must be printed after that, above
// the question whether to save the workout, and say each thing once.
func TestStartLeavesTheClosingSummaryOnTheScreen(t *testing.T) {
	left := screenAfterBlankWorkout(t, "squat\r"+"100\t5\r"+"n"+"a"+"plank\r"+"f", "no\n")

	assert.Contains(t, left, "Workout Complete!")
	assert.Contains(t, left, "Title: New Workout\n")
	assert.Contains(t, left, "Duration: 00:0")
	assert.Contains(t, left, "Exercises: 2\n")
	assert.Contains(t, left, "Sets completed: 1/7\n")
	assert.Contains(t, left, "○ Squat (Barbell) (1/4 sets)\n")
	assert.Contains(t, left, "○ Plank (0/3 sets)\n")
	assert.Equal(t, 1, strings.Count(strings.ToLower(left), "workout complete"), left)
	assert.Equal(t, 1, strings.Count(left, "Exercises:"), left)

	summary, _, asked := strings.Cut(left, "Save workout to Hevy?")
	assert.True(t, asked, left)
	assert.Contains(t, summary, "Plank", "the summary comes before the question")
}

// HEV-624: a cancelled workout has no summary.
func TestStartShowsNoSummaryOfACancelledWorkout(t *testing.T) {
	left := screenAfterBlankWorkout(t, "\x1b", "")

	assert.Contains(t, left, "Workout cancelled.")
	assert.NotContains(t, left, "Title:")
}

// screenAfterBlankWorkout runs a blank workout with a squat and a plank to choose from,
// types keys into the session and answers the question that follows it. It returns what
// the terminal still shows: everything written after the session left the alternate
// screen.
func screenAfterBlankWorkout(t *testing.T, keys, answer string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method, "nothing is saved")
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"page":1,"page_count":1,"exercise_templates":[
			{"id":"PLANK","title":"Plank","type":"duration","primary_muscle_group":"abdominals","equipment":"none"},
			{"id":"SQUAT","title":"Squat (Barbell)","type":"weight_reps","primary_muscle_group":"quadriceps","equipment":"barbell"}]}`)
	}))
	defer srv.Close()

	var terminal bytes.Buffer
	err := runWorkout(startCmd, api.NewClient("k", api.WithBaseURL(srv.URL)), strings.NewReader(answer), &terminal,
		tea.WithInput(iotest.OneByteReader(strings.NewReader(keys))), tea.WithOutput(&terminal))
	require.NoError(t, err)

	const leaveAltScreen = "\x1b[?1049l"
	at := strings.LastIndex(terminal.String(), leaveAltScreen)
	require.GreaterOrEqual(t, at, 0, "the session did not leave the alternate screen")
	return terminal.String()[at+len(leaveAltScreen):]
}
