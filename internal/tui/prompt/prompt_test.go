package prompt

import (
	"errors"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearchSelectAppliesQueryTypedWhileLoading(t *testing.T) {
	var m tea.Model = newSearchSelectModel(SearchSelectConfig{})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("pull")})
	m, _ = m.Update(optionsLoadedMsg{options: []SelectOption{
		{ID: "1", Title: "Legs"},
		{ID: "2", Title: "Pull day"},
	}})

	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	require.NotNil(t, cmd)
	got := m.(searchSelectModel)
	require.NotNil(t, got.selected)
	assert.Equal(t, "2", got.selected.ID)
	assert.Len(t, got.filtered, 1)
}

// Changing the search text must put the cursor on the first match, wherever it
// was before, so that Enter selects that match.
func TestSearchSelectMovesCursorToFirstMatchWhenSearchChanges(t *testing.T) {
	options := []SelectOption{
		{ID: "1", Title: "Legs"},
		{ID: "2", Title: "Pull day"},
		{ID: "3", Title: "Pull heavy"},
		{ID: "4", Title: "Push day"},
	}
	tests := []struct {
		name  string
		downs int
		query string
		want  string
	}{
		{"fewer matches than the cursor position", 3, "legs", "1"},
		{"more matches than the cursor position", 1, "pull", "2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m tea.Model = newSearchSelectModel(SearchSelectConfig{})
			m, _ = m.Update(optionsLoadedMsg{options: options})
			for range tt.downs {
				m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
			}
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tt.query)})
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})

			got := m.(searchSelectModel).selected
			require.NotNil(t, got, "the first match is selectable")
			assert.Equal(t, tt.want, got.ID)
		})
	}
}

func TestSearchSelectNoMatchDoesNotSelect(t *testing.T) {
	var m tea.Model = newSearchSelectModel(SearchSelectConfig{})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("zzz")})
	m, _ = m.Update(optionsLoadedMsg{options: []SelectOption{{ID: "1", Title: "Legs"}}})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	assert.Nil(t, m.(searchSelectModel).selected)
}

func TestSearchSelectResult(t *testing.T) {
	t.Run("quit without a selection is an error", func(t *testing.T) {
		sel, err := newSearchSelectModel(SearchSelectConfig{}).result()
		assert.Nil(t, sel)
		assert.EqualError(t, err, "cancelled")
	})

	t.Run("selection", func(t *testing.T) {
		m := newSearchSelectModel(SearchSelectConfig{})
		m.selected = &SelectOption{ID: "1"}
		sel, err := m.result()
		require.NoError(t, err)
		assert.Equal(t, "1", sel.ID)
	})
}

// HEV-350: the list handles some quit keys itself, so the picker can end with
// neither a selection nor its own cancel. Callers read the selection whenever
// there is no error, so every such exit must be an error.
func TestSelectLeftWithoutSelectionIsCancelled(t *testing.T) {
	slash := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")}
	tests := []struct {
		name string
		keys []tea.KeyMsg
	}{
		{"q", []tea.KeyMsg{{Type: tea.KeyRunes, Runes: []rune("q")}}},
		{"ctrl+c while filtering", []tea.KeyMsg{slash, {Type: tea.KeyCtrlC}}},
		{"ctrl+c", []tea.KeyMsg{{Type: tea.KeyCtrlC}}},
		{"esc", []tea.KeyMsg{{Type: tea.KeyEsc}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m tea.Model = newSelectModel("Pick", []SelectOption{{ID: "1", Title: "Bash"}}, "")
			var cmd tea.Cmd
			for _, key := range tt.keys {
				m, cmd = m.Update(key)
			}
			require.NotNil(t, cmd)
			require.IsType(t, tea.QuitMsg{}, cmd(), "the key leaves the picker")

			sel, err := m.(selectModel).result()
			assert.Nil(t, sel)
			assert.EqualError(t, err, "cancelled")
		})
	}
}

func TestSelectReturnsTheChosenOption(t *testing.T) {
	var m tea.Model = newSelectModel("Pick", []SelectOption{
		{ID: "1", Title: "Bash"},
		{ID: "2", Title: "Zsh"},
	}, "")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	sel, err := m.(selectModel).result()
	require.NoError(t, err)
	require.NotNil(t, sel)
	assert.Equal(t, "2", sel.ID)
}

func TestSearchSelectLoadErrorQuitsWithError(t *testing.T) {
	boom := errors.New("api down")
	var m tea.Model = newSearchSelectModel(SearchSelectConfig{})
	m, cmd := m.Update(loadErrMsg{err: boom})
	require.NotNil(t, cmd)
	assert.IsType(t, tea.QuitMsg{}, cmd())

	// Esc after the failure must not replace the API error.
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	sel, err := m.(searchSelectModel).result()
	assert.Nil(t, sel)
	assert.ErrorIs(t, err, boom)
}

