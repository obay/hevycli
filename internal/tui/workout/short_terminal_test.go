package workout

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// shortTerminalSession starts a session on an exercise with the given name, type and
// number of sets, at its middle set, with the longest help bar.
func shortTerminalSession(name, exerciseType string, sets int) tea.Model {
	template := api.ExerciseTemplate{Title: name, Type: exerciseType}
	session := NewSessionModel("Workout", []ExerciseData{{
		Template: template,
		Sets:     slices.Repeat([]SetData{{SetType: api.SetTypeNormal}}, sets),
	}})
	session.templates = []api.ExerciseTemplate{template}
	m := tea.Model(session)
	for i := 0; i < sets/2; i++ {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	return m
}

// HEV-537: Bubble Tea drops the top lines of a screen higher than the terminal. The
// workout screen fits in every terminal, however low or narrow it is.
func TestSessionFitsAShortTerminal(t *testing.T) {
	names := map[string]string{"short name": "Bench Press", "long name": strings.Repeat("Bench Press ", 10)}
	for label, name := range names {
		for _, exerciseType := range []string{"weight_reps", "distance_duration"} {
			for _, sets := range []int{0, 1, 20} {
				for _, keys := range []string{"", "x\r"} {
					t.Run(fmt.Sprintf("%s, %s, %d sets, keys %q", label, exerciseType, sets, keys), func(t *testing.T) {
						t.Parallel()
						m := typeKeys(shortTerminalSession(name, exerciseType, sets), keys)
						for _, width := range []int{1, 5, 10, 20, 40, 69, 70, 120} {
							for _, height := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 14, 18, 24} {
								m, _ = m.Update(tea.WindowSizeMsg{Width: width, Height: height})
								screen := m.View()
								require.LessOrEqual(t, lipgloss.Height(screen), height, "at %dx%d:\n%s", width, height, screen)
								if width >= 5 {
									require.Contains(t, screen, "> ", "the input field at %dx%d", width, height)
								}
							}
						}
					})
				}
			}
		}
	}
}

// HEV-537: a short terminal leaves out the parts that matter least, and only as many
// as it must. The field that the keys act on is always there.
func TestSessionShortTerminalKeepsWhatMattersMost(t *testing.T) {
	const (
		title = "Workout    Duration: 00:0"
		name  = "Bench Press"
		set   = "11    normal"
		count = " more"
		field = "Weight (kg): > "
		reps  = "Reps: > "
		help  = "esc quit"
		wrong = "Cannot read weight"
	)
	all := []string{title, name, set, count, field, reps, help, wrong}
	tests := []struct {
		height int
		keys   string
		want   []string
	}{
		{18, "", []string{title, name, set, count, field, reps, help}},
		{10, "", []string{title, name, set, count, field, reps, help}},
		{8, "", []string{title, name, set, field, reps, help}},
		{7, "", []string{title, name, field, reps, help}},
		{5, "", []string{title, name, field, reps, help}},
		{4, "", []string{title, name, field, reps}},
		{3, "", []string{title, name, field, reps}},
		{2, "", []string{name, field, reps}},
		{1, "", []string{field, reps}},
		{11, "x\r", []string{title, name, set, count, field, reps, help, wrong}},
		{6, "x\r", []string{title, name, field, reps, help, wrong}},
		{4, "x\r", []string{title, name, field, reps, wrong}},
		{2, "x\r", []string{field, reps, wrong}},
		{1, "x\r", []string{field}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d rows, keys %q", tt.height, tt.keys), func(t *testing.T) {
			// At 69 columns there is no exercise list, which has the name too.
			session := shortTerminalSession(name, "weight_reps", 21).(SessionModel)
			session.templates = nil // for a help bar of two lines
			m, _ := session.Update(tea.WindowSizeMsg{Width: 69, Height: tt.height})
			screen := typeKeys(m, tt.keys).View()
			for _, part := range all {
				if slices.Contains(tt.want, part) {
					assert.Contains(t, screen, part)
				} else {
					assert.NotContains(t, screen, part)
				}
			}
			assert.LessOrEqual(t, lipgloss.Height(screen), tt.height, "the screen must not be higher than the terminal:\n%s", screen)
		})
	}
}
