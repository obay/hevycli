package exercise

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/obay/hevycli/internal/api"
)

// longErrorClient returns a client whose every request fails with an API error of
// several lines, "line 1" and on.
func longErrorClient(t *testing.T, lines int) *api.Client {
	t.Helper()
	body := "line 1"
	for i := 2; i <= lines; i++ {
		body += fmt.Sprintf("\nline %d", i)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(body + "\n"))
	}))
	t.Cleanup(srv.Close)
	return api.NewClient("k", api.WithBaseURL(srv.URL))
}

// HEV-534: an API error carries the body of the reply, which can have several
// lines. The search must fit the terminal with them too, and keep the search box
// and the start of the error on screen.
func TestSearchFitsShortTerminalsWithLongLoadError(t *testing.T) {
	const lines = 8 // of the error
	client := longErrorClient(t, lines)
	loadError := loadExercises(client)()

	for _, width := range []int{120, 80, 20} {
		rows := lines // that the error takes on screen
		if width == 20 {
			rows += 4 // its first line is wrapped
		}
		for height := 2; height <= 30; height++ {
			size := tea.WindowSizeMsg{Width: width, Height: height}
			orders := map[string][]tea.Msg{
				"error first": {loadError, size},
				"size first":  {size, loadError},
			}
			for name, msgs := range orders {
				t.Run(fmt.Sprintf("%s %dx%d", name, width, height), func(t *testing.T) {
					var m tea.Model = NewSearchModel(client)
					for _, msg := range msgs {
						m, _ = m.Update(msg)
					}
					view := typeSearch(m, size, "lift").View()

					if got := lipgloss.Height(view); got > height {
						t.Fatalf("screen is %d lines high:\n%s", got, view)
					}
					shows := []struct {
						text string
						want bool
					}{
						{"lift", true},
						{"Error: failed", true},
						{"esc quit", height >= 3},
						// Below the search box, with the help bar below it.
						{fmt.Sprintf("line %d", lines), height >= rows+2},
						{"…", height < rows+2},
						{"Exercise Search", height >= rows+3},
					}
					for _, part := range shows {
						if got := strings.Contains(view, part.text); got != part.want {
							t.Errorf("shows %q = %v, want %v:\n%s", part.text, got, part.want, view)
						}
					}
				})
			}
		}
	}
}

// HEV-540: the table must fit the terminal with an error of several lines too,
// with the search box open and closed.
func TestTableFitsShortTerminalsWithLongLoadError(t *testing.T) {
	const lines = 8 // of the error
	client := longErrorClient(t, lines)
	loadError := tableLoadExercises(client)()

	for _, width := range []int{120, 80, 20} {
		for height := 2; height <= 30; height++ {
			size := tea.WindowSizeMsg{Width: width, Height: height}
			states := map[string]struct {
				open func() tea.Model
				help string
			}{
				"search box open": {func() tea.Model {
					m, _ := searchTable(size, "lift").Update(loadError)
					return m
				}, "ctrl+c quit"},
				"search box closed": {func() tea.Model {
					m, _ := searchTable(size, "lift").Update(loadError)
					return pressTimes(m, tea.KeyEnter, 1)
				}, "q quit"},
				"resized": {func() tea.Model {
					m, _ := searchTable(tea.WindowSizeMsg{Width: 80, Height: 40}, "lift").Update(loadError)
					m, _ = m.Update(size)
					return m
				}, "ctrl+c quit"},
			}
			for name, state := range states {
				t.Run(fmt.Sprintf("%s %dx%d", name, width, height), func(t *testing.T) {
					view := state.open().View()

					if got := lipgloss.Height(view); got > height {
						t.Fatalf("screen is %d lines high:\n%s", got, view)
					}
					for _, want := range []string{"> lift", "Error: failed"} {
						if !strings.Contains(view, want) {
							t.Errorf("screen does not show %q:\n%s", want, view)
						}
					}
					lastLine := fmt.Sprintf("line %d", lines)
					// Bubble Tea cuts lines that are wider than the terminal.
					visible := tableOnScreen(state.open(), width)
					if strings.Contains(visible, lastLine) == strings.Contains(visible, "…") {
						t.Errorf("screen must show either %q or that the error is cut:\n%s", lastLine, visible)
					}
					if width < 80 {
						return // the help bar takes several lines
					}
					shows := []struct {
						text string
						want bool
					}{
						{state.help, height >= 3},
						// Below the search box, with the help bar below it.
						{lastLine, height >= lines+2},
						{"Exercise Templates", height >= lines+3},
						{"\n\n", height >= lines+8},
					}
					for _, part := range shows {
						if got := strings.Contains(view, part.text); got != part.want {
							t.Errorf("shows %q = %v, want %v:\n%s", part.text, got, part.want, view)
						}
					}
				})
			}
		}
	}
}
