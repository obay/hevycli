//go:build darwin || linux

package workout

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/tui/ttytest"
)

// HEV-491: a late reply to the colour query is not typed text, so its letter a does
// not add an exercise and none of it goes into the exercise search.
func TestSessionIgnoresLateColourReply(t *testing.T) {
	templates := []api.ExerciseTemplate{{ID: "T1", Title: "Bench Press"}}

	var result *SessionResult
	var err error
	ttytest.Run(t, func() { result, err = RunBlankSession("Push", templates) },
		ttytest.Step{Wait: "Bench Press", Keys: ttytest.ColourReply + "\r" + ttytest.ColourReply + "f"})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, result.Finished)
	assert.Len(t, result.Exercises, 1)
}
