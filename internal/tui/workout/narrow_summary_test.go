package workout

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// closingSummary is the summary of a workout finished in a terminal of the given width;
// 0 is a terminal that reports no size.
func closingSummary(width int) string {
	m := tea.Model(NewSessionModel("Upper Body Strength", []ExerciseData{
		{Template: api.ExerciseTemplate{Title: "Incline Bench Press"}, Sets: make([]SetData, 3)},
		{Template: api.ExerciseTemplate{Title: "Row"}, Sets: make([]SetData, 12), Done: true},
	}))
	if width > 0 {
		m, _ = m.Update(tea.WindowSizeMsg{Width: width, Height: 24})
	}
	return typeKeys(m, "f").(SessionModel).renderSummary()
}

// summaryLine returns the line of a closing summary that starts with start.
func summaryLine(t *testing.T, screen, start string) string {
	t.Helper()
	for _, line := range strings.Split(screen, "\n") {
		if strings.HasPrefix(line, start) {
			return line
		}
	}
	require.Fail(t, "no line starts with "+start, screen)
	return ""
}

// HEV-592: Bubble Tea cuts a line wider than the terminal without a sign. The closing
// summary ends the workout title and the exercise names that it cuts in "…", and
// shows how many sets are done after a cut name.
func TestSessionSummaryMarksTheNamesItCuts(t *testing.T) {
	tests := []struct {
		width             int
		title, bench, row string
	}{
		{0, "Title: Upper Body Strength", "○ Incline Bench Press (0/3 sets)", "✓ Row (0/12 sets)"},
		{32, "Title: Upper Body Strength", "○ Incline Bench Press (0/3 sets)", "✓ Row (0/12 sets)"},
		{31, "Title: Upper Body Strength", "○ Incline Bench Pre… (0/3 sets)", "✓ Row (0/12 sets)"},
		{20, "Title: Upper Body S…", "○ Inclin… (0/3 sets)", "✓ Row (0/12 sets)"},
		{14, "Title: Upper …", "○ … (0/3 sets)", "✓ Row (0/12 s…"},
		{13, "Title: Upper…", "○ Incline Be…", "✓ Row (0/12 …"},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d columns", tt.width), func(t *testing.T) {
			screen := closingSummary(tt.width)
			assert.Equal(t, tt.title, summaryLine(t, screen, "Title:"))
			assert.Equal(t, tt.bench, summaryLine(t, screen, "○"))
			assert.Equal(t, tt.row, summaryLine(t, screen, "✓"))
		})
	}
}

// HEV-592: no line of the closing summary is wider than the terminal, so Bubble Tea
// cuts none of them, and a narrow terminal takes no more lines than a wide one.
func TestSessionSummaryFitsANarrowTerminal(t *testing.T) {
	lines := lipgloss.Height(closingSummary(80))
	for width := 1; width <= 40; width++ {
		screen := closingSummary(width)
		assert.LessOrEqual(t, lipgloss.Width(screen), width, "at %d columns:\n%s", width, screen)
		assert.Equal(t, lines, lipgloss.Height(screen), "at %d columns:\n%s", width, screen)
	}
}
