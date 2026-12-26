package prompt

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
)

// HEV-591: the title, the number of options and the loading line were cut at the
// edge of a narrow terminal, with nothing to say so: "Select an" at 9 columns. A line
// that does not fit ends in "…", and one that does stays whole.
func TestSearchSelectMarksCutLinesInNarrowTerminals(t *testing.T) {
	const title = "Select an Exercise"
	options := []SelectOption{{ID: "1", Title: "Squat"}, {ID: "2", Title: "Lunge"}}
	screens := []struct {
		name  string
		msgs  []tea.Msg
		lines []string
	}{
		{"loading", nil, []string{title, "Loading..."}},
		{"loaded", []tea.Msg{optionsLoadedMsg{options: options}}, []string{title, "2 item(s) found"}},
		{"no match", []tea.Msg{optionsLoadedMsg{options: options}, typed("zzz")}, []string{title, "0 item(s) found"}},
		{"load error", []tea.Msg{loadErrMsg{err: errors.New("no network")}}, []string{title}},
	}
	for _, screen := range screens {
		for width := range 25 { // 0 columns: a terminal with no size, which cuts nothing
			t.Run(fmt.Sprintf("%s at %d columns", screen.name, width), func(t *testing.T) {
				var m tea.Model = newSearchSelectModel(SearchSelectConfig{Title: title, Help: "type to search"})
				for _, msg := range append(screen.msgs, tea.WindowSizeMsg{Width: width, Height: 40}) {
					m, _ = m.Update(msg)
				}

				var shown []string
				for _, line := range strings.Split(onScreen(m, width), "\n") {
					shown = append(shown, strings.TrimRight(line, " "))
				}
				for _, line := range screen.lines {
					want := line
					if width > 0 && len(line) > width {
						want = line[:width-1] + "…"
					}
					assert.Contains(t, shown, want)
				}
			})
		}
	}
}
