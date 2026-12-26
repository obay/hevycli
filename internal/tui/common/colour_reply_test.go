//go:build darwin || linux

package common

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"

	"github.com/obay/hevycli/internal/tui/ttytest"
)

// keyLog is a screen that notes every key press and ends on Enter or Ctrl+C.
type keyLog struct{ keys []string }

func (m keyLog) Init() tea.Cmd { return nil }
func (m keyLog) View() string  { return fmt.Sprintf("ready, %d keys", len(m.keys)) }
func (m keyLog) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	if key.Type == tea.KeyEnter || key.Type == tea.KeyCtrlC {
		return m, tea.Quit
	}
	if key.Type == tea.KeyRunes && !key.Alt {
		// Letters that arrive together are one message.
		m.keys = append(m.keys, strings.Split(string(key.Runes), "")...)
		return m, nil
	}
	m.keys = append(m.keys, key.String())
	return m, nil
}

// pressedKeys runs a keyLog and returns its key presses, separated by spaces.
func pressedKeys() string {
	final, err := NewProgram(keyLog{}).Run()
	if err != nil {
		return "error: " + err.Error()
	}
	return strings.Join(final.(keyLog).keys, " ")
}

// HEV-494: a colour reply that arrives in two parts is not typed text either,
// wherever it is cut.
func TestNewProgramIgnoresSplitColourReply(t *testing.T) {
	reply := ttytest.ColourReply
	for cut := 1; cut < len(reply); cut++ {
		t.Run(fmt.Sprintf("after %q", reply[:cut]), func(t *testing.T) {
			var keys string
			ttytest.Run(t, func() { keys = pressedKeys() }, ttytest.Step{
				Wait: "ready", Keys: "j" + reply[:cut],
				Pause: 5 * time.Millisecond, Rest: reply[cut:] + "k\r",
			})
			assert.Equal(t, "j k", keys)
		})
	}

	t.Run("escape with the second part", func(t *testing.T) {
		var keys string
		ttytest.Run(t, func() { keys = pressedKeys() },
			ttytest.Step{Wait: "ready", Keys: reply[:1], Pause: 5 * time.Millisecond, Rest: reply[1:] + "\x1b"},
			ttytest.Step{Wait: "1 keys", Keys: "k\r"})
		assert.Equal(t, "esc k", keys)
	})

	t.Run("second part much later", func(t *testing.T) {
		var keys string
		ttytest.Run(t, func() { keys = pressedKeys() }, ttytest.Step{
			Wait: "ready", Keys: reply[:12], Pause: 500 * time.Millisecond, Rest: reply[12:] + "k\r",
		})
		assert.Equal(t, "k", keys)
	})
}

// HEV-494: keys that look like the start of a colour reply still work, and a reply
// that never ends does not take the keys after it.
func TestNewProgramKeepsKeysThatStartLikeColourReply(t *testing.T) {
	tests := []struct{ name, keys, rest, want string }{
		{"escape", "\x1b", "k\r", "esc k"},
		{"alt+]", "\x1b]", "k\r", "alt+] k"},
		{"alt+] and digits that came with it", "\x1b]11", "k\r", "alt+] 1 1 k"},
		{"arrow key after an unfinished reply", "\x1b]11;rgb:1a1a/1d", "\x1b[Ak\r", "up k"},
		{"key after an unfinished reply", "\x1b]11;rgb:1a1a/1d", "k\r", "k"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var keys string
			ttytest.Run(t, func() { keys = pressedKeys() }, ttytest.Step{
				Wait: "ready", Keys: tt.keys, Pause: 500 * time.Millisecond, Rest: tt.rest,
			})
			assert.Equal(t, tt.want, keys)
		})
	}
}

// HEV-494: Escape is also the first byte of a colour reply. A key pressed soon after
// it is a second key, and does not turn into one key press with Alt.
func TestNewProgramKeepsKeyPressedSoonAfterEscape(t *testing.T) {
	tests := []struct{ name, keys, rest, want string }{
		{"letter", "\x1b", "k\r", "esc k"},
		{"escape", "\x1b", "\x1b", "esc esc"},
		{"arrow key", "\x1b", "\x1b[A", "esc up"},
		{"letter that can continue a reply", "\x1b", "]", "esc ]"},
		{"letter, after keys that came with escape", "j\x1b", "k\r", "j esc k"},
		{"letter after alt+]", "\x1b]", "k\r", "alt+] k"},
		{"alt+] and a digit", "\x1b]", "1", "alt+] 1"},
		{"key after two escapes at once, which are alt+escape", "\x1b\x1b", "k\r", "alt+esc k"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var keys string
			steps := []ttytest.Step{{
				Wait: "ready", Keys: tt.keys, Pause: 50 * time.Millisecond, Rest: tt.rest,
			}}
			if !strings.HasSuffix(tt.rest, "\r") {
				// The screen shows how many keys it has. End it after the last one.
				count := len(strings.Fields(tt.want))
				steps = append(steps, ttytest.Step{Wait: fmt.Sprintf("%d keys", count), Keys: "\r"})
			}
			ttytest.Run(t, func() { keys = pressedKeys() }, steps...)
			assert.Equal(t, tt.want, keys)
		})
	}
}

