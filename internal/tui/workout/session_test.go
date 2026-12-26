package workout

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-162, HEV-163: names in the exercise list are cut by visible characters, so a cut never
// leaves half an accented letter or emoji, and only names over 18 columns are
// cut.
func TestSessionExerciseListCutsLongNamesByCharacter(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  string
	}{
		{"accented, 19 characters", strings.Repeat("é", 19), strings.Repeat("é", 15) + "..."},
		{"emoji at the cut", strings.Repeat("a", 13) + "💪💪💪💪💪", strings.Repeat("a", 13) + "💪..."},
		{"flag at the cut", strings.Repeat("a", 14) + "🇨🇦🇨🇦🇨🇦", strings.Repeat("a", 14) + "..."},
		{"separate accents that fit", strings.Repeat("e\u0301", 18), strings.Repeat("e\u0301", 18)},
		{"double-width characters", strings.Repeat("腕", 18), strings.Repeat("腕", 7) + "..."},
		{"accented, 18 characters", strings.Repeat("é", 18), strings.Repeat("é", 18)},
		{"ASCII, 19 characters", strings.Repeat("a", 19), strings.Repeat("a", 15) + "..."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m tea.Model = NewSessionModel("Push", []ExerciseData{{Template: api.ExerciseTemplate{Title: tt.title}}})
			m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
			// "● " marks the current exercise in the list; the detail panel,
			// which shows the full name, has no such mark. The trailing space
			// is the panel's padding: nothing follows the name.
			assert.Regexp(t, `● +`+strings.ReplaceAll(tt.want, ".", `\.`)+" ", m.View())
		})
	}
}

// HEV-290: text stored in Hevy reaches every session screen without the control
// characters in it, which a terminal would run as escape sequences. The session
// itself keeps the text as stored, because it is saved back to Hevy.
func TestSessionScreensPrintNoControlCharacters(t *testing.T) {
	const title, exercise = "Push\x1b\u009b\nday", "Bench\x1b\a\npress"
	const notes, setType = "Slow\x1bdown\r\nthen\u009bup", "warm\x1bup"
	routine := &api.Routine{Title: title, Exercises: []api.Exercise{{
		Title: exercise,
		Notes: notes,
		Sets:  []api.Set{{SetType: setType}},
	}}}

	var m tea.Model = NewSessionFromRoutine(routine, nil)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	live := m.View()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f")})
	finish := m.(SessionModel).renderSummary()

	tests := []struct {
		name   string
		screen string
		want   map[string]int // cleaned text and how often the screen shows it
	}{
		{"live", live, map[string]int{
			"Push   day":    1,
			"Bench   press": 2, // exercise list and heading
			"Slow down":     1,
			"then up":       1,
			"warm up":       1,
		}},
		{"finish", finish, map[string]int{"Push   day": 1, "Bench   press": 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for text, count := range tt.want {
				assert.Equal(t, count, strings.Count(tt.screen, text), "%q in %q", text, tt.screen)
			}
			for _, r := range tt.screen {
				assert.False(t, unicode.IsControl(r) && r != '\n', "control character %q", r)
			}
		})
	}

	assert.Regexp(t, `Slow down *\n *then up`, live, "notes keep their line breaks")

	session := m.(SessionModel)
	assert.Equal(t, title, session.GetTitle())
	assert.Equal(t, exercise, session.GetExercises()[0].Template.Title)
	assert.Equal(t, notes, session.GetExercises()[0].Notes)
}

// typeKeys sends keys to the session one at a time; "\r" is Enter and "\t" is Tab.
func typeKeys(m tea.Model, keys string) tea.Model {
	for _, r := range keys {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
		switch r {
		case '\r':
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case '\t':
			msg = tea.KeyMsg{Type: tea.KeyTab}
		}
		m, _ = m.Update(msg)
	}
	return m
}

// newTestSession starts a session on one exercise of the given type with one set.
func newTestSession(exerciseType string) tea.Model {
	var m tea.Model = NewSessionModel("Workout", []ExerciseData{{
		Template: api.ExerciseTemplate{Title: "Exercise", Type: exerciseType},
		Sets:     []SetData{{SetType: api.SetTypeNormal}},
	}})
	m, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	return m
}

// HEV-348: the session asks for what the exercise's type measures, and shows a
// saved set in the same terms.
func TestSessionShowsTheFieldsOfTheExerciseType(t *testing.T) {
	tests := []struct {
		exerciseType string
		keys         string
		want         []string
		wantNot      []string
	}{
		{"duration", "90\r", []string{"Time", "1:30"}, []string{"Weight", "Reps", "Distance"}},
		{"distance_duration", "5000\t1:02:03\r", []string{"Distance", "Time", "5000 m", "1:02:03"}, []string{"Weight", "Reps"}},
		{"weight_reps", "61.25\t8\r", []string{"Weight", "Reps", "61.25 kg"}, []string{"Time", "Distance"}},
		{"", "60\t8\r", []string{"Weight", "Reps", "60 kg"}, []string{"Time", "Distance"}},
	}
	for _, tt := range tests {
		t.Run(tt.exerciseType, func(t *testing.T) {
			screen := typeKeys(newTestSession(tt.exerciseType), tt.keys).View()
			for _, text := range tt.want {
				assert.Contains(t, screen, text)
			}
			for _, text := range tt.wantNot {
				assert.NotContains(t, screen, text)
			}
		})
	}
}

