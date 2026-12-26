package workout

import (
	"strings"
	"testing"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"

	"github.com/obay/hevycli/internal/api"
)

// HEV-162, HEV-163: names in the exercise list are cut by visible characters, so a cut never
// leaves half an accented letter or emoji, and only names over 18 columns are
// cut.
func TestSessionExerciseListCutsLongNamesByCharacter(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  string
	}{
		{"accented, 19 characters", strings.Repeat("é", 19), strings.Repeat("é", 15) + "..."},
		{"emoji at the cut", strings.Repeat("a", 13) + "💪💪💪💪💪", strings.Repeat("a", 13) + "💪..."},
		{"flag at the cut", strings.Repeat("a", 14) + "🇨🇦🇨🇦🇨🇦", strings.Repeat("a", 14) + "..."},
		{"separate accents that fit", strings.Repeat("e\u0301", 18), strings.Repeat("e\u0301", 18)},
		{"double-width characters", strings.Repeat("腕", 18), strings.Repeat("腕", 7) + "..."},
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

// HEV-290: text stored in Hevy reaches every session screen without the control
// characters in it, which a terminal would run as escape sequences. The session
// itself keeps the text as stored, because it is saved back to Hevy.
func TestSessionScreensPrintNoControlCharacters(t *testing.T) {
	const title, exercise = "Push\x1b\u009b\nday", "Bench\x1b\a\npress"
	const notes, setType = "Slow\x1bdown\r\nthen\u009bup", "warm\x1bup"
	routine := &api.Routine{Title: title, Exercises: []api.Exercise{{
		Title: exercise,
		Notes: notes,
		Sets:  []api.Set{{SetType: setType}},
	}}}

	var m tea.Model = NewSessionFromRoutine(routine)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	live := m.View()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f")})
	finish := m.View()

	tests := []struct {
		name   string
		screen string
		want   map[string]int // cleaned text and how often the screen shows it
	}{
		{"live", live, map[string]int{
			"Push   day":    1,
			"Bench   press": 2, // exercise list and heading
			"Slow down":     1,
			"then up":       1,
			"warm up":       1,
		}},
		{"finish", finish, map[string]int{"Push   day": 1, "Bench   press": 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for text, count := range tt.want {
				assert.Equal(t, count, strings.Count(tt.screen, text), "%q in %q", text, tt.screen)
			}
			for _, r := range tt.screen {
				assert.False(t, unicode.IsControl(r) && r != '\n', "control character %q", r)
			}
		})
	}

	assert.Regexp(t, `Slow down *\n *then up`, live, "notes keep their line breaks")

	session := m.(SessionModel)
	assert.Equal(t, title, session.GetTitle())
	assert.Equal(t, exercise, session.GetExercises()[0].Template.Title)
	assert.Equal(t, notes, session.GetExercises()[0].Notes)
}
