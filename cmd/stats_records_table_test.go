package cmd

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
)

// HEV-162, HEV-163: exercise names are cut by visible characters, so a cut never leaves half an
// accented letter or emoji, and only names over 32 columns are cut.
func TestStatsRecordsCutsLongNamesByCharacter(t *testing.T) {
	tests := []struct {
		name     string
		exercise string
		want     string
	}{
		{"accented, 33 characters", strings.Repeat("é", 33), strings.Repeat("é", 29) + "..."},
		{"emoji at the cut", strings.Repeat("a", 27) + "💪💪💪💪💪", strings.Repeat("a", 27) + "💪..."},
		{"flag at the cut", strings.Repeat("a", 28) + "🇨🇦🇨🇦🇨🇦", strings.Repeat("a", 28) + "..."},
		{"separate accents that fit", strings.Repeat("e\u0301", 32), strings.Repeat("e\u0301", 32)},
		{"double-width characters", strings.Repeat("腕", 32), strings.Repeat("腕", 14) + "..."},
		{"accented, 32 characters", strings.Repeat("é", 32), strings.Repeat("é", 32)},
		{"ASCII, 33 characters", strings.Repeat("a", 33), strings.Repeat("a", 29) + "..."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server := newFakeAPI(t, respond(http.StatusOK, fmt.Sprintf(`{"page":1,"page_count":1,"workouts":[{
				"id":"w1","title":"Push","start_time":"2024-12-18T12:00:00Z","end_time":"2024-12-18T13:00:00Z",
				"exercises":[{"index":0,"title":%q,"exercise_template_id":"T1",
					"sets":[{"index":0,"type":"normal","weight_kg":100,"reps":5}]}]}]}`, tt.exercise)))

			res := newCLI(t, server.URL).run("stats", "records", "-o", "table")

			assert.Zero(t, res.exitCode, "stderr: %s", res.stderr)
			// The type starts in the same place whatever the name is made of.
			gap := strings.Repeat(" ", 32-lipgloss.Width(tt.want)+2)
			assert.Contains(t, res.stdout, "\n   "+tt.want+gap+"weight ")
		})
	}
}
