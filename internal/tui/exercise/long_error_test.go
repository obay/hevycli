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

// HEV-534: an API error carries the body of the reply, which can have several
// lines. The search must fit the terminal with them too, and keep the search box
// and the start of the error on screen.
func TestSearchFitsShortTerminalsWithLongLoadError(t *testing.T) {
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
	loadError := loadExercises(client)()

	for _, width := range []int{120, 80, 20} {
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
						{fmt.Sprintf("line %d", lines), height >= lines+2},
						{"…", height < lines+2},
						{"Exercise Search", height >= lines+3},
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
