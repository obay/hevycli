package prompt

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
)

// HEV-617: the prompt was never lower than 11 lines, so in a shorter terminal its
// title scrolled off. The title and the typed text must stay on screen.
func TestTextInputFitsShortTerminals(t *testing.T) {
	for _, width := range []int{120, 80, 30, 20, 19, 7} {
		for height := 2; height <= 30; height++ {
			size := tea.WindowSizeMsg{Width: width, Height: height}
			for name, msgs := range map[string][]tea.Msg{
				"opened":  {size, typed("Push")},
				"resized": {tea.WindowSizeMsg{Width: 80, Height: 40}, typed("Push"), size},
			} {
				t.Run(fmt.Sprintf("%s %dx%d", name, width, height), func(t *testing.T) {
					shown := onScreen(openFolderName(msgs...), width)
					requireFits(t, shown, height)
					assert.Contains(t, shown, "Create")
					assert.Contains(t, shown, "Push")
				})
			}
		}
	}
}

// A short terminal loses the parts that matter least first, and a taller one
// gets them back.
func TestTextInputKeepsItsPartsWhereTheyFit(t *testing.T) {
	type part struct {
		text string
		rows int // the lowest terminal that shows it
	}
	for width, parts := range map[int][]part{
		80: {{"╭", 5}, {"esc cancel", 3}, {"Create Folder", 2}, {"> Push", 1}},
		// The help takes two lines in the box, and one without it.
		30: {{"╭", 6}, {"esc cancel", 3}, {"Create Folder", 2}, {"> Push", 1}},
	} {
		m := openFolderName(typed("Push"))
		for height := 1; height <= 14; height++ {
			m, _ = m.Update(tea.WindowSizeMsg{Width: width, Height: height})
			shown := onScreen(m, width)
			requireFits(t, shown, height)
			for _, part := range parts {
				assert.Equal(t, height >= part.rows, strings.Contains(shown, part.text), "%q at %dx%d:\n%s", part.text, width, height, shown)
			}
		}
	}
}

// Without the box the typed text gets the columns that the box took.
func TestTextInputUsesTheWholeWidthWithoutItsBox(t *testing.T) {
	const text = "a name of 24 characters."
	for height, want := range map[int]bool{24: false, 3: true} {
		m := openFolderName(tea.WindowSizeMsg{Width: 28, Height: height}, typed(text))
		assert.Equal(t, want, strings.Contains(onScreen(m, 28), text), "%d rows:\n%s", height, m.View())
	}
}

// A terminal with room for every part, or with no size, shows them all.
func TestTextInputKeepsItsEmptyLinesWhereTheyFit(t *testing.T) {
	for height, want := range map[int]int{0: 11, 11: 11, 24: 11, 10: 7, 7: 7, 6: 5} {
		width := 80
		if height == 0 {
			width = 0
		}
		m := openFolderName(tea.WindowSizeMsg{Width: width, Height: height})
		assert.Len(t, strings.Split(m.View(), "\n"), want, "%d rows:\n%s", height, m.View())
	}
}
