package prompt

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// manyOptions returns more options than fit on one screen.
func manyOptions() []SelectOption {
	options := make([]SelectOption, 50)
	for i := range options {
		options[i] = SelectOption{ID: fmt.Sprint(i), Title: fmt.Sprintf("Lift %02d", i), Description: "chest"}
	}
	return options
}

// openSearch returns the prompt after msgs.
func openSearch(msgs ...tea.Msg) tea.Model {
	var m tea.Model = newSearchSelectModel(SearchSelectConfig{Title: "Select a Lift", Help: "Type to filter"})
	for _, msg := range msgs {
		m, _ = m.Update(msg)
	}
	return m
}

// requireFits fails if the screen is higher than the terminal: Bubble Tea would
// drop its top lines, where the search box is.
func requireFits(t *testing.T, view string, height int) {
	t.Helper()
	require.LessOrEqual(t, lipgloss.Height(view), height, "lines of the screen:\n%s", view)
}

// HEV-546: the list took the terminal's height less 12 lines, and in a short
// terminal nothing else gave way. The search box and the chosen option must stay
// on screen.
func TestSearchSelectFitsShortTerminals(t *testing.T) {
	loaded := optionsLoadedMsg{options: manyOptions()}
	for _, width := range []int{120, 80, 20, 10} {
		for height := 2; height <= 30; height++ {
			size := tea.WindowSizeMsg{Width: width, Height: height}
			orders := map[string][]tea.Msg{
				"options first": {loaded, size},
				"size first":    {size, loaded},
				"resized":       {tea.WindowSizeMsg{Width: 80, Height: 40}, loaded, size},
			}
			for name, msgs := range orders {
				t.Run(fmt.Sprintf("%s %dx%d", name, width, height), func(t *testing.T) {
					m, _ := openSearch(msgs...).Update(typed("lift"))
					// Far enough to leave the first page at every height.
					for range 12 {
						m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
					}
					view := m.View()
					requireFits(t, view, height)
					assert.Contains(t, view, "> lift")
					assert.Contains(t, view, "Lift 12")
				})
			}
		}
	}
}

// The screens without a list must fit too.
func TestSearchSelectFitsShortTerminalsWithoutRows(t *testing.T) {
	states := []struct {
		name string
		msgs []tea.Msg
		want string
	}{
		{"loading", nil, "Loading..."},
		{"load error", []tea.Msg{loadErrMsg{err: errors.New("no network")}}, "Error: no network"},
		{"no match", []tea.Msg{optionsLoadedMsg{options: manyOptions()}, typed("zzz")}, "No items."},
	}
	for _, state := range states {
		for height := 2; height <= 30; height++ {
			t.Run(fmt.Sprintf("%s %d rows", state.name, height), func(t *testing.T) {
				m, _ := openSearch(state.msgs...).Update(tea.WindowSizeMsg{Width: 80, Height: height})
				view := m.View()
				requireFits(t, view, height)
				assert.Contains(t, view, "> ")
				assert.Contains(t, view, state.want)
			})
		}
	}
}

// A short terminal loses the parts that matter least first.
func TestSearchSelectKeepsItsPartsWhereTheyFit(t *testing.T) {
	parts := []struct {
		text string
		rows int // the lowest terminal that shows it
	}{
		{"50 items", 16}, // the list's own count
		{"50 item(s) found", 6},
		{"Select a Lift", 5},
		{"chest", 4},
		{"esc cancel", 3},
	}
	for height := 2; height <= 30; height++ {
		view := openSearch(optionsLoadedMsg{options: manyOptions()}, tea.WindowSizeMsg{Width: 80, Height: height}).View()
		for _, part := range parts {
			assert.Equal(t, height >= part.rows, strings.Contains(view, part.text), "%q at %d rows:\n%s", part.text, height, view)
		}
	}
}

// HEV-546: an API error carries the body of the reply, which can have several
// lines. The prompt must fit the terminal with them too, and keep the search box
// and the start of the error on screen.
func TestSearchSelectFitsShortTerminalsWithLongLoadError(t *testing.T) {
	const lines = 8 // of the error
	body := "line 1"
	for i := 2; i <= lines; i++ {
		body += fmt.Sprintf("\nline %d", i)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(body + "\n"))
	}))
	t.Cleanup(srv.Close)
	client := api.NewClient("k", api.WithBaseURL(srv.URL))
	loadError := loadOptions(func() ([]SelectOption, error) {
		_, err := client.GetRoutines(1, 10)
		return nil, err
	})()

	for _, width := range []int{120, 80, 20} {
		rows := lines // that the error takes on screen
		helpLines := 1
		if width == 20 {
			rows += 2 // its first line is wrapped
			helpLines = 2
		}
		for height := 2; height <= 30; height++ {
			size := tea.WindowSizeMsg{Width: width, Height: height}
			for name, msgs := range map[string][]tea.Msg{
				"error first": {typed("lift"), loadError, size},
				"size first":  {typed("lift"), size, loadError},
			} {
				t.Run(fmt.Sprintf("%s %dx%d", name, width, height), func(t *testing.T) {
					m := openSearch(msgs...)
					view := m.View()
					requireFits(t, view, height)
					for _, part := range []struct {
						text string
						want bool
					}{
						{"> lift", true},
						{"Error: API", true},
						{"esc cancel", height >= helpLines+2},
						// Below the search box, with the help below it.
						{fmt.Sprintf("line %d", lines), height >= rows+helpLines+1},
						{"Select a Lift", height >= rows+helpLines+2},
					} {
						assert.Equal(t, part.want, strings.Contains(view, part.text), "%q:\n%s", part.text, view)
					}
					// Bubble Tea cuts lines that are wider than the terminal.
					assert.Equal(t, height < rows+helpLines+1, strings.Contains(onScreen(m, width), "…"), "mark of a cut error:\n%s", view)
				})
			}
		}
	}
}
