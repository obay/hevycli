package prompt

import (
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
)

// HEV-558: the list counted too few lines for its title, page dots and key help,
// so its last option was on a second page. Until the terminal reports its size,
// and in one that has none, up to 5 options must all be on the first page.
func TestSelectShowsAllOfAFewOptionsWithoutATerminalSize(t *testing.T) {
	for options := 1; options <= 5; options++ {
		for name, msgs := range map[string][]tea.Msg{
			"no report":   nil,
			"reports 0x0": {tea.WindowSizeMsg{}},
		} {
			t.Run(fmt.Sprintf("%d options, %s", options, name), func(t *testing.T) {
				view := openSelectWith(options, msgs...).View()
				for _, option := range manyOptions()[:options] {
					assert.Contains(t, view, option.Title)
				}
			})
		}
	}
}

// With more options the list stops growing: the whole prompt must still fit a
// terminal of the usual 24 rows that does not report them.
func TestSelectFits24RowsWithoutATerminalSize(t *testing.T) {
	for _, options := range []int{1, 5, 6, 50} {
		t.Run(fmt.Sprintf("%d options", options), func(t *testing.T) {
			requireFits(t, openSelectWith(options).View(), 24)
			requireFits(t, openSelectWith(options, tea.WindowSizeMsg{}).View(), 24)
		})
	}
}

// openSelectWith returns the select prompt with that many options, after msgs.
func openSelectWith(options int, msgs ...tea.Msg) tea.Model {
	var m tea.Model = newSelectModel("Pick", manyOptions()[:options], "help")
	for _, msg := range msgs {
		m, _ = m.Update(msg)
	}
	return m
}
