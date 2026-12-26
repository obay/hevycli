package exercise

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// pressTimes sends the same key several times.
func pressTimes(m tea.Model, key tea.KeyType, times int) tea.Model {
	for range times {
		m, _ = m.Update(tea.KeyMsg{Type: key})
	}
	return m
}

// HEV-532: Bubble Tea drops the top lines of a screen that is higher than the
// terminal, so the table must never be higher, and the search box and the chosen
// exercise must stay on it.
func TestTableFitsShortTerminals(t *testing.T) {
	loaded := tableExercisesLoadedMsg{exercises: manyExercises()}
	tall := tea.WindowSizeMsg{Width: 80, Height: 40}
	// Each opens the table with "lift" typed in the search box and Lift 12 chosen.
	states := map[string]func(size tea.WindowSizeMsg) tea.Model{
		"moved down": func(size tea.WindowSizeMsg) tea.Model {
			m, _ := searchTable(size, "lift").Update(loaded)
			return pressTimes(pressTimes(m, tea.KeyEnter, 1), tea.KeyDown, 12)
		},
		"moved up": func(size tea.WindowSizeMsg) tea.Model {
			m, _ := searchTable(size, "lift").Update(loaded)
			return pressTimes(pressTimes(pressTimes(m, tea.KeyEnter, 1), tea.KeyDown, 30), tea.KeyUp, 18)
		},
		"resized": func(size tea.WindowSizeMsg) tea.Model {
			m, _ := searchTable(tall, "lift").Update(loaded)
			m, _ = pressTimes(pressTimes(m, tea.KeyEnter, 1), tea.KeyDown, 12).Update(size)
			return m
		},
		"search box open": func(size tea.WindowSizeMsg) tea.Model {
			m, _ := searchTable(size, "lift").Update(loaded)
			m = pressTimes(pressTimes(m, tea.KeyEnter, 1), tea.KeyDown, 12)
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})
			return m
		},
	}
	for name, open := range states {
		for _, width := range []int{120, 80, 40, 25, 20} {
			for height := 2; height <= 30; height++ {
				t.Run(fmt.Sprintf("%s %dx%d", name, width, height), func(t *testing.T) {
					view := open(tea.WindowSizeMsg{Width: width, Height: height}).View()
					if got := lipgloss.Height(view); got > height {
						t.Fatalf("screen is %d lines high:\n%s", got, view)
					}
					for _, want := range []string{"> lift", "Lift 12"} {
						if !strings.Contains(view, want) {
							t.Errorf("screen does not show %q:\n%s", want, view)
						}
					}
				})
			}
		}
	}
}

// The screens without rows must fit too.
func TestTableFitsShortTerminalsWithoutRows(t *testing.T) {
	states := []struct {
		name string
		msg  tea.Msg
		text string
		want string
	}{
		{"loading", nil, "", "Loading exercises..."},
		{"load error", tableLoadErrorMsg{err: errors.New("no network")}, "", "Error: no network"},
		{"no match", tableExercisesLoadedMsg{exercises: manyExercises()}, "zzz", "> zzz"},
	}
	for _, state := range states {
		for height := 2; height <= 30; height++ {
			t.Run(fmt.Sprintf("%s %d rows", state.name, height), func(t *testing.T) {
				m := searchTable(tea.WindowSizeMsg{Width: 80, Height: height}, state.text)
				if state.msg != nil {
					m, _ = m.Update(state.msg)
				}
				view := m.View()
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

// A short terminal loses the parts that matter least first, and gets them back
// when it is made higher.
func TestTableKeepsItsPartsWhereTheyFit(t *testing.T) {
	parts := []struct {
		text string
		rows int // the lowest terminal that shows it
	}{
		{"50 exercise(s)", 7},
		{"Primary Muscle", 6},
		{"Exercise Templates", 4},
		{"q quit", 3},
	}
	m, _ := NewTableModel(nil).Update(tableExercisesLoadedMsg{exercises: manyExercises()})
	for height := 2; height <= 30; height++ {
		m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: height})
		view := m.View()
		for _, part := range parts {
			if got, want := strings.Contains(view, part.text), height >= part.rows; got != want {
				t.Errorf("%d rows: shows %q = %v, want %v", height, part.text, got, want)
			}
		}
		if got, want := strings.Contains(view, "\n\n"), height >= 12; got != want {
			t.Errorf("%d rows: has empty lines = %v, want %v", height, got, want)
		}
	}
}
