package common

import (
	"os"
	"strings"
	"testing"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-491: only a complete colour reply is left out. Keys around it, and escape
// sequences that look like its start, reach the screen.
func TestKeyboardLeavesOutOnlyColourReplies(t *testing.T) {
	tests := []struct{ name, input, want string }{
		{"background, ended by ST", "\x1b]11;rgb:0000/0000/0000\x1b\\", ""},
		{"background, ended by BEL", "\x1b]11;rgb:1a1a/1D1D/2d2d\x07", ""},
		{"text colour", "\x1b]10;rgb:ffff/ffff/ffff\x1b\\", ""},
		{"with transparency", "\x1b]11;rgba:0000/0000/0000/ffff\x1b\\", ""},
		{"between keys", "j\x1b]11;rgb:0000/0000/0000\x1b\\\r", "j\r"},
		{"before the cursor reply", "\x1b]11;rgb:0000/0000/0000\x1b\\\x1b[24;80R", "\x1b[24;80R"},
		{"two replies", "\x1b]10;rgb:ff/ff/ff\x07a\x1b]11;rgb:00/00/00\x07b", "ab"},
		{"typed colour", "11;rgb:0000/0000/0000", "11;rgb:0000/0000/0000"},
		{"arrow key", "\x1b[A", "\x1b[A"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, w, err := os.Pipe()
			require.NoError(t, err)
			t.Cleanup(func() { _ = r.Close(); _ = w.Close() })
			_, err = w.WriteString(tt.input)
			require.NoError(t, err)

			buf := make([]byte, 256)
			n, err := (&keyboard{File: r}).Read(buf)
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(buf[:n]))
		})
	}
}

// HEV-494: a letter that is cut at the end of a Read stays whole, also after a held
// Escape. HEV-521: no Read fills the buffer, or Bubble Tea waits for more input.
func TestKeyboardKeepsLettersWholeAfterHeldEscape(t *testing.T) {
	r, w, err := os.Pipe()
	require.NoError(t, err)
	t.Cleanup(func() { _ = r.Close(); _ = w.Close() })
	k := &keyboard{File: r, send: func(tea.Msg) {}}
	buf := make([]byte, 256)

	_, err = w.WriteString("\x1b")
	require.NoError(t, err)
	n, err := k.Read(buf)
	require.NoError(t, err)
	require.Zero(t, n)

	letters := strings.Repeat("é", 200)
	_, err = w.WriteString(letters)
	require.NoError(t, err)
	var got string
	for len(got) < len(letters) {
		n, err = k.Read(buf)
		require.NoError(t, err)
		require.Less(t, n, len(buf))
		assert.True(t, utf8.Valid(buf[:n]), "a letter is cut")
		got += string(buf[:n])
	}
	assert.Equal(t, letters, got)
}
