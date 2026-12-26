package prompt

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// openFolderName returns the text prompt of 'hevycli folder create' after msgs.
func openFolderName(msgs ...tea.Msg) tea.Model {
	var m tea.Model = newTextInputModel("Create Folder", "Enter folder name...", "enter to confirm")
	for _, msg := range msgs {
		m, _ = m.Update(msg)
	}
	return m
}

// HEV-586: the help was one line, and Bubble Tea cut its end, "esc cancel", in a
// terminal narrower than the box around it. Every key must be on screen, beside
// what it does.
func TestTextInputShowsAllHelpInNarrowTerminals(t *testing.T) {
	want := []string{"enter to confirm", "esc cancel"}
	for width := 7; width <= 80; width++ {
		size := tea.WindowSizeMsg{Width: width, Height: 24}
		for name, msgs := range map[string][]tea.Msg{
			"opened":  {size},
			"resized": {tea.WindowSizeMsg{Width: 80, Height: 24}, size},
			"typed":   {size, typed("a name longer than the narrow terminals")},
		} {
			t.Run(fmt.Sprintf("%s, %d columns", name, width), func(t *testing.T) {
				shown := onScreen(openFolderName(msgs...), width)
				requireFits(t, shown, 24)

				start := strings.LastIndex(shown, "enter")
				require.GreaterOrEqual(t, start, 0, "no help:\n%s", shown)
				var parts []string
				for _, line := range strings.Split(shown[start:], "\n") {
					if line = strings.Trim(line, " │╰─╯"); line != "" {
						parts = append(parts, strings.Split(line, " • ")...)
					}
				}
				room := width
				if width >= minBoxedWidth {
					room -= 6 // border and padding
				}
				if room >= lipgloss.Width(want[0]) {
					assert.Equal(t, want, parts, "each key on one line with what it does")
				} else {
					assert.Equal(t, strings.Join(want, " "), strings.Join(parts, " "), "every word")
				}
			})
		}
	}
}

// HEV-586: a title or a help wider than the terminal pushed the right side of the
// box over the edge.
func TestTextInputShowsItsWholeBoxInNarrowTerminals(t *testing.T) {
	for _, title := range []string{"Create Folder", "Enter default-routine-folder"} {
		for width := minBoxedWidth; width <= 80; width++ {
			for _, text := range []string{"", "a name longer than the narrow terminals"} {
				t.Run(fmt.Sprintf("%s, %q, %d columns", title, text, width), func(t *testing.T) {
					var m tea.Model = newTextInputModel(title, "Enter folder name...", "enter to confirm")
					m, _ = m.Update(tea.WindowSizeMsg{Width: width, Height: 24})
					m, _ = m.Update(typed(text))

					lines := strings.Split(onScreen(m, width), "\n")
					assert.True(t, strings.HasSuffix(lines[0], "╮"), "top:\n%s", strings.Join(lines, "\n"))
					assert.True(t, strings.HasSuffix(lines[len(lines)-1], "╯"), "bottom:\n%s", strings.Join(lines, "\n"))
					for _, line := range lines[1 : len(lines)-1] {
						assert.True(t, strings.HasSuffix(line, "│"), "side:\n%s", strings.Join(lines, "\n"))
					}
				})
			}
		}
	}
}

// A title that does not fit ends in "…", with the box and without it.
func TestTextInputMarksCutTitleInNarrowTerminals(t *testing.T) {
	for width, want := range map[int]string{
		80: "Enter base-url",
		20: "Enter base-url",
		14: "Enter base-url",
		13: "Enter base-u…",
		5:  "Ente…",
	} {
		t.Run(fmt.Sprintf("%d columns", width), func(t *testing.T) {
			var m tea.Model = newTextInputModel("Enter base-url", "", "enter to confirm")
			m, _ = m.Update(tea.WindowSizeMsg{Width: width, Height: 24})
			assert.Contains(t, onScreen(m, width), want)
		})
	}
	var m tea.Model = newTextInputModel("Enter weight-unit", "", "enter to confirm")
	m, _ = m.Update(tea.WindowSizeMsg{Width: 20, Height: 24})
	assert.Contains(t, onScreen(m, 20), "Enter weight-…")
}
