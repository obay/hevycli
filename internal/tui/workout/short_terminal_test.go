package workout

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// shortTerminalSession starts a session on an exercise with the given name, type and
// number of sets, at its middle set, with the longest help bar.
func shortTerminalSession(name, exerciseType string, sets int) tea.Model {
	template := api.ExerciseTemplate{Title: name, Type: exerciseType}
	session := NewSessionModel("Workout", []ExerciseData{{
		Template: template,
		Sets:     slices.Repeat([]SetData{{SetType: api.SetTypeNormal}}, sets),
	}})
	session.templates = []api.ExerciseTemplate{template}
	m := tea.Model(session)
	for i := 0; i < sets/2; i++ {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	return m
}

// HEV-537: Bubble Tea drops the top lines of a screen higher than the terminal. The
// workout screen fits in every terminal, however low or narrow it is.
func TestSessionFitsAShortTerminal(t *testing.T) {
	names := map[string]string{"short name": "Bench Press", "long name": strings.Repeat("Bench Press ", 10)}
	for label, name := range names {
		for _, sets := range []int{0, 1, 20} {
			for _, keys := range []string{"", "x\r"} {
				t.Run(fmt.Sprintf("%s, %d sets, keys %q", label, sets, keys), func(t *testing.T) {
					t.Parallel()
					// The fields of this type have the longest labels.
					m := typeKeys(shortTerminalSession(name, "distance_duration", sets), keys)
					for _, width := range []int{1, 10, 20, 40, 69, 80} {
						for _, height := range []int{1, 2, 3, 4, 6, 8, 10, 12, 14, 18} {
							m, _ = m.Update(tea.WindowSizeMsg{Width: width, Height: height})
							screen := m.View()
							require.LessOrEqual(t, lipgloss.Height(screen), height, "at %dx%d:\n%s", width, height, screen)
							if width >= 10 {
								require.Contains(t, screen, "> ", "the input field at %dx%d", width, height)
							}
						}
					}
				})
			}
		}
	}
}

// HEV-537: a short terminal leaves out the parts that matter least, and only as many
// as it must. The field that the keys act on is always there.
func TestSessionShortTerminalKeepsWhatMattersMost(t *testing.T) {
	const (
		title = "Workout    Duration: 00:0"
		name  = "Bench Press"
		set   = "11    normal"
		count = " more"
		field = "Weight (kg): > "
		reps  = "Reps: > "
		help  = "esc quit"
		wrong = "Cannot read weight"
	)
	all := []string{title, name, set, count, field, reps, help, wrong}
	tests := []struct {
		height int
		keys   string
		want   []string
	}{
		{18, "", []string{title, name, set, count, field, reps, help}},
		{11, "", []string{title, name, set, count, field, reps, help}},
		{8, "", []string{title, name, set, field, reps, help}},
		{7, "", []string{title, name, field, reps, help}},
		{5, "", []string{title, name, field, reps, help}},
		{4, "", []string{title, name, field, reps}},
		{3, "", []string{title, name, field, reps}},
		{2, "", []string{name, field, reps}},
		{1, "", []string{field, reps}},
		{12, "x\r", []string{title, name, set, count, field, reps, help, wrong}},
		{6, "x\r", []string{title, name, field, reps, help, wrong}},
		{4, "x\r", []string{title, name, field, reps, wrong}},
		{2, "x\r", []string{field, reps, wrong}},
		{1, "x\r", []string{field}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d rows, keys %q", tt.height, tt.keys), func(t *testing.T) {
			// At 69 columns there is no exercise list, which has the name too.
			session := shortTerminalSession(name, "weight_reps", 21).(SessionModel)
			session.templates = nil // for a help bar of two lines
			m, _ := session.Update(tea.WindowSizeMsg{Width: 69, Height: tt.height})
			screen := typeKeys(m, tt.keys).View()
			for _, part := range all {
				if slices.Contains(tt.want, part) {
					assert.Contains(t, screen, part)
				} else {
					assert.NotContains(t, screen, part)
				}
			}
			assert.LessOrEqual(t, lipgloss.Height(screen), tt.height, "the screen must not be higher than the terminal:\n%s", screen)
		})
	}
}

