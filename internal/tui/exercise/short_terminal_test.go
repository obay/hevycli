package exercise

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/obay/hevycli/internal/api"
)

// manyExercises returns more exercises than fit on one screen.
func manyExercises() []api.ExerciseTemplate {
	exercises := make([]api.ExerciseTemplate, 50)
	for i := range exercises {
		exercises[i] = api.ExerciseTemplate{
			ID:                 fmt.Sprintf("T%02d", i),
			Title:              fmt.Sprintf("Lift %02d", i),
			PrimaryMuscleGroup: "chest",
			Equipment:          "barbell",
		}
	}
	return exercises
}

// Bubble Tea drops the top lines of a screen that is higher than the terminal,
// so the search must never be higher, and the search box and the chosen exercise
// must stay on it.
func TestSearchFitsShortTerminals(t *testing.T) {
	models := map[string]func() tea.Model{
		"search": func() tea.Model {
			m, _ := NewSearchModel(nil).Update(exercisesLoadedMsg{exercises: manyExercises()})
			return m
		},
		"picker": func() tea.Model { return NewPickerModel(manyExercises(), "back to workout") },
	}
	for name, newModel := range models {
		for _, width := range []int{120, 80, 30, 25, 20} {
			for height := 2; height <= 30; height++ {
				t.Run(fmt.Sprintf("%s %dx%d", name, width, height), func(t *testing.T) {
					m := typeSearch(newModel(), tea.WindowSizeMsg{Width: width, Height: height}, "lift")
					// Far enough to leave the first page at every height.
					for range 12 {
						m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
					}
					view := m.View()
					if got := lipgloss.Height(view); got > height {
						t.Fatalf("screen is %d lines high:\n%s", got, view)
					}
					for _, want := range []string{"lift", "Lift 12"} {
						if !strings.Contains(view, want) {
							t.Errorf("screen does not show %q:\n%s", want, view)
						}
					}
				})
			}
		}
	}
}

// The screens without a list must fit too.
func TestSearchFitsShortTerminalsWithoutRows(t *testing.T) {
	loaded := exercisesLoadedMsg{exercises: manyExercises()}
	states := []struct {
		name string
		msg  tea.Msg
		text string
		want string
	}{
		{"loading", nil, "", "Loading exercises..."},
		{"load error", errMsg{err: errors.New("no network")}, "", "Error: no network"},
		{"no match", loaded, "zzz", "No items."},
	}
	for _, state := range states {
		for height := 2; height <= 30; height++ {
			t.Run(fmt.Sprintf("%s %d rows", state.name, height), func(t *testing.T) {
				var m tea.Model = NewSearchModel(nil)
				if state.msg != nil {
					m, _ = m.Update(state.msg)
				}
				view := typeSearch(m, tea.WindowSizeMsg{Width: 80, Height: height}, state.text).View()
				if got := lipgloss.Height(view); got > height {
					t.Fatalf("screen is %d lines high:\n%s", got, view)
				}
				if !strings.Contains(view, state.want) {
					t.Errorf("screen does not show %q:\n%s", state.want, view)
				}
			})
		}
	}
}

// A short terminal loses the parts that matter least first.
func TestSearchKeepsItsPartsWhereTheyFit(t *testing.T) {
	parts := []struct {
		text string
		rows int // the lowest terminal that shows it
	}{
		{"Exercise Templates", 17},
		{"50 exercises found", 6},
		{"Exercise Search", 5},
		{"chest", 4},
		{"esc quit", 3},
	}
	for height := 2; height <= 30; height++ {
		m, _ := NewSearchModel(nil).Update(exercisesLoadedMsg{exercises: manyExercises()})
		m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: height})
		view := m.View()
		for _, part := range parts {
			if got, want := strings.Contains(view, part.text), height >= part.rows; got != want {
				t.Errorf("%d rows: shows %q = %v, want %v", height, part.text, got, want)
			}
		}
	}
}
