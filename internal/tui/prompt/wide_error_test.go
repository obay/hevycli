package prompt

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
)

// HEV-553: a load error wider than the terminal must show whole, on several
// lines, or end in a "…" that is on screen, and must still fit the height.
func TestSearchSelectLoadErrorWiderThanTheTerminalShowsWholeOrAsCut(t *testing.T) {
	withoutSpaces := func(text string) string { return strings.Join(strings.Fields(text), "") }
	loadError := errors.New("API returned status 400: the gateway refused the request because of its headers\nlast line")

	for _, width := range []int{20, 40, 60, 80, 120} {
		for _, height := range []int{2, 3, 5, 8, 12, 40} {
			t.Run(fmt.Sprintf("%dx%d", width, height), func(t *testing.T) {
				m := openSearch(tea.WindowSizeMsg{Width: width, Height: height}, loadErrMsg{err: loadError})
				requireFits(t, m.View(), height)

				visible := onScreen(m, width)
				showsWhole := strings.Contains(withoutSpaces(visible), withoutSpaces("Error: "+loadError.Error()))
				if height == 40 {
					assert.True(t, showsWhole, "screen has room for the whole error:\n%s", visible)
				}
				assert.NotEqual(t, showsWhole, strings.Contains(visible, "…"), "either the whole error or the mark of a cut one:\n%s", visible)
			})
		}
	}
}
