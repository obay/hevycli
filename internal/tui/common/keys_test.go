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
		"ctrl+alt+d", "control+c", "option+a", "cmd+s", "command+s", "meta+d", "super+d", "alt++", "alt+ ",
		// Other names, on keyboards of a PC or a Mac.
		"spacebar", "space bar", "capslock", "caps lock", "Caps_Lock", "numlock", "scroll lock",
		"print screen", "prtsc", "pause", "break", "menu", "back space", "bksp", "backtab",
		"page up", "page-down", "pgdown", "pg dn", "up arrow", "arrow left", "ArrowDown",
		// Other modifiers, other ways to join them, and modifiers on their own.
		"win+d", "windows+d", "opt+a", "ctl+c", "hyper+a", "fn+d", "fn+page down",
		"ctrl-d", "shift-tab", "ctrl-alt-del", "Ctrl + D", "ctrl d", "ctrl_c", "alt--", "alt+-",
		"ctrl", "Shift", "alt", "option", "cmd", "win",
		// AltGr, and a name followed by the word "key".
		"altgr", "altgr+d", "AltGr+s", "alt gr", "Alt-Gr+d", "altgraph+d", "ctrl+altgr+d", "altgr+delete",
		"windows key", "delete key", "Delete-Key", "delete_key", "esckey", "page down key", "altgr key",
		"ctrl+d key", "win+up key", "fn key", "arrow key", "d key",
	} {
		assert.True(t, IsKeyName(name), name)
	}
	for _, text := range []string{"", "d", "dd", "JJ", "Jd", "f21", "runes", "spaces", "alt+", "alt+dd", "d+d", "+",
		"  ", "-", "d-d", "a d", "ctrl-", "win+dd", "fn", "sad", "page", "arrow", "ctrld", "60-n",
		"altg", "altgrd", "altgr+", "altgr+dd", "key", "keys", "dkey", "dd key", "monkey", "delete keys", "delete key d",
	} {
		assert.False(t, IsKeyName(text), text)
	}
}
