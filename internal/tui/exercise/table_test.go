package exercise

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-71: the exercise list table must let the user pick the last template, in
// the fewest requests the API allows.
func TestTableModelSelectsTemplateOnLastPage(t *testing.T) {
	client, pageSizes := newTemplateServer(t, 620)

	var m tea.Model = NewTableModel(client)
	m, _ = m.Update(m.Init()())
	assert.Contains(t, m.View(), "620 exercise(s)")

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnd})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	selected := m.(TableModel).GetResult().Selected
	require.NotNil(t, selected, "the last template is selectable")
	assert.Equal(t, "T620", selected.ID)
	assert.Equal(t, []int{100, 100, 100, 100, 100, 100, 100}, *pageSizes)
}

// HEV-137, HEV-163: titles are cut by visible characters, so a cut never leaves half an
// accented letter or emoji, and only titles over 38 columns are cut.
func TestTableModelCutsLongTitlesByCharacter(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  string
	}{
		{"accented, 39 characters", strings.Repeat("é", 39), strings.Repeat("é", 35) + "..."},
		{"emoji at the cut", strings.Repeat("a", 33) + "💪💪💪💪💪", strings.Repeat("a", 33) + "💪..."},
		{"flag at the cut", strings.Repeat("a", 34) + "🇨🇦🇨🇦🇨🇦", strings.Repeat("a", 34) + "..."},
		{"separate accents that fit", strings.Repeat("e\u0301", 38), strings.Repeat("e\u0301", 38)},
		{"double-width characters", strings.Repeat("腕", 38), strings.Repeat("腕", 17) + "..."},
		{"accented, 38 characters", strings.Repeat("é", 38), strings.Repeat("é", 38)},
		{"ASCII, 39 characters", strings.Repeat("a", 39), strings.Repeat("a", 35) + "..."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m tea.Model = NewTableModel(nil)
			m, _ = m.Update(tableExercisesLoadedMsg{exercises: []api.ExerciseTemplate{{ID: "T1", Title: tt.title}}})
			// The trailing space is the column's padding: nothing follows the title.
			assert.Contains(t, m.View(), " "+tt.want+" ")
		})
	}
}