// HEV-348: a value that cannot be read is reported and the set stays open, so it
// is never saved without the value or with a wrong one.
func TestSessionRefusesAValueItCannotRead(t *testing.T) {
	tests := []struct{ name, exerciseType, keys string }{
		{"seconds over 59", "duration", "1:75\r"},
		{"minutes over 59 after hours", "duration", "1:60:00\r"},
		{"unfinished time", "duration", "1:\r"},
		{"decimal time", "duration", "1.5\r"},
		{"negative time", "duration", "-5\r"},
		{"decimal distance", "distance_duration", "5.2\r"},
		{"weight with a comma", "weight_reps", "60,5\r"},
		{"weight with an exponent", "weight_reps", "1e5\r"},
		{"second field", "weight_reps", "60\tx\r"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := typeKeys(newTestSession(tt.exerciseType), strings.TrimSuffix(tt.keys, "\r"))
			assert.NotContains(t, m.View(), "Cannot read")
			m = typeKeys(m, "\r")
			assert.Contains(t, m.View(), "Cannot read")
			assert.False(t, m.(SessionModel).GetExercises()[0].Sets[0].Complete)
		})
	}
}

// HEV-348: the n that adds a set is a command, not the first letter of the new
// set's value.
func TestSessionNewSetStartsEmpty(t *testing.T) {
	m := typeKeys(newTestSession("weight_reps"), "50\t8\r"+"n"+"60\t5\r")

	sets := m.(SessionModel).GetExercises()[0].Sets
	assert.Len(t, sets, 2)
	assert.True(t, sets[1].Complete)
	assert.Contains(t, m.View(), "60 kg")
}

// HEV-366: a blank session says how to add an exercise and what leaving the choice
// does. A session from a routine does not offer it, and there a is not a shortcut.
func TestSessionScreensSayHowToAddAnExercise(t *testing.T) {
	key := func(m tea.Model, r rune) tea.Model {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		return m
	}
	templates := []api.ExerciseTemplate{{ID: "SQUAT", Title: "Squat", Type: "weight_reps"}}
	var m tea.Model = NewBlankSession("New Workout", templates)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	assert.Contains(t, m.View(), "Squat")
	assert.Contains(t, m.View(), "esc cancel workout")

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	assert.Contains(t, m.View(), "0/1 exercises")
	assert.Contains(t, m.View(), "a add exercise")

	m = key(m, 'a')
	assert.Contains(t, m.View(), "esc back to workout")

	m = key(newTestSession("weight_reps"), 'a')
	assert.NotContains(t, m.View(), "add exercise")
	assert.NotContains(t, m.View(), "back to workout")
}

