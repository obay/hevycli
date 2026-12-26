package prompt

import (
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-122: a prompt must draw and take an answer at any terminal size. A
// scripted pseudo-terminal that has no size reports 0 columns and 0 rows.
func TestPromptsWorkInTinyTerminals(t *testing.T) {
	options := []SelectOption{{ID: "1", Title: "Legs"}, {ID: "2", Title: "Pull day"}}

	for width := range 25 {
		for _, height := range []int{0, 1, 24} {
			size := tea.WindowSizeMsg{Width: width, Height: height}
			t.Run(fmt.Sprintf("%dx%d", width, height), func(t *testing.T) {
				t.Run("text", func(t *testing.T) {
					m := answer(t, newTextInputModel("Date format", "2006-01-02", "enter save"), size, "02 Jan 2006")
					assert.Equal(t, "02 Jan 2006", m.(textInputModel).value)
				})
				t.Run("select", func(t *testing.T) {
					m := answer(t, newSelectModel("Units", options, "enter select"), size, "")
					require.NotNil(t, m.(selectModel).selected)
					assert.Equal(t, "1", m.(selectModel).selected.ID)
				})
				t.Run("search", func(t *testing.T) {
					loaded, _ := newSearchSelectModel(SearchSelectConfig{Placeholder: "Type to search"}).
						Update(optionsLoadedMsg{options: options})
					m := answer(t, loaded, size, "pull")
					require.NotNil(t, m.(searchSelectModel).selected)
					assert.Equal(t, "2", m.(searchSelectModel).selected.ID)
				})
			})
		}
	}
}

// answer sizes the prompt, types text and presses Enter, drawing it after each
// step as the terminal would.
func answer(t *testing.T, m tea.Model, size tea.WindowSizeMsg, text string) tea.Model {
	t.Helper()
	msgs := []tea.Msg{size}
	for _, r := range text {
		msgs = append(msgs, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	msgs = append(msgs, tea.KeyMsg{Type: tea.KeyEnter})
	for _, msg := range msgs {
		m, _ = m.Update(msg)
		require.NotPanics(t, func() { _ = m.View() }, "drawing after %v", msg)
	}
	return m
}
