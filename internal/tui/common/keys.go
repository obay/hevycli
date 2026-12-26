package common

import (
	"regexp"
	"strings"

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

// modifiers are the names of the keys held down together with another key. "fn" is
// left out here: on its own it is two shortcuts of a workout session.
const modifiers = `ctrl|control|ctl|alt|alt[ _-]?gr(?:aph)?|option|opt|shift|cmd|command|meta|super|win|windows|hyper`

// otherKeyNames are common names of keys that Bubble Tea does not print: it prints
// the space bar as " " and escape as "esc", for example. A space in a name can also
// be typed as "-" or "_", or be left out.
const otherKeyNames = `space|space bar|escape|return|del|ins|back space|bksp|back tab|` +
	`page up|page down|pg up|pg down|pg dn|` +
	`(?:up|down|left|right) arrow|arrow (?:up|down|left|right)|arrow key|` +
	`caps lock|num lock|scroll lock|print screen|prt sc|prt scn|pause|break|menu`

// keyName matches the name of a key, with any modifiers in front, as in "ctrl+c",
// "ctrl-c", "ctrl + c" or "ctrl c". The word "key" can follow, as in "delete key".
var keyName = func() *regexp.Regexp {
	names := []string{modifiers, strings.ReplaceAll(otherKeyNames, " ", "[ _-]?")}
	// Bubble Tea numbers its keys from KeyF20, the lowest, to KeyBackspace.
	// KeyRunes stands for typed text and is no key.
	for t := tea.KeyF20; t <= tea.KeyBackspace; t++ {
		if t != tea.KeyRunes && t.String() != "" {
			names = append(names, regexp.QuoteMeta(t.String()))
		}
	}
	modifier := `(?:(?:fn|` + modifiers + `)(?: *[+_-] *| +))`
	name := modifier + `*(?:` + strings.Join(names, "|") + `)`
	// "key" must be set apart from a single character: "dkey" is no name.
	withKey := `(?:` + name + `[ _-]?|fn[ _-]?|` + modifier + `*\S[ _-])key`
	return regexp.MustCompile(`(?is)^(?:` + modifier + `+.|` + name + `|` + withKey + `)$`)
}()

// IsKeyName reports whether text spells the name of a key, such as "esc",
// "backspace" or "ctrl+c", in upper or lower case. Common spellings that Bubble Tea
// does not print count too, such as "escape", "page down", "win+d" or "ctrl-d", and
// so does a modifier on its own, such as "shift". The word "key" can follow a name, as
// in "windows key". A single character is a key's name only with a modifier in front
// or the word "key" behind it.
func IsKeyName(text string) bool {
	return keyName.MatchString(text)
}