// leaveKeys are the keys that leave the current set without enter.
var leaveKeys = []struct {
	name string
	msg  tea.KeyMsg
}{
	{"f", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f")}},
	{"n", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")}},
	{"a", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")}},
	{"up", tea.KeyMsg{Type: tea.KeyUp}},
	{"down", tea.KeyMsg{Type: tea.KeyDown}},
	{"left", tea.KeyMsg{Type: tea.KeyLeft}},
	{"shift+tab", tea.KeyMsg{Type: tea.KeyShiftTab}},
	{"right", tea.KeyMsg{Type: tea.KeyRight}},
}

// newMiddleSession starts a session on the second of three sets of the second of
// three exercises, so that every key in leaveKeys has somewhere to go.
func newMiddleSession() tea.Model {
	exercises := make([]ExerciseData, 3)
	for i := range exercises {
		exercises[i] = ExerciseData{
			Template: api.ExerciseTemplate{Title: "Exercise", Type: "weight_reps"},
			Sets:     make([]SetData, 3),
		}
	}
	session := NewSessionModel("Workout", exercises)
	session.templates = []api.ExerciseTemplate{{ID: "SQUAT", Title: "Squat", Type: "weight_reps"}}
	var m tea.Model = session
	m, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	return m
}

// HEV-373: a key that leaves a set saves the values typed for it, as enter does.
func TestSessionSavesTypedValuesWhenAKeyLeavesTheSet(t *testing.T) {
	for _, key := range leaveKeys {
		t.Run(key.name, func(t *testing.T) {
			m, _ := typeKeys(newMiddleSession(), "60\t8").Update(key.msg)

			set := m.(SessionModel).GetExercises()[1].Sets[1]
			assert.True(t, set.Complete)
			if assert.NotNil(t, set.Weight) && assert.NotNil(t, set.Reps) {
				assert.Equal(t, 60.0, *set.Weight)
				assert.Equal(t, 8, *set.Reps)
			}
		})
	}
}

// HEV-373: a value that cannot be read keeps the session on its set, with the
// reason and the typed text still on the screen.
func TestSessionStaysOnTheSetWhenATypedValueCannotBeRead(t *testing.T) {
	for _, key := range leaveKeys {
		t.Run(key.name, func(t *testing.T) {
			m, cmd := typeKeys(newMiddleSession(), "60,5").Update(key.msg)

			assert.Nil(t, cmd)
			assert.Contains(t, m.View(), "Cannot read weight")
			assert.Contains(t, m.View(), "60,5")
			session := m.(SessionModel)
			assert.False(t, session.IsFinished())
			assert.Len(t, session.GetExercises()[1].Sets, 3)
			assert.False(t, session.GetExercises()[1].Sets[1].Complete)
		})
	}
}

// HEV-373: looking at a set without changing it does not log it.
func TestSessionDoesNotCompleteAnUntouchedSet(t *testing.T) {
	for _, key := range leaveKeys {
		t.Run(key.name, func(t *testing.T) {
			m, _ := newMiddleSession().Update(key.msg)
			assert.False(t, m.(SessionModel).GetExercises()[1].Sets[1].Complete)
		})
	}
}

// HEV-460: spaces around a value do not change it, so typing one does not log the set.
func TestSessionDoesNotCompleteASetForASpace(t *testing.T) {
	for _, key := range leaveKeys {
		t.Run("empty set/"+key.name, func(t *testing.T) {
			m, _ := typeKeys(newMiddleSession(), " \t ").Update(key.msg)
			assert.False(t, m.(SessionModel).GetExercises()[1].Sets[1].Complete)
		})

		t.Run("set with values/"+key.name, func(t *testing.T) {
			weight, reps := 60.0, 8
			session := newMiddleSession().(SessionModel)
			session.exercises[1].Sets[1] = SetData{Weight: &weight, Reps: &reps}
			session.loadCurrentSet()

			m, _ := typeKeys(session, " \t ").Update(key.msg)
			assert.False(t, m.(SessionModel).GetExercises()[1].Sets[1].Complete)
		})
	}
}

// HEV-373: an exercise is done when the values saved by f complete its last set,
// and no longer done when n gives it another set to log.
func TestSessionDoneFollowsTheSetsSavedWithoutEnter(t *testing.T) {
	m := typeKeys(newTestSession("weight_reps"), "60\t8f")
	assert.True(t, m.(SessionModel).GetExercises()[0].Done)

	m = typeKeys(newTestSession("weight_reps"), "60\t8n")
	assert.False(t, m.(SessionModel).GetExercises()[0].Done)
}

// HEV-373: a save can stay on the same set. Text typed after it is a new change,
// also when it is what the set held before that save.
func TestSessionSavesACorrectionAfterASaveThatStaysOnTheSet(t *testing.T) {
	press := func(m tea.Model, keys ...tea.KeyType) tea.Model {
		for _, key := range keys {
			m, _ = m.Update(tea.KeyMsg{Type: key})
		}
		return m
	}

	t.Run("enter on the last set", func(t *testing.T) {
		minute := 60
		var m tea.Model = NewSessionModel("Workout", []ExerciseData{{
			Template: api.ExerciseTemplate{Title: "Plank", Type: "duration"},
			Sets:     []SetData{{DurationSeconds: &minute, Complete: true}},
		}})
		m = typeKeys(press(m, tea.KeyCtrlU), "90\r")
		assert.Equal(t, 90, *m.(SessionModel).GetExercises()[0].Sets[0].DurationSeconds)

		m = typeKeys(press(m, tea.KeyCtrlU), "1:00f")
		assert.Equal(t, 60, *m.(SessionModel).GetExercises()[0].Sets[0].DurationSeconds)
	})

	t.Run("a, then esc in the search", func(t *testing.T) {
		m := press(typeKeys(newMiddleSession(), "60\t8a"), tea.KeyEsc)
		assert.NotNil(t, m.(SessionModel).GetExercises()[1].Sets[1].Weight)

		m = press(m, tea.KeyCtrlU, tea.KeyTab, tea.KeyCtrlU)
		set := typeKeys(m, "f").(SessionModel).GetExercises()[1].Sets[1]
		assert.Nil(t, set.Weight)
		assert.Nil(t, set.Reps)
	})
}

// newSessionWithoutSets starts a session from a routine whose first exercise has no
// sets.
func newSessionWithoutSets() tea.Model {
	var m tea.Model = NewSessionFromRoutine(&api.Routine{Title: "Push", Exercises: []api.Exercise{
		{Title: "Bench press"},
		{Title: "Squat", Sets: []api.Set{{SetType: api.SetTypeNormal}}},
	}}, nil)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	return m
}

// HEV-450: values typed for an exercise without sets become its first set.
func TestSessionSavesTypedValuesForAnExerciseWithoutSets(t *testing.T) {
	tests := []struct {
		name     string
		key      tea.KeyMsg
		wantSets int
	}{
		{"enter", tea.KeyMsg{Type: tea.KeyEnter}, 1},
		{"right", tea.KeyMsg{Type: tea.KeyRight}, 1},
		{"f", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f")}, 1},
		{"n", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")}, 2}, // and an empty one
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := typeKeys(newSessionWithoutSets(), "60\t8").Update(tt.key)

			ex := m.(SessionModel).GetExercises()[0]
			if !assert.Len(t, ex.Sets, tt.wantSets) {
				return
			}
			weight, reps := 60.0, 8
			assert.Equal(t, SetData{Weight: &weight, Reps: &reps, SetType: api.SetTypeNormal, Complete: true}, ex.Sets[0])
			assert.Equal(t, tt.wantSets == 1, ex.Done)
		})
	}
}

// HEV-450: a value that cannot be read is reported there too, and adds no set.
func TestSessionRefusesAnUnreadableValueForAnExerciseWithoutSets(t *testing.T) {
	m := typeKeys(newSessionWithoutSets(), "60,5\r")

	assert.Contains(t, m.View(), "Cannot read weight")
	assert.Contains(t, m.View(), "60,5")
	assert.Empty(t, m.(SessionModel).GetExercises()[0].Sets)
}

// HEV-450: an exercise without sets gets none when no value was typed for it.
func TestSessionAddsNoSetWithoutAValue(t *testing.T) {
	for _, keys := range []string{"\r", " \r", "f", " f"} {
		m := typeKeys(newSessionWithoutSets(), keys)
		assert.Empty(t, m.(SessionModel).GetExercises()[0].Sets, "%q", keys)
	}
}

// HEV-389: several letters can arrive as one message, and text that spells a key's
// name is not that key. It goes into the focused field like any other text.
func TestSessionTypedKeyNamesAreNotKeys(t *testing.T) {
	words := []string{
		"esc", "ctrl+c", "tab", "enter", "up", "down", "left", "right", "shift+tab",
		"spacebar", "win+a", "caps lock",
	}
	for _, word := range words {
		t.Run(word, func(t *testing.T) {
			before := typeKeys(newMiddleSession(), "6").(SessionModel)
			m, _ := before.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(word)})

			after := m.(SessionModel)
			assert.NotContains(t, after.View(), "Workout cancelled")
			assert.Equal(t, before.GetExercises(), after.GetExercises(), "no set is saved")
			assert.Equal(t, before.currentExercise, after.currentExercise)
			assert.Equal(t, before.currentSet, after.currentSet)
			assert.Equal(t, before.currentField, after.currentField)
			want := ("6" + word)[:min(len(word)+1, weightField.limit)]
			assert.Equal(t, want, after.inputs[after.currentField].Value())
		})
	}
}

// HEV-444: letters pressed quickly, or a key held down, can arrive as one message.
// Each letter must act as if it had arrived on its own.
func TestSessionLettersArrivingTogetherAllAct(t *testing.T) {
	for _, keys := range []string{
		"nn", "nnn", // new sets
		"60", "62.5", // only a value
		"60n", "n60", "60n70n", // values and new sets
		"60f",         // a value, then finish
		"60,5n", "xn", // a value that cannot be read
		"asq", "60asq", // add an exercise, then search
	} {
		t.Run(keys, func(t *testing.T) {
			want := typeKeys(newMiddleSession(), keys).(SessionModel)
			m, _ := newMiddleSession().Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(keys)})

			got := m.(SessionModel)
			assert.Equal(t, want.GetExercises(), got.GetExercises())
			assert.Equal(t, want.IsFinished(), got.IsFinished())
			got.startTime = want.startTime // the screen shows the time since then
			assert.Equal(t, want.View(), got.View())
		})
	}
}

