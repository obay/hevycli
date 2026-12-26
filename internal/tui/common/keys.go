package common

import (
	"strings"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
)

// AsText marks typed text as pasted, so that a text box inserts it as it is and
// nothing takes it for a key. Several letters can arrive as one message, and
// String() of the text "esc" equals the esc key's; String() of pasted text is in
// brackets and equals no key's. Every other message is returned unchanged,
// alt+letter included: that is an editing key of the text box.
//
// Call it only while a text box has focus: shortcuts such as "q" are text too.
// On a screen where single letters are shortcuts, call WordAsText.
func AsText(msg tea.Msg) tea.Msg {
	if key, ok := msg.(tea.KeyMsg); ok && key.Type == tea.KeyRunes && !key.Alt {
		key.Paste = true
		return key
	}
	return msg
}

// WordAsText is AsText for a screen where single letters are shortcuts such as "q",
// with or without a focused text box. It marks only text of several letters, so that
// the text "esc" is not taken for the esc key, and leaves a single letter as it is.
func WordAsText(msg tea.Msg) tea.Msg {
	if key, ok := msg.(tea.KeyMsg); ok && len(key.Runes) > 1 {
		return AsText(key)
	}
	return msg
}

// modifierNames are the names of the keys held down together with another key.
var modifierNames = map[string]bool{
	"ctrl": true, "control": true, "alt": true, "option": true, "shift": true,
	"cmd": true, "command": true, "meta": true, "super": true,
}

// otherKeyNames are common names of keys that Bubble Tea spells differently: it
// prints the space bar as " " and escape as "esc", for example.
var otherKeyNames = map[string]bool{
	"space": true, "escape": true, "return": true, "del": true, "ins": true,
	"pageup": true, "pagedown": true, "pgdn": true,
}

// IsKeyName reports whether text spells the name of a key, such as "esc",
// "backspace" or "ctrl+c", in upper or lower case. Common spellings that Bubble Tea
// does not print count too, such as "escape", "space" or "cmd+s". A single
// character is a key's name only with a modifier in front.
func IsKeyName(text string) bool {
	name := strings.ToLower(text)
	modified := false
	for {
		modifier, rest, found := strings.Cut(name, "+")
		if !found || !modifierNames[modifier] {
			break
		}
		name, modified = rest, true
	}
	if modified && utf8.RuneCountInString(name) == 1 || otherKeyNames[name] {
		return true
	}
	// Bubble Tea numbers its keys from KeyF20, the lowest, to KeyBackspace.
	// KeyRunes stands for typed text and is no key.
	for t := tea.KeyF20; t <= tea.KeyBackspace; t++ {
		if t != tea.KeyRunes && t.String() != "" && name == t.String() {
			return true
		}
	}
	return false
}
