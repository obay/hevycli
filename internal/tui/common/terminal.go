package common

import (
	"os"
	"regexp"

	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/term"
)

// NewProgram is tea.NewProgram with an input that leaves out the terminal's replies
// to colour queries. Use it for every screen. An input set in opts is used as it is.
func NewProgram(model tea.Model, opts ...tea.ProgramOption) *tea.Program {
	// Without a terminal on standard input, Bubble Tea opens the terminal itself.
	if term.IsTerminal(int(os.Stdin.Fd())) {
		opts = append([]tea.ProgramOption{tea.WithInput(keyboard{os.Stdin})}, opts...)
	}
	return tea.NewProgram(model, opts...)
}

// colourReply matches a terminal's reply to the query for its text colour (10) or
// background colour (11), such as "\x1b]11;rgb:0000/0000/0000\x1b\\".
var colourReply = regexp.MustCompile(`\x1b\]1[01];rgba?:[0-9A-Fa-f/]+(?:\x07|\x1b\\)`)

// keyboard is a terminal whose Read leaves out colour replies. Lip Gloss asks for
// the background colour at start-up, and stops waiting when another reply comes
// first. Bubble Tea does not know the late reply and takes it for typed text.
//
// It embeds the file because Bubble Tea needs one to set the terminal to raw mode
// and to stop a read.
type keyboard struct{ *os.File }

// Read can return 0 bytes without an error, when all it read was a reply. A reply
// that arrives in two parts is not recognised.
func (k keyboard) Read(p []byte) (int, error) {
	n, err := k.File.Read(p)
	if n <= 0 {
		return n, err
	}
	return copy(p, colourReply.ReplaceAll(p[:n], nil)), err
}