// HEV-444: two quick presses of n add two sets and leave the number box empty.
func TestSessionNewSetTwiceInOneMessage(t *testing.T) {
	m, _ := newTestSession("weight_reps").Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("nn")})

	session := m.(SessionModel)
	assert.Len(t, session.GetExercises()[0].Sets, 3)
	assert.Empty(t, session.inputs[0].Value())
}

// HEV-444: f ends the session, so letters that arrive with it change nothing more.
func TestSessionIgnoresLettersAfterFinish(t *testing.T) {
	m, cmd := newTestSession("weight_reps").Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("60fnn")})

	session := m.(SessionModel)
	assert.True(t, session.IsFinished())
	assert.Len(t, session.GetExercises()[0].Sets, 1)
	if assert.NotNil(t, cmd) {
		assert.Equal(t, tea.Quit(), cmd())
	}
}

// HEV-444: pasted text is not typed, so its letters are no shortcuts.
func TestSessionPastedTextIsNoShortcut(t *testing.T) {
	for _, text := range []string{"n", "nn", "f", "a", "fan"} {
		t.Run(text, func(t *testing.T) {
			before := newMiddleSession().(SessionModel)
			m, _ := before.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text), Paste: true})

			after := m.(SessionModel)
			assert.Equal(t, before.GetExercises(), after.GetExercises())
			assert.False(t, after.IsFinished())
			assert.Nil(t, after.picker)
			assert.Equal(t, text, after.inputs[0].Value())
		})
	}
}

// HEV-401: Bubble Tea cuts every line at the terminal width, so a help bar wider
// than a standard 80-column terminal hides its last keys.
func TestSessionHelpFitsIn80Columns(t *testing.T) {
	m := newTestSession("weight_reps")
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	shown := lipgloss.NewStyle().MaxWidth(80).Render(m.View())
	help := shown[strings.LastIndex(shown, "\n")+1:]
	for _, key := range []string{"tab ", "enter save", "↑↓ set", "←→ exercise", "n new set", "f finish", "esc quit"} {
		assert.Contains(t, help, key)
	}
}

// HEV-405: beside the exercise list an 80-column terminal has 50 columns for the
// fields, less than two long ones need. Each label stays on one line with its value,
// empty or filled to its limit, and fields that fit together share a line.
func TestSessionKeepsEachFieldOnOneLineIn80Columns(t *testing.T) {
	const timeLabel = "Time (m:ss or seconds): > "
	tests := []struct {
		exerciseType string
		keys         string
		want         []string // each on a line of its own
	}{
		{"weight_reps", "", []string{"Weight (kg): > -          Reps: > -"}},
		{"weight_reps", "123.25\t1234", []string{"Weight (kg): > 123.25     Reps: > 1234"}},
		{"duration", "", []string{timeLabel + "-"}},
		{"distance_duration", "", []string{"Distance (m): > -", timeLabel + "-"}},
		{"distance_duration", "123456\t99:59:59", []string{"Distance (m): > 123456", timeLabel + "99:59:59"}},
		{"weight_duration", "123.25\t99:59:59", []string{"Weight (kg): > 123.25", timeLabel + "99:59:59"}},
		{"short_distance_weight", "123.25\t123456", []string{"Weight (kg): > 123.25", "Distance (m): > 123456"}},
		{"floors_duration", "123456\t99:59:59", []string{"Floors: > 123456", timeLabel + "99:59:59"}},
		{"steps_duration", "123456\t99:59:59", []string{"Steps: > 123456", timeLabel + "99:59:59"}},
	}
	for _, tt := range tests {
		t.Run(tt.exerciseType+" "+tt.keys, func(t *testing.T) {
			m, _ := newTestSession(tt.exerciseType).Update(tea.WindowSizeMsg{Width: 80, Height: 24})
			screen := typeKeys(m, tt.keys).View()

			var fields []string
			for _, line := range strings.Split(screen, "\n") {
				if strings.Contains(line, ": > ") {
					fields = append(fields, strings.TrimSpace(line))
				}
			}
			assert.Equal(t, tt.want, fields)
			assert.LessOrEqual(t, lipgloss.Height(screen), 24)
		})
	}
}

