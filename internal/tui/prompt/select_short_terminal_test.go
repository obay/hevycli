package prompt

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
)

// openLifts returns the select prompt with many options, after msgs.
func openLifts(msgs ...tea.Msg) tea.Model {
	var m tea.Model = newSelectModel("Pick a Lift", manyOptions(), "enter select")
	for _, msg := range msgs {
		m, _ = m.Update(msg)
	}
	return m
}

// HEV-565: the prompt was never lower than 10 lines, so in a shorter terminal its
// title scrolled off. The title and the chosen option must stay on screen.
func TestSelectFitsShortTerminals(t *testing.T) {
	for _, width := range []int{120, 80, 20} {
		for height := 2; height <= 30; height++ {
			size := tea.WindowSizeMsg{Width: width, Height: height}
			for name, msgs := range map[string][]tea.Msg{
				"opened":  {size},
				"resized": {tea.WindowSizeMsg{Width: 80, Height: 40}, size},
			} {
				t.Run(fmt.Sprintf("%s %dx%d", name, width, height), func(t *testing.T) {
					m := openLifts(msgs...)
					// Far enough to leave the first page at every height.
					for range 12 {
						m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
					}
					view := m.View()
					requireFits(t, view, height)
					assert.Contains(t, view, "Pick a Lift")
					assert.Contains(t, view, "Lift 12")
				})
			}
		}
	}
}

// The filter box takes the place of the title, and must stay on screen too.
func TestSelectFitsShortTerminalsWithTheFilterBoxOpen(t *testing.T) {
	for height := 2; height <= 30; height++ {
		t.Run(fmt.Sprintf("%d rows", height), func(t *testing.T) {
			t.Parallel() // the cursor's blink takes half a second
			m := openLifts(tea.WindowSizeMsg{Width: 80, Height: height}, typed("/"))
			m, cmd := m.Update(typed("lift 07"))
			m = deliver(m, cmd)
			view := m.View()
			requireFits(t, view, height)
			assert.Contains(t, view, "Filter: lift 07")
			assert.Contains(t, view, "07", "the match")

			// The title comes back when the filter is applied.
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			view = m.View()
			requireFits(t, view, height)
			assert.Contains(t, view, "Pick a Lift")
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			if selected := m.(selectModel).selected; assert.NotNil(t, selected) {
				assert.Equal(t, "7", selected.ID)
			}
		})
	}
}

// deliver runs cmd and gives the prompt the messages it returns, as Bubble Tea
// would.
func deliver(m tea.Model, cmd tea.Cmd) tea.Model {
	if cmd == nil {
		return m
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, cmd := range batch {
			m = deliver(m, cmd)
		}
		return m
	}
	m, _ = m.Update(msg)
	return m
}

// "?" opens a key help of several lines. It must not push the title off either,
// and closing it brings back the screen as it was.
func TestSelectFitsShortTerminalsWithTheFullKeyHelp(t *testing.T) {
	for height := 2; height <= 30; height++ {
		t.Run(fmt.Sprintf("%d rows", height), func(t *testing.T) {
			m := openLifts(tea.WindowSizeMsg{Width: 80, Height: height})
			before := m.View()

			m, _ = m.Update(typed("?"))
			view := m.View()
			requireFits(t, view, height)
			assert.Contains(t, view, "Pick a Lift")
			assert.Contains(t, view, "Lift 00")
			assert.Equal(t, height >= 11, strings.Contains(view, "close help"), "full key help:\n%s", view)

			m, _ = m.Update(typed("?"))
			assert.Equal(t, before, m.View())
		})
	}
}

// A short terminal loses the parts that matter least first, and a taller one
// gets them back.
func TestSelectKeepsItsPartsWhereTheyFit(t *testing.T) {
	parts := []struct {
		text string
		rows int // the lowest terminal that shows it
	}{
		{"↑/k up", 6}, // the list's own key help
		{"1/50", 5},   // the page marker, as a number
		{"chest", 4},
		{"esc cancel", 3},
		{"Pick a Lift", 2},
		{"Lift 00", 1},
	}
	m := openLifts()
	for height := 1; height <= 14; height++ {
		// Narrow enough for a page number instead of dots, until a page has two options.
		m, _ = m.Update(tea.WindowSizeMsg{Width: 40, Height: height})
		view := m.View()
		requireFits(t, view, height)
		view = strings.Replace(view, strings.Repeat("•", 25), "1/50", 1)
		for _, part := range parts {
			assert.Equal(t, height >= part.rows, strings.Contains(view, part.text), "%q at %d rows:\n%s", part.text, height, view)
		}
	}
}
