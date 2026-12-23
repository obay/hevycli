package exercise

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