// detailLines returns the lines of the screen from the one that contains first,
// without the exercise list's columns and trailing spaces, up to an empty line.
func detailLines(t *testing.T, screen, first string, column int) []string {
	t.Helper()
	var lines []string
	for _, line := range strings.Split(screen, "\n") {
		if len(lines) == 0 && !strings.Contains(line, first) {
			continue
		}
		line = strings.TrimRight(line, " ")
		if line == "" {
			break
		}
		runes := []rune(line)
		if len(runes) < column || strings.TrimSpace(string(runes[:column])) != "" {
			t.Fatalf("text left of column %d: %q", column, line)
		}
		lines = append(lines, string(runes[column:]))
	}
	return lines
}

// HEV-479: the panel wrapped a long input error at its own left edge, so only the
// first line was indented.
func TestSessionIndentsEveryLineOfTheInputError(t *testing.T) {
	const listWidth = 25
	tests := []struct {
		name, exerciseType, keys string
		width                    int
		want                     []string
	}{
		{"time at 80 columns", "duration", "1:99\r", 80, []string{
			"  Cannot read time: enter a time such as 1:30 or",
			"  1:02:03, or seconds such as 90",
		}},
		{"weight at 80 columns", "weight_reps", "x\r", 80, []string{
			"  Cannot read weight: enter a number such as 60 or",
			"  62.5",
		}},
		{"short error at 80 columns", "weight_reps", "60\tx\r", 80, []string{
			"  Cannot read reps: enter a whole number",
		}},
		{"time at 120 columns", "duration", "1:99\r", 120, []string{
			"  Cannot read time: enter a time such as 1:30 or 1:02:03, or seconds such as 90",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := newTestSession(tt.exerciseType).Update(tea.WindowSizeMsg{Width: tt.width, Height: 24})
			screen := typeKeys(m, tt.keys).View()
			assert.Equal(t, tt.want, detailLines(t, screen, "Cannot read", listWidth))
		})
	}
}

// HEV-479: the sets table and the longest field need 45 columns. A terminal with
// less than that beside the exercise list shows the detail alone, on its full width,
// instead of breaking the table and the fields over two lines.
func TestSessionKeepsTheDetailWholeInANarrowTerminal(t *testing.T) {
	types := []string{"weight_reps", "duration", "weight_duration", "distance_duration",
		"short_distance_weight", "floors_duration", "steps_duration"}
	for _, exerciseType := range types {
		for width := 45; width <= 80; width++ {
			t.Run(fmt.Sprintf("%s at %d columns", exerciseType, width), func(t *testing.T) {
				m, _ := newTestSession(exerciseType).Update(tea.WindowSizeMsg{Width: width, Height: 24})
				session := typeKeys(m, "1234").(SessionModel)
				screen := lipgloss.NewStyle().MaxWidth(width).Render(session.View()) // as Bubble Tea cuts it

				for _, line := range strings.Split(session.setsTable.View(), "\n") {
					assert.Contains(t, screen, strings.TrimRight(line, " "))
				}
				for i, field := range session.fields {
					label := field.label
					if field.hint != "" {
						label += " (" + field.hint + ")"
					}
					assert.Contains(t, screen, label+": "+strings.TrimRight(session.inputs[i].View(), " "))
				}
				assert.Equal(t, width >= 70, strings.Contains(screen, "Exercises"), "exercise list")
			})
		}
	}
}

// HEV-484: a screen higher than the terminal loses its top line, the title and
// duration. A session that can add exercises has one more line of help, and an input
// error takes up to two lines beside the exercise list.
func TestSessionWithAnInputErrorFitsIn24Lines(t *testing.T) {
	types := []string{"weight_reps", "duration", "weight_duration", "distance_duration",
		"short_distance_weight", "floors_duration", "steps_duration"}
	for _, exerciseType := range types {
		for _, notes := range []string{"", "Keep the back straight"} {
			for i, field := range fieldsFor(exerciseType) {
				t.Run(fmt.Sprintf("%s, wrong %s, notes %q", exerciseType, field.label, notes), func(t *testing.T) {
					m := tea.Model(NewBlankSession("Workout", []api.ExerciseTemplate{{Title: "Exercise", Type: exerciseType}}))
					m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
					m = typeKeys(m, "\r") // chooses the exercise
					m.(SessionModel).exercises[0].Notes = notes

					screen := typeKeys(m, strings.Repeat("\t", i)+"x\r").View()

					assert.Contains(t, screen, "Cannot read "+strings.ToLower(field.label))
					assert.Contains(t, screen, notes)
					assert.Contains(t, screen, "a add exercise")
					assert.LessOrEqual(t, lipgloss.Height(screen), 24, "the screen must not be higher than the terminal:\n%s", screen)
				})
			}
		}
	}
}

