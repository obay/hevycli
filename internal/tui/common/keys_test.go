package common

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsKeyName(t *testing.T) {
	for _, name := range []string{
		"esc", "enter", "tab", "up", "backspace", "delete", "ctrl+@", "ctrl+c", "ctrl+shift+end",
		"f1", "f20", "alt+d", "alt+enter",
	} {
		assert.True(t, IsKeyName(name), name)
	}
	for _, text := range []string{"", "d", "dd", "JJ", "Esc", "escape", "f21", "runes", "alt+", "alt+dd"} {
		assert.False(t, IsKeyName(text), text)
	}
}
