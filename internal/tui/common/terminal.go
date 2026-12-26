package common

import (
	"bytes"
	"os"
	"regexp"
	"sync"
	"time"
	"unicode/utf8"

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
	if input == nil {
		return &Program{Program: tea.NewProgram(model, opts...)}
	}
	k := &keyboard{File: input}
	p := tea.NewProgram(model, append([]tea.ProgramOption{tea.WithInput(k)}, opts...)...)
	k.send = p.Send
	return &Program{Program: p, opened: opened}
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
	// partOfReply matches input that ends inside a reply. No key sends this. An Escape
	// at its end is taken for the first half of the reply's end, however late it comes.
	partOfReply = regexp.MustCompile(`\x1b\]1[01];(?:rgba?:[0-9A-Fa-f/]{0,24}\x1b?|r?g?b?a?)$`)
	// maybeReply matches input that ends in what is either the start of a reply or
	// a key: Escape, or Alt+] and digits.
	maybeReply = regexp.MustCompile(`\x1b(?:\]|\]1[01]?)?$`)
	// cutKey matches the end of a full read that can be the start of a longer key, such
	// as an arrow key, or of a reply.
	cutKey = regexp.MustCompile(`\x1b(?:\[|O|\]|\]1[01]?)?$`)
)

// replyGap is how long the rest of a reply may take after a start that can also be a
// key. The Escape key acts this much later, or as soon as another key is pressed.
const replyGap = 100 * time.Millisecond

// keyboard is a terminal whose Read leaves out colour replies. Lip Gloss asks for
// the background colour at start-up, and stops waiting when another reply comes
// first. Bubble Tea does not know the late reply and takes it for typed text.
//
// It embeds the file because Bubble Tea needs one to set the terminal to raw mode
// and to stop a read.
type keyboard struct {
	*os.File
	send func(tea.Msg) // gives the program a key that Read held back

	mu    sync.Mutex
	held  []byte      // the part of a reply or of a letter that has arrived so far
	keys  [][]byte    // held as it was read, while it can still be keys
	cut   bool        // keys end where a full read ended, so the next Read continues them
	timer *time.Timer // sends keys when no more of the reply arrives
	paste pasteTracker
}

// Read can return 0 bytes without an error, when all it read was a reply, or a part of
// one or of a letter. p must have room for a whole reply; Bubble Tea's has 256 bytes.
//
// It never fills p. After a full p, Bubble Tea expects more input and keeps the text at
// the end to itself until the next key press. So what a full read may have cut is held
// here instead: a letter, or the start of a key.
//
// Bubble Tea drops a letter that is cut between two Reads, so its first bytes wait for
// the next Read. They are no key on their own, so they need no timer.
//
// Held keys go to the program through send, not through a later Read: Bubble Tea
// calls Read only when the terminal has new input, and reads Escape and a key that
// follows it in one Read as one key with Alt. During a paste no key is held: an Escape
// can start the end marker, and without it Bubble Tea takes every later key as pasted.
func (k *keyboard) Read(p []byte) (int, error) {
	k.mu.Lock()
	room := p[:len(p)-1]
	if len(k.keys) == 0 || k.cut {
		room = room[len(k.held):]
	} // else the held bytes need no room: they go to send, or a reply is left out
	k.mu.Unlock()

	n, err := k.File.Read(room)
	if n <= 0 {
		return 0, err
	}
	// The end of a full read can be inside a key, with the rest of it still to be read.
	full := n == len(room)

	k.mu.Lock()
	defer k.mu.Unlock()
	if k.timer != nil {
		k.timer.Stop()
	}
	input := append(k.held, room[:n]...)
	if k.cut {
		k.keys, n = nil, len(input) // one key, as if this Read had read all of it
	} else if len(k.keys) > 0 && !startsReply(input) {
		k.sendKeys()
		input = append([]byte(nil), room[:n]...)
	}
	k.held, k.cut = nil, false

	start := maybeReply
	if full {
		start = cutKey
	}
	end, maybe := len(input), false
	if part := partOfReply.FindIndex(input); part != nil {
		end = part[0]
	} else if part := start.FindIndex(input); part != nil && !bytes.HasSuffix(input[:part[0]], []byte("\x1b")) {
		// After another Escape it is not held: Bubble Tea reads the two as Alt+Escape.
		end, maybe = part[0], true
	} else {
		end = len(input) - len(cutLetter(input))
	}
	if end > 0 || !maybe {
		k.keys = nil // they were the start of a reply that is complete now
	}

	size := copy(p, colourReply.ReplaceAll(input[:end], nil))
	k.paste.read(p[:size])
	if maybe && k.paste.open {
		rest := input[end:]
		k.paste.read(rest)
		return size + copy(p[size:], rest), err
	}
	if maybe {
		// The part that this Read added; the rest is in keys already.
		k.keys = append(k.keys, input[max(end, len(input)-n):])
		k.cut = full
		k.waitForReply()
	}
	k.held = append(k.held, input[end:]...)
	return size, err
}

// cutLetter returns the first bytes of a letter whose last bytes are not in input yet,
// with the Escape before it that stands for Alt. It is empty when input ends with a
// whole letter or with bytes that are no letter.
func cutLetter(input []byte) []byte {
	for at := len(input) - 1; at >= max(0, len(input)-utf8.UTFMax); at-- {
		if !utf8.RuneStart(input[at]) {
			continue
		}
		if utf8.FullRune(input[at:]) {
			return nil
		}
		before := input[:at]
		// Two Escapes are a key of their own: Alt+Escape.
		if bytes.HasSuffix(before, []byte("\x1b")) && !bytes.HasSuffix(before, []byte("\x1b\x1b")) {
			at--
		}
		return input[at:]
	}
	return nil
}

// pasteTracker follows what Bubble Tea reads, to know whether it is inside a paste.
type pasteTracker struct {
	open bool
	tail []byte // the end of what was read, which can be the start of a marker
}

func (t *pasteTracker) read(input []byte) {
	const start, end = "\x1b[200~", "\x1b[201~"
	t.tail = append(t.tail, input...)
	for {
		marker := start
		if t.open {
			marker = end
		}
		_, after, found := bytes.Cut(t.tail, []byte(marker))
		if !found {
			break
		}
		t.open = !t.open
		t.tail = after
	}
	t.tail = append([]byte(nil), t.tail[max(0, len(t.tail)-len(end)+1):]...)
}

// startsReply reports whether input starts with a reply, or can still become one.
func startsReply(input []byte) bool {
	for _, re := range []*regexp.Regexp{colourReply, partOfReply, maybeReply} {
		if at := re.FindIndex(input); at != nil && at[0] == 0 {
			return true
		}
	}
	return false
}

// waitForReply sends the held keys when replyGap is over without more input. The caller
// holds mu.
func (k *keyboard) waitForReply() {
	var timer *time.Timer
	timer = time.AfterFunc(replyGap, func() {
		k.mu.Lock()
		defer k.mu.Unlock()
		if k.timer == timer && len(k.keys) > 0 {
			k.sendKeys()
			k.held = nil
		}
	})
	k.timer = timer
}

// sendKeys sends the held keys to the program, those of each Read on their own, as
// Bubble Tea does. The caller holds mu, so that no later key overtakes them.
func (k *keyboard) sendKeys() {
	for _, read := range k.keys {
		if read[0] == '\x1b' {
			if len(read) == 1 {
				k.send(tea.KeyMsg{Type: tea.KeyEscape})
				continue
			}
			k.send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{rune(read[1])}, Alt: true})
			read = read[2:]
		}
		if len(read) > 0 {
			k.send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(string(read))})
		}
	}
	k.keys = nil
}