// HEV-504: Bubble Tea cuts every line at the terminal width, so in a terminal below
// 79 columns the one-line help bar lost its last keys, esc quit first. It goes on
// over more lines instead, each key on one line with what it does, and the screen
// with an input error still fits in 24 lines.
func TestSessionHelpShowsEveryKeyInANarrowTerminal(t *testing.T) {
	keys := []string{"tab field", "enter save", "↑↓ set", "←→ exercise", "n new set", "f finish", "esc quit"}
	sessions := []struct {
		name string
		new  func() tea.Model
		keys []string
	}{
		{"routine", func() tea.Model { return newTestSession("weight_reps") }, keys},
		{"blank", func() tea.Model {
			templates := []api.ExerciseTemplate{{Title: "Exercise", Type: "weight_reps"}}
			return typeKeys(NewBlankSession("Workout", templates), "\r") // chooses the exercise
		}, append([]string{"a add exercise"}, keys...)},
	}
	for _, session := range sessions {
		for width := 20; width <= 100; width++ {
			t.Run(fmt.Sprintf("%s at %d columns", session.name, width), func(t *testing.T) {
				m, _ := session.new().Update(tea.WindowSizeMsg{Width: width, Height: 24})
				screen := typeKeys(m, "x\r").View()
				start := strings.Index(screen, session.keys[0])
				require.GreaterOrEqual(t, start, 0, "no help bar:\n%s", screen)
				help := screen[start:]

				var shown []string
				for _, line := range strings.Split(help, "\n") {
					assert.LessOrEqual(t, lipgloss.Width(line), width, "Bubble Tea cuts the line %q", line)
					shown = append(shown, strings.Split(strings.TrimRight(line, " "), " • ")...)
				}
				assert.Equal(t, session.keys, shown)
				assert.LessOrEqual(t, lipgloss.Height(screen), 24, "the screen must not be higher than the terminal:\n%s", screen)
			})
		}
	}
}

// HEV-524: a key of the help bar can be wider than the terminal: "a add exercise" takes
// 14 columns. Bubble Tea cut its end, so the key goes on over more lines instead.
func TestSessionHelpShowsAKeyWiderThanTheTerminal(t *testing.T) {
	templates := []api.ExerciseTemplate{{Title: "Exercise", Type: "weight_reps"}}
	session := typeKeys(NewBlankSession("Workout", templates), "\r") // chooses the exercise
	const want = "a add exercise tab field enter save ↑↓ set ←→ exercise n new set f finish esc quit"

	for width := 8; width < 14; width++ { // the longest word takes 8 columns
		t.Run(fmt.Sprintf("%d columns", width), func(t *testing.T) {
			// High enough for the blank line above the help bar.
			m, _ := session.Update(tea.WindowSizeMsg{Width: width, Height: 60})
			screen := m.View()
			help := screen[strings.LastIndex(screen, "\n\n")+2:]
			for _, line := range strings.Split(help, "\n") {
				assert.LessOrEqual(t, lipgloss.Width(line), width, "Bubble Tea cuts the line %q", line)
			}
			words := strings.Fields(strings.ReplaceAll(help, "•", " "))
			assert.Equal(t, want, strings.Join(words, " "))
		})
	}
}

// HEV-518: below 48 columns the input error and the help bar take more lines, and the
// title and duration scrolled off a 24-line terminal. The sets table gives up lines
// for them: it keeps the current set from 30 columns, and in a terminal so narrow that
// its rows leave no room, it is left out.
func TestSessionWithAnInputErrorFitsANarrowTerminal(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256) // without colours no row is highlighted
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })

	types := []string{"weight_reps", "duration", "weight_duration", "distance_duration",
		"short_distance_weight", "floors_duration", "steps_duration"}
	for _, exerciseType := range types {
		for wrong, field := range fieldsFor(exerciseType) {
			for _, set := range []struct{ current, total int }{{1, 1}, {1, 20}, {10, 20}, {20, 20}} {
				t.Run(fmt.Sprintf("%s, wrong %s, set %d of %d", exerciseType, field.label, set.current, set.total), func(t *testing.T) {
					t.Parallel()
					session := NewSessionModel("Workout", []ExerciseData{{
						Template: api.ExerciseTemplate{Title: "Exercise", Type: exerciseType},
						Sets:     slices.Repeat([]SetData{{SetType: api.SetTypeNormal}}, set.total),
					}})
					session.templates = []api.ExerciseTemplate{{Title: "Exercise", Type: exerciseType}} // for the longest help bar
					m := tea.Model(session)
					for i := 1; i < set.current; i++ {
						m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
					}
					m = typeKeys(m, strings.Repeat("\t", wrong)+"x\r")

					for width := 20; width < 48; width++ {
						m, _ = m.Update(tea.WindowSizeMsg{Width: width, Height: 24})
						screen := m.View()
						require.LessOrEqual(t, lipgloss.Height(screen), 24, "at %d columns the screen must not be higher than the terminal:\n%s", width, screen)

						text := strings.Join(strings.Fields(colourCode.ReplaceAllString(screen, "")), " ") // without line breaks
						for _, want := range []string{"Workout Duration: 00:0", m.(SessionModel).inputError, "a add exercise", "esc quit"} {
							require.Contains(t, text, want, "at %d columns", width)
						}
						for _, field := range fieldsFor(exerciseType) {
							require.Contains(t, text, field.label, "at %d columns", width)
						}
						if width >= 30 {
							_, highlighted := shownSets(screen)
							require.Equal(t, []string{strconv.Itoa(set.current)}, highlighted, "the current set at %d columns:\n%s", width, screen)
						}
					}

					m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
					shown, _ := shownSets(m.View())
					assert.Len(t, shown, min(set.total, 7), "a wide terminal shows the whole table again")
				})
			}
		}
	}
}

