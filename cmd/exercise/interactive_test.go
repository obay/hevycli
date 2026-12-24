package exercise

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/obay/hevycli/internal/api"
)

// HEV-91: the exercise picked in the browser is printed after the browser
// closes, so its text must not carry terminal escape sequences either.
func TestPrintSelectionReplacesControlCharacters(t *testing.T) {
	var out bytes.Buffer
	printSelection(&out, &api.ExerciseTemplate{
		ID:                 "T1\x1b[1m",
		Title:              "Leg\x1b[2Jday\u009b31m",
		PrimaryMuscleGroup: "quads\r",
		Equipment:          "bar\x07bell",
	})
	assert.Equal(t, "\nSelected exercise:\n"+
		"  ID: T1 [1m\n"+
		"  Title: Leg [2Jday 31m\n"+
		"  Primary Muscle: quads \n"+
		"  Equipment: bar bell\n", out.String())
}
