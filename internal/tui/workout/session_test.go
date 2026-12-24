package workout

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"

	"github.com/obay/hevycli/internal/api"
)

// HEV-162: names in the exercise list are cut by characters, so a cut never
// leaves half an accented letter or emoji, and only names over 18 characters
// are cut.
func TestSessionExerciseListCutsLongNamesByCharacter(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  string
	}{
		{"accented, 19 characters", strings.Repeat("é", 19), strings.Repeat("é", 15) + "..."},
		{"emoji at the cut", strings.Repeat("a", 14) + "💪💪💪💪💪", strings.Repeat("a", 14) + "💪..."},
		{"accented, 18 characters", strings.Repeat("é", 18), strings.Repeat("é", 18)},
		{"ASCII, 19 characters", strings.Repeat("a", 19), strings.Repeat("a", 15) + "..."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m tea.Model = NewSessionModel("Push", []ExerciseData{{Template: api.ExerciseTemplate{Title: tt.title}}})
			m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
			// "● " marks the current exercise in the list; the detail panel,
			// which shows the full name, has no such mark. The trailing space
			// is the panel's padding: nothing follows the name.
			assert.Regexp(t, `● +`+strings.ReplaceAll(tt.want, ".", `\.`)+" ", m.View())
		})
	}
}