// setRow is a line of the sets table: the set's number and its type.
var setRow = regexp.MustCompile(`(\d+)\s+normal\b`)

// colourCode is an escape sequence that sets the colour or weight of text.
var colourCode = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// shownSets returns the numbers of the sets on the screen, and of those in the
// highlighted rows.
func shownSets(screen string) (shown, highlighted []string) {
	for _, line := range strings.Split(screen, "\n") {
		row := setRow.FindStringSubmatch(colourCode.ReplaceAllString(line, ""))
		if row == nil {
			continue
		}
		shown = append(shown, row[1])
		if strings.Contains(line, "\x1b[1;") { // bold, as only the current set is
			highlighted = append(highlighted, row[1])
		}
	}
	return shown, highlighted
}

// HEV-510: the sets table shows 7 sets, and with 8 or more the current one was below
// its visible part. The current set is on the screen and highlighted after every key
// that changes it, with the sets before and after it, and no line of the table stays
// empty while there are sets to fill it.
func TestSessionAlwaysShowsTheCurrentSet(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256) // without colours no row is highlighted
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })

	const sets = 20
	exercises := make([]ExerciseData, 2)
	for i := range exercises {
		exercises[i] = ExerciseData{
			Template: api.ExerciseTemplate{Title: "Exercise", Type: "weight_reps"},
			Sets:     []SetData{{SetType: api.SetTypeNormal}},
		}
	}
	m, _ := tea.Model(NewSessionModel("Workout", exercises)).Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	check := func(after string, current, total int) {
		t.Helper()
		shown, highlighted := shownSets(m.View())
		assert.Equal(t, []string{strconv.Itoa(current)}, highlighted, "the current set after %s, of the sets %v", after, shown)
		assert.Len(t, shown, min(total, 7), "sets on the screen after %s", after)
		for _, neighbour := range []int{current - 1, current + 1} {
			if neighbour >= 1 && neighbour <= total {
				assert.Contains(t, shown, strconv.Itoa(neighbour), "a set beside set %d after %s", current, after)
			}
		}
	}

	check("the start", 1, 1)
	for set := 2; set <= sets; set++ {
		m = typeKeys(m, "n")
		check("n", set, set)
	}
	for set := sets - 1; set >= 1; set-- {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
		check("up", set, sets)
	}
	for set := 2; set <= sets; set++ {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
		check("down", set, sets)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	check("right", 1, 1)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	check("left", 1, sets)
	for set := 2; set <= sets; set++ {
		m = typeKeys(m, "5\r")
		check("enter", set, sets)
	}
}

// hiddenSets is a line of the exercise detail that counts the sets not shown.
var hiddenSets = regexp.MustCompile(`([↑↓]) (\d+) more\b`)

// HEV-528: the sets table shows at most 7 sets, fewer in a low or narrow terminal, and
// nothing said that there were others. It counts the sets above and below it, in the
// order of the screen, without making the screen higher than the terminal.
func TestSessionCountsTheSetsNotShown(t *testing.T) {
	templates := []api.ExerciseTemplate{{Title: "Exercise", Type: "weight_reps"}}
	sizes := []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 45, Height: 24}, {Width: 30, Height: 24}, {Width: 80, Height: 20}, {}}
	for _, size := range sizes {
		for _, total := range []int{0, 1, 7, 8, 20} {
			for _, keys := range []string{"", "x\r"} { // with an input error the table has less room
				t.Run(fmt.Sprintf("%d sets at %dx%d, keys %q", total, size.Width, size.Height, keys), func(t *testing.T) {
					t.Parallel()
					for current := 1; current <= max(1, total); current++ {
						session := NewSessionModel("Workout", []ExerciseData{{
							Template: templates[0],
							Sets:     slices.Repeat([]SetData{{SetType: api.SetTypeNormal}}, total),
						}})
						session.templates = templates // for the longest help bar
						m, _ := tea.Model(session).Update(size)
						for i := 1; i < current; i++ {
							m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
						}
						screen := typeKeys(m, keys).View()
						if size.Height > 0 {
							require.LessOrEqual(t, lipgloss.Height(screen), size.Height, "the screen must not be higher than the terminal:\n%s", screen)
						}

						var got, want []string // the counts, with the sets between them
						for _, line := range strings.Split(screen, "\n") {
							if row := hiddenSets.FindString(line); row != "" {
								got = append(got, row)
							} else if row := setRow.FindStringSubmatch(line); row != nil {
								got = append(got, row[1])
							}
						}

						shown, _ := shownSets(screen)
						if total > 0 {
							require.Contains(t, shown, strconv.Itoa(current), "the current set:\n%s", screen)
							first, _ := strconv.Atoi(shown[0])
							last, _ := strconv.Atoi(shown[len(shown)-1])
							if first > 1 {
								want = append(want, fmt.Sprintf("↑ %d more", first-1))
							}
							want = append(want, shown...)
							if last < total {
								want = append(want, fmt.Sprintf("↓ %d more", total-last))
							}
						}
						require.Equal(t, want, got, "at set %d of %d:\n%s", current, total, screen)
					}
				})
			}
		}
	}
}

