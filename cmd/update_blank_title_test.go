package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWorkoutUpdateRefusesBlankTitle(t *testing.T) {
	const wantErr = "workout title cannot be empty"
	named := inputFile(t, `{"workout":{"title":"Leg Day","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","is_private":true,"exercises":[]}}`)
	blank := inputFile(t, `{"workout":{"title":"   ","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","is_private":true,"exercises":[]}}`)
	missing := inputFile(t, `{"workout":{"start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","is_private":true,"exercises":[]}}`)

	t.Run("file", func(t *testing.T) {
		assertTitleRefused(t, wantErr, "workout", "update", "w1", "--file", blank)
	})
	t.Run("file without a title", func(t *testing.T) {
		assertTitleRefused(t, wantErr, "workout", "update", "w1", "--file", missing)
	})
	t.Run("flag over file", func(t *testing.T) {
		assertTitleRefused(t, wantErr, "workout", "update", "w1", "--file", named, "--title", "   ")
	})
}

func TestWorkoutUpdateTrimsTitle(t *testing.T) {
	file := inputFile(t, `{"workout":{"title":" Leg Day  ","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","is_private":true,"exercises":[]}}`)

	assert.Equal(t, "Leg Day", sentTitle(t, "workout", "workout", "update", "w1", "--file", file))
	assert.Equal(t, "Arm Day", sentTitle(t, "workout", "workout", "update", "w1", "--file", file, "--title", " Arm Day "))
}

func TestRoutineUpdateRefusesBlankTitle(t *testing.T) {
	const wantErr = "routine title cannot be empty"
	named := inputFile(t, `{"routine":{"title":"Push Day","exercises":[]}}`)
	blank := inputFile(t, `{"routine":{"title":"   ","exercises":[]}}`)
	missing := inputFile(t, `{"routine":{"exercises":[]}}`)

	t.Run("file", func(t *testing.T) {
		assertTitleRefused(t, wantErr, "routine", "update", "r1", "--file", blank)
	})
	t.Run("file without a title", func(t *testing.T) {
		assertTitleRefused(t, wantErr, "routine", "update", "r1", "--file", missing)
	})
	t.Run("flag over file", func(t *testing.T) {
		assertTitleRefused(t, wantErr, "routine", "update", "r1", "--file", named, "--title", "   ")
	})
}

func TestRoutineUpdateTrimsTitle(t *testing.T) {
	file := inputFile(t, `{"routine":{"title":" Push Day  ","exercises":[]}}`)

	assert.Equal(t, "Push Day", sentTitle(t, "routine", "routine", "update", "r1", "--file", file))
	assert.Equal(t, "Pull Day", sentTitle(t, "routine", "routine", "update", "r1", "--file", file, "--title", " Pull Day "))
}