// HEV-494: Bubble Tea collects a paste until it reads the end marker. The Escape that
// starts the marker must not be held back or sent on its own, or the paste never ends
// and no key works again.
func TestNewProgramEndsPasteCutInEndMarker(t *testing.T) {
	const start, end = "\x1b[200~", "\x1b[201~"
	long := strings.Repeat("x", 600) // more than Bubble Tea reads at once
	tests := []struct {
		name, keys string
		pause      time.Duration
		rest, want string
	}{
		{"after escape", start + "hello" + end[:1], 5 * time.Millisecond, end[1:] + "k\r", "hellok"},
		{"after escape, long pause", start + "hello" + end[:1], 200 * time.Millisecond, end[1:] + "k\r", "hellok"},
		{"after escape, long paste", start + long + end[:1], 200 * time.Millisecond, end[1:] + "k\r", long + "k"},
		{"later in the marker", start + "hello" + end[:4], 5 * time.Millisecond, end[4:] + "k\r", "hellok"},
		{"colour reply before the marker", start + "hello" + ttytest.ColourReply + end[:1], 5 * time.Millisecond, end[1:] + "k\r", "hellok"},
		{"cut colour reply before the marker", start + "hello" + ttytest.ColourReply[:12], 5 * time.Millisecond, ttytest.ColourReply[12:] + end + "k\r", "hellok"},
		{"escape after the paste", start + "hello" + end + "\x1b", 50 * time.Millisecond, "k\r", "helloesck"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var keys string
			ttytest.Run(t, func() { keys = pressedKeys() }, ttytest.Step{
				Wait: "ready", Keys: tt.keys, Pause: tt.pause, Rest: tt.rest,
			})
			assert.Equal(t, tt.want, strings.ReplaceAll(keys, " ", ""))
		})
	}
}

// HEV-494: when standard input is not a terminal, a screen reads the keys from the
// terminal itself. A late colour reply is not typed text there either.
func TestNewProgramIgnoresColourReplyWithoutStdin(t *testing.T) {
	keys := ttytest.RunWithoutStdin(t, pressedKeys,
		ttytest.Step{Wait: "ready", Keys: "j" + ttytest.ColourReply + "k\r"})
	assert.Equal(t, "j k", keys)
}

// HEV-515: Bubble Tea reads 256 bytes at once. A letter of more than one byte that is
// cut there, or between two parts of the input, still reaches the screen.
func TestNewProgramKeepsLetterCutBetweenReads(t *testing.T) {
	for _, letter := range []string{"é", "語", "💪"} {
		for shift := range len(letter) {
			text := strings.Repeat("x", shift) + strings.Repeat(letter, 200)
			t.Run(fmt.Sprintf("%s after %d bytes", letter, shift), func(t *testing.T) {
				var keys string
				ttytest.Run(t, func() { keys = pressedKeys() }, ttytest.Step{Wait: "ready", Keys: text + "\r"})
				assert.Equal(t, text, strings.ReplaceAll(keys, " ", ""))
			})
		}
	}

	const pause = 50 * time.Millisecond
	tests := []struct{ name, keys, rest, want string }{
		{"in two parts", "j\xc3", "\xa9k\r", "j é k"},
		{"in two parts, with alt", "j\x1b\xc3", "\xa9k\r", "j alt+é k"},
		{"after alt+escape", "\x1b\x1b\xc3", "\xa9k\r", "alt+esc é k"},
		{"whole, soon after escape", "\x1b", "é\r", "esc é"},
		{"never complete", "j\xc3", "k\r", "j k"},
		{"never complete, before escape", "j\xc3", "\x1b[Ak\r", "j up k"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var keys string
			ttytest.Run(t, func() { keys = pressedKeys() }, ttytest.Step{
				Wait: "ready", Keys: tt.keys, Pause: pause, Rest: tt.rest,
			})
			assert.Equal(t, tt.want, keys)
		})
	}
}

// HEV-521: Bubble Tea waits for more input after a read that fills its 256 bytes. Text
// that ends exactly there reaches the screen without another key press.
func TestNewProgramShowsInputThatFillsReadBuffer(t *testing.T) {
	x := func(n int) string { return strings.Repeat("x", n) }
	tests := []struct {
		name, keys, want string
		count            int
	}{
		{"255 bytes", x(255), x(255), 255},
		{"256 bytes", x(256), x(256), 256},
		{"257 bytes", x(257), x(257), 257},
		{"510 bytes", x(510), x(510), 510},
		{"512 bytes", x(512), x(512), 512},
		{"256 bytes of longer letters", strings.Repeat("é", 128), strings.Repeat("é", 128), 128},
		{"escape as byte 255", x(254) + "\x1b", x(254) + "esc", 255},
		{"escape as byte 256", x(255) + "\x1b", x(255) + "esc", 256},
		{"alt and a letter up to byte 255", x(253) + "\x1bO", x(253) + "alt+O", 254},
		{"alt and a letter up to byte 256", x(254) + "\x1bO", x(254) + "alt+O", 255},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var keys string
			ttytest.Run(t, func() { keys = pressedKeys() },
				ttytest.Step{Wait: "ready", Keys: tt.keys},
				ttytest.Step{Wait: fmt.Sprintf("%d keys", tt.count), Keys: "\r"})
			assert.Equal(t, tt.want, strings.ReplaceAll(keys, " ", ""))
		})
	}
}

// HEV-521: a key of three bytes stays one key wherever the end of a read cuts it.
func TestNewProgramKeepsKeyCutAtEndOfReadBuffer(t *testing.T) {
	for _, key := range []struct{ bytes, name string }{{"\x1b[A", "up"}, {"\x1bOP", "f1"}} {
		for before := 252; before <= 256; before++ {
			t.Run(fmt.Sprintf("%s after %d bytes", key.name, before), func(t *testing.T) {
				text := strings.Repeat("x", before)
				var keys string
				ttytest.Run(t, func() { keys = pressedKeys() },
					ttytest.Step{Wait: "ready", Keys: text + key.bytes + "k\r"})
				assert.Equal(t, text+key.name+"k", strings.ReplaceAll(keys, " ", ""))
			})
		}
	}
}