// HEV-574: the blank lines, the counts and the whole of a long name came back as soon
// as they fitted with one set, in rows that had shown sets: 5 sets were all there at 13
// rows, and 1 of them at 14. The same rows had shown notes.
func TestSessionShowsNoFewerSetsInATallerTerminal(t *testing.T) {
	const notes = 6
	names := map[string]string{"short name": "Bench Press", "long name": strings.Repeat("Bench Press ", 10)}
	for label, name := range names {
		for _, sets := range []int{1, 2, 5, 8, 20} {
			for _, keys := range []string{"", "x\r"} {
				t.Run(fmt.Sprintf("%s, %d sets, keys %q", label, sets, keys), func(t *testing.T) {
					t.Parallel()
					session := shortTerminalSession(name, "weight_reps", sets).(SessionModel)
					session.exercises[0].Notes = strings.TrimSpace(strings.Repeat("Cue\n", notes))
					m := typeKeys(session, keys)
					setsBefore, notesBefore := 0, 0
					for height := 8; height <= 40; height++ {
						m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: height})
						screen := m.View()
						setsShown, notesShown := strings.Count(screen, "normal"), strings.Count(screen, "Cue")
						assert.GreaterOrEqual(t, setsShown, setsBefore, "sets at %d rows:\n%s", height, screen)
						if setsShown == setsBefore {
							assert.GreaterOrEqual(t, notesShown, notesBefore, "lines of notes at %d rows:\n%s", height, screen)
						}
						assert.LessOrEqual(t, lipgloss.Height(screen), height, "rows of the screen")
						setsBefore, notesBefore = setsShown, notesShown
					}
					assert.Equal(t, min(sets, 7), setsBefore, "sets at 40 rows")
					assert.Equal(t, notes, notesBefore, "lines of notes at 40 rows")
				})
			}
		}
	}
}

// HEV-574: a set takes no more lines than the count that stands for it, so the screen
// shows the set where only one of them fits.
func TestSessionShowsASetInTheLineOfItsCount(t *testing.T) {
	tests := []struct {
		sets   int
		height int
		keys   string
	}{
		{2, 9, ""},
		{3, 10, ""}, // the middle one is current: a count above and one below
		{2, 11, "x\r"},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d sets, %d rows, keys %q", tt.sets, tt.height, tt.keys), func(t *testing.T) {
			m, _ := shortTerminalSession("Bench Press", "weight_reps", tt.sets).Update(tea.WindowSizeMsg{Width: 80, Height: tt.height})
			screen := typeKeys(m, tt.keys).View()
			assert.Equal(t, tt.sets, strings.Count(screen, "normal"), "sets:\n%s", screen)
			assert.NotContains(t, screen, " more")
			assert.LessOrEqual(t, lipgloss.Height(screen), tt.height, "rows of the screen")
		})
	}
}

// HEV-576: the blank lines and the help bar came back in rows that had shown exercises
// in the list beside the sets: of 30 exercises, 8 were there at 12 rows and 5 at 13.
func TestSessionShowsNoFewerExercisesInATallerTerminal(t *testing.T) {
	const total = 30
	for _, current := range []int{1, total / 2, total} {
		for _, notes := range []int{0, 1, 6} {
			for _, keys := range []string{"", "x\r"} {
				t.Run(fmt.Sprintf("exercise %d, %d lines of notes, keys %q", current, notes, keys), func(t *testing.T) {
					t.Parallel()
					session := longListSession(total, nil).(SessionModel)
					session.exercises[current-1].Notes = strings.TrimSpace(strings.Repeat("Cue\n", notes))
					m := tea.Model(session)
					for i := 1; i < current; i++ {
						m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
					}
					m = typeKeys(m, keys)

					before := 0
					for height := 1; height <= 40; height++ {
						m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: height})
						screen := m.View()
						shown := 0
						for _, line := range strings.Split(screen, "\n") {
							if listedExercise.MatchString(line) {
								shown++
							}
						}
						assert.GreaterOrEqual(t, shown, before, "exercises at %d rows:\n%s", height, screen)
						assert.LessOrEqual(t, lipgloss.Height(screen), height, "rows of the screen")
						before = shown
					}
					// The blank lines are back, and take no exercise from the list.
					screen := m.View()
					assert.Empty(t, strings.TrimSpace(strings.Split(screen, "\n")[1]), "the line below the header:\n%s", screen)
					assert.Equal(t, total, before, "exercises at 40 rows")
				})
			}
		}
	}
}

// HEV-603: to find what fits, the session wrapped every text and drew the sets table
// again at each step, so a screen of a short terminal took up to 11 times the work of
// the same screen without a height to fit. It counts allocations, because time depends
// on the machine.
func TestSessionFitsItsScreenWithLittleWork(t *testing.T) {
	const most = 7 // times the work of the same screen without a height
	list := longListSession(30, nil).(SessionModel)
	list.exercises[0].Notes = strings.TrimSpace(strings.Repeat("Cue\n", 6))
	sets := shortTerminalSession("Bench Press", "distance_duration", 20)
	for _, screen := range []struct {
		name string
		m    tea.Model
	}{{"20 sets", sets}, {"20 sets, input error", typeKeys(sets, "x\r")}, {"30 exercises, notes", list}} {
		for _, width := range []int{20, 40} {
			t.Run(fmt.Sprintf("%s at %d columns", screen.name, width), func(t *testing.T) {
				work := func(height int) float64 {
					m, _ := screen.m.Update(tea.WindowSizeMsg{Width: width, Height: height})
					return testing.AllocsPerRun(1, func() { _ = m.View() })
				}
				whole := work(0)
				for height := 1; height <= 30; height += 3 {
					assert.LessOrEqual(t, work(height), most*whole, "allocations at %d rows, %v without a height", height, whole)
				}
			})
		}
	}
}