func TestSelectItemSanitizesControlCharacters(t *testing.T) {
	item := selectItem{option: SelectOption{
		ID:          "1",
		Title:       "Leg\x1b[2Jday\n",
		Description: "a\rb\x07",
	}}
	assert.Equal(t, "Leg [2Jday ", item.Title())
	assert.Equal(t, "a b ", item.Description())
	assert.Equal(t, "Leg\x1b[2Jday\n", item.option.Title, "the option itself is unchanged")
}

// HEV-323: every key but up, down, enter, esc and Ctrl+C types into the search
// field, so the screen must not offer the list's own keys, such as q and ?.
func TestSearchSelectShowsNoHelpForDeadKeys(t *testing.T) {
	var m tea.Model = newSearchSelectModel(SearchSelectConfig{Help: "Pick one"})
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	m, _ = m.Update(optionsLoadedMsg{options: []SelectOption{
		{ID: "1", Title: "Legs"},
		{ID: "2", Title: "Pull day"},
	}})

	view := m.View()
	assert.Contains(t, view, "Pull day")
	assert.Contains(t, view, "Pick one • ↑/↓ navigate • enter select • esc cancel")
	for _, dead := range []string{"q quit", "? more", "↑/k up", "↓/j down"} {
		assert.NotContains(t, view, dead)
	}
}

// HEV-441: without an option on screen, the arrows and enter do nothing, so the
// help line offers them only while the list has rows.
func TestSearchSelectHelpOffersRowKeysOnlyWithRows(t *testing.T) {
	loaded := optionsLoadedMsg{options: []SelectOption{{ID: "1", Title: "Legs"}}}
	backspace := tea.KeyMsg{Type: tea.KeyBackspace}
	const (
		noRows   = "Pick one • esc cancel"
		withRows = "Pick one • ↑/↓ navigate • enter select • esc cancel"
	)
	tests := []struct {
		name string
		msgs []tea.Msg
		want string
	}{
		{"loading", nil, noRows},
		{"text typed while loading", []tea.Msg{typed("legs")}, noRows},
		{"load error", []tea.Msg{loadErrMsg{err: errors.New("no network")}}, noRows},
		{"nothing to pick", []tea.Msg{optionsLoadedMsg{}}, noRows},
		{"no match", []tea.Msg{loaded, typed("x")}, noRows},
		{"loaded", []tea.Msg{loaded}, withRows},
		{"search without a match deleted", []tea.Msg{loaded, typed("x"), backspace}, withRows},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m tea.Model = newSearchSelectModel(SearchSelectConfig{Help: "Pick one"})
			for _, msg := range tt.msgs {
				m, _ = m.Update(msg)
			}

			lines := strings.Split(strings.TrimSpace(m.View()), "\n")
			assert.Equal(t, tt.want, strings.TrimSpace(lines[len(lines)-1]))

			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			assert.Equal(t, tt.want == withRows, m.(searchSelectModel).selected != nil,
				"enter selects exactly when the help line offers it")
		})
	}
}

// typedKeyNames are texts equal to the name of a key the prompts act on.
var typedKeyNames = []string{"esc", "enter", "ctrl+c", "up", "down", "left", "backspace"}

func typed(text string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)}
}

// HEV-368: several typed letters can arrive as one message, whose name then
// equals a key's. In a text box such text is typed, never obeyed.
func TestTextInputTypesKeyNames(t *testing.T) {
	for _, text := range typedKeyNames {
		t.Run(text, func(t *testing.T) {
			var m tea.Model = newTextInputModel("Title", "", "")
			m, _ = m.Update(typed(text))
			assert.False(t, m.(textInputModel).cancelled)

			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			assert.Equal(t, text, m.(textInputModel).value)
		})
	}
}

// HEV-368: the same for the search box of the search picker.
func TestSearchSelectTypesKeyNames(t *testing.T) {
	for _, text := range typedKeyNames {
		t.Run(text, func(t *testing.T) {
			var m tea.Model = newSearchSelectModel(SearchSelectConfig{})
			m, _ = m.Update(optionsLoadedMsg{options: []SelectOption{{ID: "1", Title: "Legs"}}})

			m, _ = m.Update(typed(text))

			assert.False(t, m.(searchSelectModel).cancelled)
			assert.Nil(t, m.(searchSelectModel).selected)
			assert.Equal(t, text, m.(searchSelectModel).textInput.Value())
			assert.Contains(t, m.View(), "0 item(s) found", "the list is filtered by the typed text")
		})
	}
}

