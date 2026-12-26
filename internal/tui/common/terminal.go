package common

import (
	"os"
	"regexp"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/term"
)

// Program is a tea.Program that closes the terminal NewProgram opened for it.
type Program struct {
	*tea.Program
	opened *os.File // nil when standard input is the terminal
}

// NewProgram is tea.NewProgram with an input that leaves out the terminal's replies
// to colour queries. Use it for every screen. An input set in opts is used as it is.
func NewProgram(model tea.Model, opts ...tea.ProgramOption) *Program {
	var opened *os.File
	input := os.Stdin
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		opened = openTerminal()
		input = opened
	}
	// Without any terminal, Bubble Tea reports the error when the program runs.
	if input != nil {
		opts = append([]tea.ProgramOption{tea.WithInput(&keyboard{File: input})}, opts...)
	}
	return &Program{Program: tea.NewProgram(model, opts...), opened: opened}
}

// Run runs the program once.
func (p *Program) Run() (tea.Model, error) {
	if p.opened != nil {
		defer func() { _ = p.opened.Close() }()
	}
	return p.Program.Run()
}

// A terminal replies to the query for its text colour (10) or background colour (11)
// with, for example, "\x1b]11;rgb:0000/0000/0000\x1b\\".
var (
	// colourReply also matches a reply whose end never came, up to the key after it.
	colourReply = regexp.MustCompile(`\x1b\]1[01];(?:rgba?:[0-9A-Fa-f/]{0,24}(?:\x07|\x1b\\)?|r?g?b?a?)`)
	// partOfReply matches input that ends inside a reply. No key sends this.
	partOfReply = regexp.MustCompile(`\x1b\]1[01];(?:rgba?:[0-9A-Fa-f/]{0,24}\x1b?|r?g?b?a?)$`)
	// maybeReply matches input that ends in what is either the start of a reply or
	// a key: Escape, or Alt+] and digits.
	maybeReply = regexp.MustCompile(`\x1b(?:\]|\]1[01]?)?$`)
)

// replyGap is how long the rest of a reply may take after a start that can also be a
// key. The Escape key acts this much later.
const replyGap = 100 * time.Millisecond

// keyboard is a terminal whose Read leaves out colour replies. Lip Gloss asks for
// the background colour at start-up, and stops waiting when another reply comes
// first. Bubble Tea does not know the late reply and takes it for typed text.
//
// It embeds the file because Bubble Tea needs one to set the terminal to raw mode
// and to stop a read.
type keyboard struct {
	*os.File
	held []byte // the part of a reply that has arrived so far
}

// Read can return 0 bytes without an error, when all it read was a reply or a part of
// one. p must have room for a whole reply; Bubble Tea's has 256 bytes.
func (k *keyboard) Read(p []byte) (int, error) {
	n := copy(p, k.held)
	m, err := k.File.Read(p[n:])
	if m <= 0 {
		return 0, err
	}
	n += m

	for n < len(p) && maybeReply.Match(p[:n]) && !partOfReply.Match(p[:n]) && inputWithin(k.File, replyGap) {
		m, err := k.File.Read(p[n:])
		if m <= 0 || err != nil {
			break // the next Read returns the error
		}
		n += m
	}

	end := n
	if part := partOfReply.FindIndex(p[:n]); part != nil {
		end = part[0]
	}
	k.held = append(k.held[:0], p[end:n]...)
	return copy(p, colourReply.ReplaceAll(p[:end], nil)), err
}
