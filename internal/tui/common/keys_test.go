package common

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsKeyName(t *testing.T) {
	for _, name := range []string{
		"esc", "enter", "tab", "up", "backspace", "delete", "ctrl+@", "ctrl+c", "ctrl+shift+end",
		"f1", "f20", "alt+d", "alt+enter",
		// Spellings that Bubble Tea does not print.
		"space", "escape", "return", "del", "ins", "pageup", "pagedown", "pgdn",
		"Esc", "ENTER", "PgDown", "Ctrl+C", "alt+space", "ctrl+space", "shift+a", "shift+enter",
		"ctrl+alt+d", "control+c", "option+a", "cmd+s", "command+s", "meta+d", "super+d", "alt++",
	} {
		assert.True(t, IsKeyName(name), name)
	}
	for _, text := range []string{"", "d", "dd", "JJ", "Jd", "f21", "runes", "spaces", "alt", "alt+", "alt+dd", "d+d", "+"} {
		assert.False(t, IsKeyName(text), text)
	}
}