// HEV-368: the same for the filter box of the select picker.
func TestSelectFilterTypesKeyNames(t *testing.T) {
	for _, text := range typedKeyNames {
		t.Run(text, func(t *testing.T) {
			var m tea.Model = newSelectModel("Pick", []SelectOption{{ID: "1", Title: "Legs"}}, "")
			m, _ = m.Update(typed("/"))
			// The list accepts a filter by Enter only once it has some text.
			m, _ = m.Update(typed("a"))

			m, _ = m.Update(typed(text))
			// Lands in the box only while the box still has focus.
			m, _ = m.Update(typed("x"))

			assert.Equal(t, "a"+text+"x", m.(selectModel).list.FilterValue())
		})
	}
}

// HEV-390: outside the filter box, text that spells a key's name does nothing in
// the select picker either.
func TestSelectTypedKeyNamesAreNotKeys(t *testing.T) {
	for _, text := range []string{
		"esc", "enter", "ctrl+c", "up", "down", "home", "end",
		// Their letters are keys of the list: g goes to the first option, q quits.
		"pgup", "right", "alt+q",
	} {
		t.Run(text, func(t *testing.T) {
			var m tea.Model = newSelectModel("Pick", []SelectOption{
				{ID: "1", Title: "Bash"}, {ID: "2", Title: "Zsh"}, {ID: "3", Title: "Fish"},
			}, "")
			m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
			before := m.View()

			m, cmd := m.Update(typed(text))

			assert.Nil(t, cmd, "the text starts nothing")
			assert.Equal(t, before, m.View(), "the text changes nothing on screen")
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			sel, err := m.(selectModel).result()
			require.NoError(t, err)
			assert.Equal(t, "2", sel.ID, "the second option is still selected")
		})
	}
}

// openSelect shows five options with the third selected.
func openSelect() tea.Model {
	var m tea.Model = newSelectModel("Pick", []SelectOption{
		{ID: "1", Title: "Push"}, {ID: "2", Title: "Pull"}, {ID: "3", Title: "Legs"},
		{ID: "4", Title: "Core"}, {ID: "5", Title: "Jog"},
	}, "")
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	return m
}

// HEV-468: keys pressed quickly can arrive as one message. Outside the filter box
// each letter of it acts as its own key press.
func TestSelectObeysEachLetterThatArrivesTogether(t *testing.T) {
	for _, tt := range []struct{ keys, want string }{
		{"jj", "5"}, {"kk", "1"}, {"jk", "3"}, {"gj", "2"}, {"Gk", "4"},
	} {
		t.Run(tt.keys+" moves the cursor", func(t *testing.T) {
			m, _ := openSelect().Update(typed(tt.keys))
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			sel, err := m.(selectModel).result()
			require.NoError(t, err)
			assert.Equal(t, tt.want, sel.ID)
		})
	}

	t.Run("letters after / are typed into the filter box", func(t *testing.T) {
		m, _ := openSelect().Update(typed("j/jq"))
		assert.Equal(t, list.Filtering, m.(selectModel).list.FilterState())
		assert.Equal(t, "jq", m.(selectModel).list.FilterValue())
	})

	t.Run("a key's name after / is typed into the filter box", func(t *testing.T) {
		m, _ := openSelect().Update(typed("/esc"))
		assert.Equal(t, list.Filtering, m.(selectModel).list.FilterState())
		assert.Equal(t, "esc", m.(selectModel).list.FilterValue())
	})

	t.Run("q after another key quits", func(t *testing.T) {
		m, cmd := openSelect().Update(typed("jq"))
		require.NotNil(t, cmd)
		assert.Equal(t, tea.Quit(), cmd())
		_, err := m.(selectModel).result()
		assert.EqualError(t, err, "cancelled")
	})
}

// HEV-468: pasted text is no key press, whatever letters it has.
func TestSelectPastedTextIsNoKey(t *testing.T) {
	for _, text := range []string{"j", "jj", "q", "/a"} {
		t.Run(text, func(t *testing.T) {
			m := openSelect()
			before := m.View()

			m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text), Paste: true})

			assert.Nil(t, cmd, "the text starts nothing")
			assert.Equal(t, before, m.View(), "the text changes nothing on screen")
			// Without colour the view does not show a cursor move.
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			sel, err := m.(selectModel).result()
			require.NoError(t, err)
			assert.Equal(t, "3", sel.ID, "the third option is still selected")
		})
	}
}
