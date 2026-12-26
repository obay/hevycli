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
	"github.com/obay/hevycli/internal/tui/common"
)

// HEV-553: Bubble Tea cuts lines that are wider than the terminal. A load error
// must show whole, on several lines, or end in a "…" that is on screen, and must
// still fit the height.
func TestLoadErrorWiderThanTheTerminalShowsWholeOrAsCut(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("the gateway 日本語 refused\nhttps://example.com/" + strings.Repeat("path", 20) + "\nlast line"))
	}))
	t.Cleanup(srv.Close)
	client := api.NewClient("k", api.WithBaseURL(srv.URL))

	loadError := loadExercises(client)()
	whole := withoutSpaces("Error: " + loadError.(errMsg).err.Error())

	headings := map[string]string{"search": "Exercise Search", "table": "Exercise Templates"}
	screens := map[string]func(size tea.WindowSizeMsg) tea.Model{
		"search": func(size tea.WindowSizeMsg) tea.Model {
			m, _ := NewSearchModel(client).Update(size)
			m, _ = m.Update(loadError)
			return m
		},
		"table": func(size tea.WindowSizeMsg) tea.Model {
			m, _ := NewTableModel(client).Update(size)
			m, _ = m.Update(tableLoadExercises(client)())
			return m
		},
	}
	for name, open := range screens {
		for _, width := range []int{2, 3, 9, 20, 40, 60, 80, 120} {
			for _, height := range []int{2, 3, 5, 8, 12, 20, 200} {
				t.Run(fmt.Sprintf("%s %dx%d", name, width, height), func(t *testing.T) {
					view := open(tea.WindowSizeMsg{Width: width, Height: height}).View()
					if got := lipgloss.Height(view); got > height {
						t.Fatalf("screen is %d lines high:\n%s", got, view)
					}

					visible := lipgloss.NewStyle().MaxWidth(width).Render(view)
					showsWhole := strings.Contains(withoutSpaces(visible), whole)
					if height == 200 && !showsWhole {
						t.Errorf("screen has room for the whole error:\n%s", visible)
					}
					// A cut heading has a "…" of its own, which says nothing about the error.
					belowHeading := strings.TrimPrefix(visible, common.CutLine(headings[name], width))
					if showsWhole == strings.Contains(belowHeading, "…") {
						t.Errorf("screen must show either the whole error or that it is cut:\n%s", visible)
					}
				})
			}
		}
	}
}

// withoutSpaces returns text without spaces and line breaks, to find a text that
// is wrapped.
func withoutSpaces(text string) string {
	return strings.Join(strings.Fields(text), "")
}