// longListSession starts a session on n exercises named "Exercise 1" and so on, each
// with one set. With templates it can also add exercises, which takes more help.
func longListSession(n int, templates []api.ExerciseTemplate) tea.Model {
	exercises := make([]ExerciseData, n)
	for i := range exercises {
		exercises[i] = ExerciseData{
			Template: api.ExerciseTemplate{Title: fmt.Sprintf("Exercise %d", i+1), Type: "weight_reps"},
			Sets:     []SetData{{SetType: api.SetTypeNormal}},
		}
	}
	session := NewSessionModel("Workout", exercises)
	session.templates = templates
	return session
}

// listedExercise is a line of the exercise list: the mark of the current exercise, if
// it is that one, and the exercise's number.
var listedExercise = regexp.MustCompile(`^(→ |  )[○●✓] Exercise (\d+) `)

// hiddenExercises is a line of the exercise list that counts the ones not shown.
var hiddenExercises = regexp.MustCompile(`^  ([↑↓]) (\d+) more `)

// HEV-511: from 17 exercises the list made the screen higher than 24 lines, and the
// title scrolled off. The list shows the exercises that fit, always with the current
// one, and counts those above and below.
func TestSessionWithManyExercisesFitsTheTerminal(t *testing.T) {
	templates := []api.ExerciseTemplate{{Title: "Exercise", Type: "weight_reps"}}
	for _, canAdd := range []bool{false, true} {
		for _, size := range []tea.WindowSizeMsg{{Width: 70, Height: 24}, {Width: 80, Height: 24}, {Width: 120, Height: 24}, {Width: 80, Height: 30}} {
			for _, total := range []int{1, 15, 16, 17, 18, 20, 40} {
				t.Run(fmt.Sprintf("%d exercises at %dx%d, can add %v", total, size.Width, size.Height, canAdd), func(t *testing.T) {
					t.Parallel()
					var added []api.ExerciseTemplate
					if canAdd {
						added = templates
					}
					m, _ := longListSession(total, added).Update(size)
					for current := 1; current <= total; current++ {
						screen := m.View()
						require.LessOrEqual(t, lipgloss.Height(screen), size.Height, "the screen must not be higher than the terminal:\n%s", screen)

						var shown, marked []int
						hidden := map[string]int{}
						for _, line := range strings.Split(screen, "\n") {
							if row := listedExercise.FindStringSubmatch(line); row != nil {
								number, _ := strconv.Atoi(row[2])
								shown = append(shown, number)
								if row[1] == "→ " {
									marked = append(marked, number)
								}
							}
							if row := hiddenExercises.FindStringSubmatch(line); row != nil {
								hidden[row[1]], _ = strconv.Atoi(row[2])
							}
						}
						require.Equal(t, []int{current}, marked, "the current exercise:\n%s", screen)
						require.Equal(t, shown[0]-1, hidden["↑"], "exercises above:\n%s", screen)
						require.Equal(t, total-shown[len(shown)-1], hidden["↓"], "exercises below:\n%s", screen)
						if total <= 15 {
							require.Len(t, shown, total, "all fit:\n%s", screen)
						}
						m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
					}
				})
			}
		}
	}
}

// HEV-511: notes of several lines, or one long line that wraps, also made the screen
// too high. They are cut to the lines that fit, ending in "...", and the sets, the
// fields and an input error stay whole.
func TestSessionWithLongNotesFitsTheTerminal(t *testing.T) {
	lines := func(n int) string {
		all := make([]string, n)
		for i := range all {
			all[i] = fmt.Sprintf("Note line %d", i+1)
		}
		return strings.Join(all, "\n")
	}
	tests := []struct {
		name, notes string
		cut         bool // in 24 lines without an input error
	}{
		{"two lines", lines(2), false},
		{"6 lines", lines(6), true},
		{"30 lines", lines(30), true},
		{"one long line", "Note line 1 " + strings.Repeat("keep the back straight ", 40), true},
		{"one long word", "Note line 1 " + strings.Repeat("x", 900), true},
	}
	for _, tt := range tests {
		for _, width := range []int{48, 70, 80, 120} {
			for _, keys := range []string{"", "x\r"} {
				t.Run(fmt.Sprintf("%s at %d columns, keys %q", tt.name, width, keys), func(t *testing.T) {
					m := longListSession(1, nil)
					m.(SessionModel).exercises[0].Notes = tt.notes
					m, _ = m.Update(tea.WindowSizeMsg{Width: width, Height: 24})
					screen := typeKeys(m, keys).View()

					assert.LessOrEqual(t, lipgloss.Height(screen), 24, "the screen must not be higher than the terminal:\n%s", screen)
					assert.Contains(t, screen, "Note line 1")
					assert.Contains(t, screen, "Weight (kg): > ")
					assert.Contains(t, screen, "Reps: > ")
					assert.Contains(t, screen, "esc quit")
					if keys != "" {
						assert.Contains(t, screen, "Cannot read weight")
					} else {
						assert.Equal(t, tt.cut, strings.Contains(screen, "..."), "cut notes end in ...:\n%s", screen)
					}
					for _, line := range strings.Split(screen, "\n") {
						assert.LessOrEqual(t, lipgloss.Width(line), width, "Bubble Tea cuts the line %q", line)
					}

					m, _ = m.Update(tea.WindowSizeMsg{Width: width, Height: 80})
					assert.NotContains(t, m.View(), "...", "a higher terminal shows all the notes")
				})
			}
		}
	}
}
