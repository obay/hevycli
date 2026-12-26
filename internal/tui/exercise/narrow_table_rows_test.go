package exercise

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// openTable shows the exercises in a table of a terminal that had the sizes, the
// last one now.
func openTable(exercises []api.ExerciseTemplate, sizes ...tea.WindowSizeMsg) tea.Model {
	m, _ := NewTableModel(nil).Update(tableExercisesLoadedMsg{exercises: exercises})
	for _, size := range sizes {
		m, _ = m.Update(size)
	}
	return m
}

// HEV-579: the table was 4 columns narrower than the terminal and indented its
// names, so a very narrow terminal showed no exercises, and a narrow one cut their
// names without a sign. A name that does not fit ends in "…".
func TestTableShowsExerciseNamesInVeryNarrowTerminals(t *testing.T) {
	exercises := []api.ExerciseTemplate{
		{ID: "T1", Title: "Squat", PrimaryMuscleGroup: "quadriceps", Equipment: "barbell"},
		{ID: "T2", Title: "Lunge", PrimaryMuscleGroup: "glutes", Equipment: "none"},
		{ID: "T3", Title: "腕立て伏せ", PrimaryMuscleGroup: "chest", Equipment: "none"},
	}
	names := map[int][]string{
		1:  {"…", "…", "…"},
		2:  {"S…", "L…", "…"},
		3:  {"Sq…", "Lu…", "腕…"},
		4:  {"Squ…", "Lun…", "腕…"},
		5:  {"Squat", "Lunge", "腕立…"},
		8:  {"Squat", "Lunge", "腕立て…"},
		10: {"Squat", "Lunge", "腕立て伏せ"},
		20: {"Squat", "Lunge", "腕立て伏せ"},
	}
	wide := tea.WindowSizeMsg{Width: 120, Height: 24}
	for width, want := range names {
		size := tea.WindowSizeMsg{Width: width, Height: 24}
		for name, m := range map[string]tea.Model{
			"opened":  openTable(exercises, size),
			"resized": openTable(exercises, wide, size),
		} {
			t.Run(fmt.Sprintf("%s at %d columns", name, width), func(t *testing.T) {
				var lines []string
				for _, line := range strings.Split(onScreen(m, width), "\n") {
					lines = append(lines, strings.TrimSpace(line))
				}
				assert.Contains(t, strings.Join(lines, "\n"), strings.Join(want, "\n"))
			})
		}
	}
}

// At every width the rows and headings fit the terminal, so it cuts none of them:
// a column shows its text whole, or not at all. Only a name can be cut, with "…".
func TestTableRowsFitTheTerminal(t *testing.T) {
	const longName = "Single Arm Overhead Triceps Extension (Dumbbell)"
	exercises := []api.ExerciseTemplate{
		{ID: "T1", Title: longName, PrimaryMuscleGroup: "triceps", Equipment: "resistance_band", IsCustom: true},
	}
	// The narrowest terminal with each column.
	columns := []struct {
		heading, value string
		width          int
	}{
		{"Primary Muscle", "triceps", 44},
		{"Equipment", "resistance_band", 61},
		{"Custom", "Yes", 69},
	}
	for width := 10; width <= 120; width++ {
		t.Run(fmt.Sprintf("%d columns", width), func(t *testing.T) {
			lines := strings.Split(openTable(exercises, tea.WindowSizeMsg{Width: width, Height: 24}).View(), "\n")
			row := -1
			for i, line := range lines {
				if strings.HasPrefix(strings.TrimSpace(line), "Single") {
					row = i
				}
			}
			require.Greater(t, row, 1, "the exercise shows")
			heading, exercise := lines[row-2], lines[row]
			for _, line := range lines[row-2 : row+1] {
				assert.LessOrEqual(t, lipgloss.Width(line), width)
			}

			name, _, cut := strings.Cut(exercise, "…")
			if !cut { // names over 38 columns end in "..." in a table with room for them
				name, _, cut = strings.Cut(exercise, "...")
			}
			require.True(t, cut, "the cut name is marked: %q", exercise)
			name = strings.TrimSpace(name)
			assert.True(t, strings.HasPrefix(longName, name), "%q starts the name", name)
			assert.GreaterOrEqual(t, lipgloss.Width(name), min(width-2, 18), "the name is readable: %q", name)

			assert.Contains(t, heading, "Title")
			for _, column := range columns {
				shown := width >= column.width
				assert.Equal(t, shown, strings.Contains(heading, column.heading), "%s in %q", column.heading, heading)
				assert.Equal(t, shown, strings.Contains(exercise, column.value), "%s in %q", column.value, exercise)
			}
		})
	}
}

// A terminal made wide again shows the table as if it never was narrow.
func TestTableGetsItsColumnsBackInWiderTerminal(t *testing.T) {
	narrow := tea.WindowSizeMsg{Width: 5, Height: 24}
	wide := tea.WindowSizeMsg{Width: 120, Height: 24}

	want := openTable(manyExercises(), wide).View()
	assert.Equal(t, want, openTable(manyExercises(), wide, narrow, wide).View())
}

// HEV-590: the heading, the number of exercises and the loading line were cut at the
// edge of a narrow terminal, with nothing to say so: "2 exercis" at 9 columns.
func TestTableMarksCutLinesInNarrowTerminals(t *testing.T) {
	exercises := []api.ExerciseTemplate{{ID: "T1", Title: "Squat"}, {ID: "T2", Title: "Lunge"}}
	screens := []struct {
		name  string
		msg   tea.Msg // nil while loading
		lines []string
	}{
		{"loading", nil, []string{"Exercise Templates", "Loading exercises..."}},
		{"loaded", tableExercisesLoadedMsg{exercises: exercises}, []string{"Exercise Templates", "2 exercise(s)"}},
		{"load error", tableLoadErrorMsg{err: errors.New("no network")}, []string{"Exercise Templates"}},
	}
	for _, screen := range screens {
		for width := range 25 { // 0 columns: a terminal with no size, which cuts nothing
			t.Run(fmt.Sprintf("%s at %d columns", screen.name, width), func(t *testing.T) {
				m, _ := NewTableModel(nil).Update(screen.msg)
				assertMarksCutLines(t, m, width, screen.lines)
			})
		}
	}
}
