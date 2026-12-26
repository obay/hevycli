package prompt

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Until the terminal reports its size, the select list has room for its
// options, up to 20 lines.
func TestSelectListIsAtMost20LinesHighWithoutATerminalSize(t *testing.T) {
	for options, lines := range map[int]int{1: 7, 5: 19, 6: 20, 100: 20} {
		m := newSelectModel("Pick", make([]SelectOption, options), "help")
		assert.Equal(t, lines, m.list.Height(), "%d options", options)
	}
}
