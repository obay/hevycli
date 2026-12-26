package workout

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/output"
	"github.com/obay/hevycli/internal/tui/common"
	"github.com/obay/hevycli/internal/tui/exercise"
)

// SetData represents a single set being logged. A measurement is nil when nothing
// was entered for it.
type SetData struct {
	Weight          *float64
	Reps            *int
	DistanceMeters  *int
	DurationSeconds *int
	CustomMetric    *float64 // floors or steps
	SetType         api.SetType
	Complete        bool
}

// ExerciseData represents an exercise in the workout
type ExerciseData struct {
	Template api.ExerciseTemplate
	Sets     []SetData
	Notes    string
	// PinnedNotes are the separate notes that Notes joins into one string
	PinnedNotes []api.ExerciseNote
	SupersetID  *int // nil when the exercise is not in a superset
	Done        bool
}

// SessionModel is the interactive workout session model
type SessionModel struct {
	title           string
	startTime       time.Time
	exercises       []ExerciseData
	currentExercise int
	currentSet      int
	currentField    int               // index into fields and inputs
	fields          []setField        // what the current exercise's sets measure
	inputs          []textinput.Model // one for each field
	loaded          []string          // each input's text when the set was last loaded or saved
	inputError      string            // why the entered set was not saved
	setsTable       table.Model
	templates       []api.ExerciseTemplate // the exercises that can be added; nil when none can
	picker          *exercise.SearchModel  // open while the user chooses an exercise to add
	quitting        bool
	finished        bool
	width           int
	height          int
	omit            omission           // what the screen leaves out to fit; set by leaveOut
	drawn           map[partKey]string // the parts of the screen drawn so far; set by renderFitted
}

// partKey names a part of the screen that is the same each time one drawing needs it.
type partKey struct {
	part string
	size int    // its width or height, if it comes in several
	text string // what it shows, if it comes with several texts
}

// once returns a part of the screen, and renders it only the first time in a drawing:
// renderFitted lays the screen out many times, and wrapping texts and drawing the sets
// table are the slowest parts of that.
func (m SessionModel) once(key partKey, render func() string) string {
	if done, ok := m.drawn[key]; ok {
		return done
	}
	done := render()
	if m.drawn != nil {
		m.drawn[key] = done
	}
	return done
}

// wrap renders a text in width columns. A width of 0 means no limit. It wraps only the
// lines that are too long, and each of those once in a drawing.
func (m SessionModel) wrap(text string, width int) string {
	style := lipgloss.NewStyle().Width(width)
	if width <= 0 {
		return style.Render(text)
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if free := width - lipgloss.Width(line); free >= 0 {
			lines[i] = line + strings.Repeat(" ", free)
			continue
		}
		lines[i] = m.once(partKey{part: "line", size: width, text: line}, func() string { return style.Render(line) })
	}
	return strings.Join(lines, "\n")
}

// omission says what the screen leaves out in a short terminal. Each step also
// leaves out everything before it: the parts that matter least go first.
type omission int

const (
	omitNothing    omission = iota
	omitBlankLines          // the ones between the parts
	omitLongName            // the end of an exercise name that takes several lines
	omitCounts              // how many sets are above and below the ones in the table
	omitSets                // the sets table
	omitLongHeader          // the end of a header that takes several lines
	omitHelp
	omitHeader    // the title and duration
	omitName      // the exercise name, and the title of the exercise list
	omitAllButOne // all but an input error and the field that has focus
)

// NewSessionModel creates a new workout session
func NewSessionModel(title string, exercises []ExerciseData) SessionModel {
	t := table.New(
		table.WithFocused(true),
		table.WithHeight(8),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(common.MutedColor).
		BorderBottom(true).
		Bold(true).
		Foreground(common.PrimaryColor)
	s.Selected = s.Selected.
		Foreground(common.PrimaryColor).
		Bold(true)
	t.SetStyles(s)

	m := SessionModel{
		title:     title,
		startTime: time.Now(),
		exercises: exercises,
		setsTable: t,
	}

	// Show the first exercise's fields and sets
	m.loadCurrentSet()
	return m
}

// NewBlankSession creates a session without exercises, which starts with the choice
// of the first one from templates. More can be added while it runs.
func NewBlankSession(title string, templates []api.ExerciseTemplate) SessionModel {
	m := NewSessionModel(title, nil)
	m.templates = templates
	m.openPicker()
	return m
}

// NewSessionFromRoutine creates a session from a routine. types holds the exercise
// type for each exercise template ID, because the routine does not carry it; an
// exercise without one is logged as weight and reps.
func NewSessionFromRoutine(routine *api.Routine, types map[string]string) SessionModel {
	exercises := make([]ExerciseData, len(routine.Exercises))
	for i, ex := range routine.Exercises {
		sets := make([]SetData, len(ex.Sets))
		for j, s := range ex.Sets {
			sets[j] = SetData{
				SetType: s.SetType,
			}
		}
		exercises[i] = ExerciseData{
			Template: api.ExerciseTemplate{
				ID:    ex.ExerciseTemplateID,
				Title: ex.Title,
				Type:  types[ex.ExerciseTemplateID],
			},
			Sets:        sets,
			Notes:       ex.Notes,
			PinnedNotes: ex.PinnedNotes,
			SupersetID:  ex.SupersetID,
		}
	}
	return NewSessionModel(routine.Title, exercises)
}

// tickMsg for timer updates
type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// Init initializes the model
func (m SessionModel) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, tickCmd())
}

// Update handles messages
func (m SessionModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	if m.picker != nil {
		return m.updatePicker(msg)
	}

	if key, ok := msg.(tea.KeyMsg); ok && key.Type == tea.KeyRunes && len(key.Runes) > 1 && !key.Alt {
		if !key.Paste && !common.IsKeyName(string(key.Runes)) {
			return m.handleLetters(key.Runes)
		}
		// The text "esc" is not the esc key: it goes into the focused field.
		msg = common.AsText(key)
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		m.inputError = ""
		switch msg.String() {
		case "ctrl+c":
			m.quitting = true
			return m, tea.Quit

		case "esc":
			// Confirm quit
			m.quitting = true
			return m, tea.Quit

		case "tab":
			// Switch to the next input
			m.focusField((m.currentField + 1) % len(m.inputs))

		case "enter":
			// Save current set and move to next
			if !m.saveCurrentSet() {
				return m, nil
			}
			m.moveToNextSet()

		case "up":
			if m.currentSet > 0 {
				if !m.saveTypedValues() {
					return m, nil
				}
				m.currentSet--
				m.loadCurrentSet()
			}

		case "down":
			if m.currentSet < len(m.exercises[m.currentExercise].Sets)-1 {
				if !m.saveTypedValues() {
					return m, nil
				}
				m.currentSet++
				m.loadCurrentSet()
			}

		case "left", "shift+tab":
			// Previous exercise
			if m.currentExercise > 0 {
				if !m.saveTypedValues() {
					return m, nil
				}
				m.currentExercise--
				m.currentSet = 0
				m.loadCurrentSet()
			}

		case "right":
			// Next exercise
			if m.currentExercise < len(m.exercises)-1 {
				if !m.saveTypedValues() {
					return m, nil
				}
				m.currentExercise++
				m.currentSet = 0
				m.loadCurrentSet()
			}

		case "n":
			// Add new set
			if !m.saveTypedValues() {
				return m, nil
			}
			m.addSet()
			return m, nil // the key is not part of the new set's value

		case "a":
			// Add an exercise
			if m.templates != nil {
				if !m.saveTypedValues() {
					return m, nil
				}
				m.openPicker()
				return m, textinput.Blink
			}

		case "f":
			// Finish workout
			if !m.saveTypedValues() {
				return m, nil
			}
			m.finished = true
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tickMsg:
		return m, tickCmd()
	}

	// Update the focused text input
	var cmd tea.Cmd
	m.inputs[m.currentField], cmd = m.inputs[m.currentField].Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

// handleLetters processes several letters that arrived as one message: typed
// quickly, or one held down. Each acts as its own key press, so a shortcut acts and
// a digit goes into the field that has focus by then, or into the exercise search
// that a letter before it opened. Letters after the one that ends the session do
// nothing.
func (m SessionModel) handleLetters(letters []rune) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	for _, r := range letters {
		model, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = model.(SessionModel)
		if m.finished || m.quitting {
			return m, cmd
		}
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

// openPicker shows the choice of an exercise to add.
func (m *SessionModel) openPicker() {
	escHelp := "back to workout"
	if len(m.exercises) == 0 {
		escHelp = "cancel workout"
	}
	picker := exercise.NewPickerModel(m.templates, escHelp)
	m.picker = &picker
	if m.width > 0 {
		m.passToPicker(tea.WindowSizeMsg{Width: m.width, Height: m.height})
	}
}

// passToPicker updates the open picker with msg.
func (m *SessionModel) passToPicker(msg tea.Msg) tea.Cmd {
	model, cmd := m.picker.Update(msg)
	picker := model.(exercise.SearchModel)
	m.picker = &picker
	return cmd
}

// updatePicker handles messages while the picker is open. A chosen exercise is
// added and becomes the current one. Leaving the picker goes back to the workout,
// or cancels it when it has no exercise to log.
func (m SessionModel) updatePicker(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		return m, tickCmd()
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			m.quitting = true
			return m, tea.Quit
		}
	}

	cmd := m.passToPicker(msg)
	if !m.picker.Done() {
		return m, cmd
	}
	selected := m.picker.Selected()
	m.picker = nil
	if selected != nil {
		m.addExercise(*selected)
	} else if len(m.exercises) == 0 {
		m.quitting = true
		return m, tea.Quit
	}
	return m, textinput.Blink
}

// addExercise adds an exercise with three empty sets and makes it the current one
func (m *SessionModel) addExercise(template api.ExerciseTemplate) {
	m.exercises = append(m.exercises, ExerciseData{
		Template: template,
		Sets: []SetData{
			{SetType: api.SetTypeNormal},
			{SetType: api.SetTypeNormal},
			{SetType: api.SetTypeNormal},
		},
	})
	m.currentExercise = len(m.exercises) - 1
	m.currentSet = 0
	m.loadCurrentSet()
}

// saveTypedValues saves the current set if its inputs were changed, before a key
// leaves it. A set that was only looked at stays as it was, and spaces around a value
// are no change. It returns false when a value cannot be read, and the session must
// then stay on the set.
func (m *SessionModel) saveTypedValues() bool {
	for i, input := range m.inputs {
		if strings.TrimSpace(input.Value()) != strings.TrimSpace(m.loaded[i]) {
			return m.saveCurrentSet()
		}
	}
	return true
}

// saveCurrentSet saves the current input to the set data and completes the set. In an
// exercise without sets, entered values become its first set. When a value cannot be
// read, it says so, focuses that field, leaves the sets as they were and returns false.
func (m *SessionModel) saveCurrentSet() bool {
	if m.currentExercise >= len(m.exercises) {
		return true
	}
	ex := &m.exercises[m.currentExercise]

	isNew := m.currentSet >= len(ex.Sets)
	set := SetData{SetType: api.SetTypeNormal}
	if !isNew {
		set = ex.Sets[m.currentSet]
	}
	for i, field := range m.fields {
		if err := field.set(&set, m.inputs[i].Value()); err != nil {
			m.inputError = fmt.Sprintf("Cannot read %s: %v", strings.ToLower(field.label), err)
			m.focusField(i)
			return false
		}
	}
	if isNew {
		if !slices.ContainsFunc(m.fields, func(f setField) bool { return f.get(set) != "" }) {
			return true // nothing was entered, so there is no set to add
		}
		ex.Sets = append(ex.Sets, SetData{})
	}
	set.Complete = true
	ex.Sets[m.currentSet] = set
	for i, input := range m.inputs {
		m.loaded[i] = input.Value() // the session can stay on this set
	}
	ex.Done = !slices.ContainsFunc(ex.Sets, func(s SetData) bool { return !s.Complete })
	m.updateSetsTable()
	return true
}

// loadCurrentSet loads the set data into inputs for the exercise's fields
func (m *SessionModel) loadCurrentSet() {
	var set SetData
	var exerciseType string
	if m.currentExercise < len(m.exercises) {
		ex := m.exercises[m.currentExercise]
		exerciseType = ex.Template.Type
		if m.currentSet < len(ex.Sets) {
			set = ex.Sets[m.currentSet]
		}
	}

	m.fields = fieldsFor(exerciseType)
	m.inputs = make([]textinput.Model, len(m.fields))
	m.loaded = make([]string, len(m.fields))
	for i, field := range m.fields {
		input := textinput.New()
		input.Placeholder = "-" // an empty field is not saved, not even as 0
		input.CharLimit = field.limit
		input.Width = field.limit + 2
		input.SetValue(field.get(set))
		m.inputs[i] = input
		m.loaded[i] = input.Value() // not field.get: the input cuts text over its limit
	}
	m.focusField(0)

	// Update table
	m.updateSetsTable()
}

// focusField moves the cursor to the field with the given index
func (m *SessionModel) focusField(index int) {
	m.inputs[m.currentField%len(m.inputs)].Blur()
	m.currentField = index
	m.inputs[index].Focus()
}

// updateSetsTable refreshes the table for the current exercise
func (m *SessionModel) updateSetsTable() {
	if m.currentExercise >= len(m.exercises) {
		return
	}
	ex := m.exercises[m.currentExercise]

	columns := []table.Column{{Title: "#", Width: 4}, {Title: "Type", Width: 8}}
	for _, field := range m.fields {
		columns = append(columns, table.Column{Title: field.label, Width: 10})
	}
	columns = append(columns, table.Column{Title: "", Width: 3})

	rows := make([]table.Row, len(ex.Sets))
	for i, set := range ex.Sets {
		row := table.Row{fmt.Sprintf("%d", i+1), output.Sanitize(string(set.SetType))}
		for _, field := range m.fields {
			value := field.get(set)
			if value == "" {
				value = "-"
			} else {
				value += field.unit
			}
			row = append(row, value)
		}
		status := ""
		if set.Complete {
			status = "✓"
		}
		rows[i] = append(row, status)
	}

	// The table panics on a row with more cells than columns, so the old rows go
	// before the columns change.
	m.setsTable.SetRows(nil)
	m.setsTable.SetColumns(columns)

	// The table gets only the sets that fit, with the current one in the middle where
	// possible: SetCursor does not scroll, so a set further down would not be shown.
	height := m.setsTable.Height()
	first := max(0, min(m.currentSet-height/2, len(rows)-height))
	m.setsTable.SetRows(rows[first:min(first+height, len(rows))])
	m.setsTable.SetCursor(m.currentSet - first)
}

// moveToNextSet moves to the next incomplete set or exercise
func (m *SessionModel) moveToNextSet() {
	ex := &m.exercises[m.currentExercise]

	// Try next set in current exercise
	if m.currentSet < len(ex.Sets)-1 {
		m.currentSet++
		m.loadCurrentSet()
		return
	}

	// Try next exercise
	if m.currentExercise < len(m.exercises)-1 {
		m.currentExercise++
		m.currentSet = 0
		m.loadCurrentSet()
	}
}

// addSet adds a new set to the current exercise
func (m *SessionModel) addSet() {
	ex := &m.exercises[m.currentExercise]
	ex.Sets = append(ex.Sets, SetData{SetType: api.SetTypeNormal})
	ex.Done = false
	m.currentSet = len(ex.Sets) - 1
	m.loadCurrentSet()
}

// View renders the model
func (m SessionModel) View() string {
	if m.quitting && !m.finished {
		return common.WarningStyle.Render("Workout cancelled.\n")
	}
	if m.finished {
		return "" // runModel returns the summary; drawn here, it would vanish with the screen
	}
	if m.picker != nil {
		return m.picker.View()
	}

	return m.renderFitted()
}

// shownParts is how much a screen shows of the parts that share the lines left by the
// rest.
type shownParts struct {
	sets      int
	notes     int // lines
	exercises int // in the list beside the sets
}

// moreThan says whether p shows something that other does not. Sets count before the
// rest: the notes get only the lines that the sets leave.
func (p shownParts) moreThan(other shownParts) bool {
	if p.sets != other.sets {
		return p.sets > other.sets
	}
	return p.notes > other.notes || p.exercises > other.exercises
}

// renderFitted renders the workout with as little left out as it needs to fit in the
// terminal: Bubble Tea drops the top lines of a higher screen. A terminal with no size
// reports 0 lines, and gets everything.
//
// What comes back in a higher terminal takes no lines from the sets, the notes and the
// exercise list: until the screen with it shows as much of those as a lower terminal
// does, it stays the screen of that terminal, and the lines below it stay empty.
func (m SessionModel) renderFitted() string {
	m.omit = omitNothing
	m.drawn = map[partKey]string{}
	unlimited := m
	unlimited.height = 0
	_, all := unlimited.renderScreen()

	m, best, most := m.leaveOut()
	for m.height > 0 && m.omit < omitAllButOne && all.moreThan(most) {
		// The highest terminal that has to leave out more than this one.
		lowest := m
		lowest.height = 1
		screen, _ := lowest.renderScreen()
		m.height = lipgloss.Height(screen) - 1
		if m.height <= 0 {
			break
		}
		m.omit++

		var shown shownParts
		m, screen, shown = m.leaveOut()
		if shown.moreThan(most) {
			best, most = screen, shown
		}
	}
	return best
}

// leaveOut leaves out more than m.omit until the screen fits in the lines of m.height.
// It returns the model that does, its screen and how much that shows.
func (m SessionModel) leaveOut() (SessionModel, string, shownParts) {
	screen, shown := m.renderScreen()
	for m.height > 0 && m.omit < omitAllButOne && lipgloss.Height(screen) > m.height {
		m.omit++
		screen, shown = m.renderScreen()
	}
	return m, screen, shown
}

// renderScreen renders the workout without the parts that m.omit names, and says how
// much it shows of the parts that shrink.
func (m SessionModel) renderScreen() (string, shownParts) {
	if m.omit >= omitAllButOne {
		return m.renderFocusedField(), shownParts{}
	}

	top := m.renderHeader()

	// Help bar
	bottom := ""
	if m.omit < omitHelp {
		keys := []string{"tab field", "enter save", "↑↓ set", "←→ exercise", "n new set", "f finish", "esc quit"}
		if m.templates != nil {
			keys = append([]string{"a add exercise"}, keys...)
		}
		bottom = m.gap() + m.withoutMargins(common.HelpStyle).Render(common.JoinHelp(keys, m.width))
	}

	// The exercises, the sets and the notes get only the lines that the rest leaves.
	room := math.MaxInt
	if m.height > 0 {
		room = m.height - strings.Count(top+bottom, "\n")
	}

	// Current exercise detail, right of the exercise list if there is room for both
	panel, shown := m.renderExerciseDetail(room)
	if m.showsExerciseList() {
		list, exercises := m.renderExerciseList(room)
		shown.exercises = exercises
		panel = lipgloss.JoinHorizontal(lipgloss.Top, m.wrap(list, exerciseListWidth), panel)
	}

	return top + panel + bottom, shown
}

// gap ends a part of the screen and leaves a blank line below it, if there is room.
func (m SessionModel) gap() string {
	if m.omit >= omitBlankLines {
		return "\n"
	}
	return "\n\n"
}

// withoutMargins returns style without its margins, which are blank lines, if there
// is no room for those.
func (m SessionModel) withoutMargins(style lipgloss.Style) lipgloss.Style {
	if m.omit >= omitBlankLines {
		return style.UnsetMargins()
	}
	return style
}

// renderHeader renders the title of the workout, its duration and how many exercises
// are done, if there is room for it.
func (m SessionModel) renderHeader() string {
	if m.omit >= omitHeader {
		return ""
	}
	header := fmt.Sprintf(" %s    Duration: %s    %d/%d exercises ",
		output.Sanitize(m.title),
		formatDuration(time.Since(m.startTime)),
		m.countCompleteExercises(),
		len(m.exercises))
	part := "header"
	style := common.HeaderStyle.Width(m.width - 2)
	if m.omit >= omitLongHeader {
		part = "short header"
		style = style.Width(m.width).MaxHeight(1)
	}
	return m.once(partKey{part: part}, func() string { return style.Render(header) }) + m.gap()
}

// renderFocusedField renders the input that has focus on one line, without its label
// if that does not fit, below as much of an input error as there is room for.
func (m SessionModel) renderFocusedField() string {
	field := m.fields[m.currentField]
	input := m.inputs[m.currentField] // a copy: the session keeps its input at the full width
	label := fieldLabel(field)
	if m.width > 0 {
		cursor := 1
		room := m.width - lipgloss.Width(input.Prompt) - cursor
		if lipgloss.Width(label)+field.limit > room {
			label = ""
		}
		input.Width = max(1, min(field.limit, room))
		input.SetCursor(input.Position()) // scrolls to the cursor in the new width
	}
	line := lipgloss.NewStyle().MaxWidth(m.width).Render(label + input.View())

	if m.inputError == "" || m.height < 2 {
		return line
	}
	failure := common.WarningStyle.Width(m.width).MaxHeight(m.height - 1).Render(m.inputError)
	return failure + "\n" + line
}

// renderExerciseList renders the exercise sidebar in at most room lines. Of a list
// that does not fit it shows the part around the current exercise, and counts the
// exercises above and below. It also says how many it shows.
func (m SessionModel) renderExerciseList(room int) (string, int) {
	var lines []string
	if m.omit < omitName {
		lines = append(lines, m.withoutMargins(common.SubtitleStyle).Render("Exercises"))
		room -= lipgloss.Height(lines[0])
	}
	room = max(1, room)

	total := len(m.exercises)
	first, last := 0, total // the exercises to show, without last
	if total > room {
		first = max(0, min(m.currentExercise-room/2, total-room))
		last = first + room
	}
	// In 3 lines, a count above and one below leave 1 exercise, where 2 lines show 2. It
	// stays at those 2, and the third line stays empty.
	if room == 3 && first > 0 && last < total {
		room--
		last--
	}
	// The counts take the place of the outer exercises. With less than 3 lines, one
	// of those can be the current exercise.
	above, below := "", ""
	if room >= 3 && first > 0 {
		first++
		above = fmt.Sprintf("  ↑ %d more", first)
	}
	if room >= 3 && last < total {
		last--
		below = fmt.Sprintf("  ↓ %d more", total-last)
	}

	muted := lipgloss.NewStyle().Foreground(common.MutedColor)
	if above != "" {
		lines = append(lines, muted.Render(above))
	}
	for i := first; i < last; i++ {
		ex := m.exercises[i]
		prefix := "  "
		style := common.NormalItemStyle

		if i == m.currentExercise {
			prefix = "→ "
			style = common.SelectedItemStyle
		}

		status := "○"
		if ex.Done {
			status = common.SuccessStyle.Render("✓")
		} else if i == m.currentExercise {
			status = "●"
		}

		name := output.Truncate(output.Sanitize(ex.Template.Title), 18)

		lines = append(lines, fmt.Sprintf("%s%s %s", prefix, status, style.Render(name)))
	}
	if below != "" {
		lines = append(lines, muted.Render(below))
	}

	return strings.Join(lines, "\n"), last - first
}

const (
	exerciseListWidth = 25
	// minDetailWidth holds the sets table with two measurements, and the longest
	// field with its label and value on one line.
	minDetailWidth = 45
)

// showsExerciseList says whether the exercise list fits beside the detail. A
// terminal with no size reports 0 columns, and Bubble Tea does not cut its lines.
func (m SessionModel) showsExerciseList() bool {
	return m.width <= 0 || m.width >= exerciseListWidth+minDetailWidth
}

// detailWidth is the width of the exercise detail: beside the exercise list, or
// the whole terminal without it. 0 means that the terminal has no known size.
func (m SessionModel) detailWidth() int {
	if m.width <= 0 {
		return 0
	}
	if !m.showsExerciseList() {
		return m.width
	}
	return max(minDetailWidth, m.width-exerciseListWidth-5)
}

// renderExerciseDetail renders the current exercise detail in at most room lines, if
// what m.omit leaves of it fits in them. The sets table gives up lines when the rest
// needs them, and the notes get only the lines that are left. It also says how much it
// shows of both.
func (m SessionModel) renderExerciseDetail(room int) (string, shownParts) {
	if m.currentExercise >= len(m.exercises) {
		return "", shownParts{}
	}

	ex := m.exercises[m.currentExercise]
	width := m.detailWidth()
	title := ""
	if m.omit < omitName {
		name := output.Sanitize(ex.Template.Title)
		if m.omit >= omitLongName {
			name = output.Truncate(name, width)
		}
		title = m.wrap(m.withoutMargins(common.TitleStyle).Render(name), width) + "\n"
	}

	// Measured and not calculated, because a narrow panel wraps the rows of the table.
	fields := m.once(partKey{part: "fields"}, m.renderFields)
	sets := m.setsTable.Height()
	if m.omit >= omitSets {
		sets = 0
	}
	render := func(sets int) string { return m.wrap(m.renderSets(sets)+fields, width) }
	rest := render(sets)
	if sets > 1 && lipgloss.Height(title+rest) > room {
		// Often not even one set fits: then the numbers between need no try.
		if one := render(1); lipgloss.Height(title+one) > room {
			sets, rest = 1, one
		}
		for sets > 1 && lipgloss.Height(title+rest) > room {
			sets--
			rest = render(sets)
		}
	}

	notes := ""
	if ex.Notes != "" {
		notes = m.renderNotes(ex.Notes, room-lipgloss.Height(title+rest))
	}
	return title + notes + rest, shownParts{
		sets:  min(sets, len(m.setsTable.Rows())),
		notes: strings.Count(notes, "\n"),
	}
}

// renderSets renders the sets table with room for the given number of sets, the current
// one among them, and the lines around it. Those lines count the sets above and below
// that are not shown, and are blank without such sets. With a height of 0 it is empty.
func (m SessionModel) renderSets(height int) string {
	if height <= 0 {
		return ""
	}
	sets := m.setsTable // a copy: the session keeps its table at the full height
	rows, cursor := sets.Rows(), sets.Cursor()
	first := max(0, min(cursor-height/2, len(rows)-height))

	shown := min(height, len(rows)-first)
	view := m.once(partKey{part: "sets", size: height}, func() string {
		header := lipgloss.Height(sets.View()) - sets.Height()
		sets.SetHeight(header + height)
		sets.SetCursor(cursor - first)
		sets.SetRows(rows[first : first+shown])
		return sets.View()
	})

	above, below := "", ""
	if shown > 0 && m.omit < omitCounts {
		muted := lipgloss.NewStyle().Foreground(common.MutedColor)
		// The table itself has only some of the sets, so its cursor says where they start.
		before := m.currentSet - (cursor - first)
		if before > 0 {
			above = muted.Render(fmt.Sprintf("  ↑ %d more", before))
		}
		if after := len(m.exercises[m.currentExercise].Sets) - before - shown; after > 0 {
			below = muted.Render(fmt.Sprintf("  ↓ %d more", after))
		}
	}
	if m.omit < omitBlankLines {
		return above + "\n" + view + "\n" + below + "\n"
	}
	text := ""
	for _, part := range []string{above, view, below} {
		if part != "" {
			text += part + "\n"
		}
	}
	return text
}

// fieldLabel is what the screen shows before the input of a field.
func fieldLabel(field setField) string {
	if field.hint != "" {
		return field.label + " (" + field.hint + "): "
	}
	return field.label + ": "
}

// renderFields renders the input fields for the current set, and the input error.
func (m SessionModel) renderFields() string {
	var b strings.Builder

	// A field that does not fit on the line goes on the next one, because the panel
	// would wrap it in the middle of its label.
	lineWidth := 0
	for i, field := range m.fields {
		input := "  " + fieldLabel(field) + m.inputs[i].View()
		width := lipgloss.Width(input)
		if i > 0 && lineWidth+width > m.detailWidth() {
			b.WriteString("\n")
			lineWidth = 0
		}
		b.WriteString(input)
		lineWidth += width
	}
	if m.inputError != "" {
		// Wrapped here and not by the panel, which would indent only the first line.
		// No empty line above it: two lines of error must fit in a 24-line terminal.
		b.WriteString("\n")
		b.WriteString(common.WarningStyle.PaddingLeft(2).Width(m.detailWidth()).Render(m.inputError))
	}
	return b.String()
}

// renderNotes renders the notes of an exercise in at most room lines, each with its
// line break. Notes that do not fit end in "...".
func (m SessionModel) renderNotes(notes string, room int) string {
	const more = "..."
	if room <= 0 {
		return ""
	}
	// Wrapped before they are cut, because a long line takes several on the screen.
	width := m.detailWidth()
	lines := strings.Split(m.wrap(output.SanitizeLines(notes), width), "\n")
	if len(lines) > room {
		lines = lines[:room]
		end := strings.TrimRight(lines[room-1], " ")
		if width > 0 {
			end = lipgloss.NewStyle().MaxWidth(width - len(more)).Render(end)
		}
		lines[room-1] = end + more
	}
	return m.once(partKey{part: "notes", text: strings.Join(lines, "\n")}, func() string {
		return lipgloss.NewStyle().Foreground(common.MutedColor).Width(width).Render(strings.Join(lines, "\n"))
	}) + "\n"
}

// renderSummary renders the workout summary. A line that is too long for the terminal
// ends in "…". That of an exercise loses the end of its name first, so that it still
// says how many sets are done.
func (m SessionModel) renderSummary() string {
	var b strings.Builder
	writeLine := func(line string) { b.WriteString(common.CutLine(line, m.width) + "\n") }

	duration := time.Since(m.startTime)

	b.WriteString(common.TitleStyle.Render(common.CutLine("Workout Complete!", m.width)))
	b.WriteString("\n\n")

	writeLine(fmt.Sprintf("Title: %s", output.Sanitize(m.title)))
	writeLine(fmt.Sprintf("Duration: %s", formatDuration(duration)))
	writeLine(fmt.Sprintf("Exercises: %d", len(m.exercises)))
	completed, total := m.countSets()
	writeLine(fmt.Sprintf("Sets completed: %d/%d", completed, total))
	b.WriteString("\n")

	// Exercise summary
	for _, ex := range m.exercises {
		status := common.SuccessStyle.Render("✓")
		if !ex.Done {
			status = common.WarningStyle.Render("○")
		}
		completeSets := 0
		for _, s := range ex.Sets {
			if s.Complete {
				completeSets++
			}
		}
		status += " "
		name := output.Sanitize(ex.Template.Title)
		sets := fmt.Sprintf(" (%d/%d sets)", completeSets, len(ex.Sets))
		if room := m.width - lipgloss.Width(status+sets); room > 0 {
			name = common.CutLine(name, room)
		}
		writeLine(status + name + sets)
	}

	return b.String()
}

// countCompleteExercises counts done exercises
func (m SessionModel) countCompleteExercises() int {
	count := 0
	for _, ex := range m.exercises {
		if ex.Done {
			count++
		}
	}
	return count
}

// countSets counts the completed sets and all sets
func (m SessionModel) countSets() (completed, total int) {
	for _, ex := range m.exercises {
		total += len(ex.Sets)
		for _, s := range ex.Sets {
			if s.Complete {
				completed++
			}
		}
	}
	return completed, total
}

// formatDuration formats a duration as HH:MM:SS
func formatDuration(d time.Duration) string {
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60

	if h > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

// GetExercises returns the exercise data
func (m SessionModel) GetExercises() []ExerciseData {
	return m.exercises
}

// IsFinished returns true if workout was completed
func (m SessionModel) IsFinished() bool {
	return m.finished
}

// GetStartTime returns the workout start time
func (m SessionModel) GetStartTime() time.Time {
	return m.startTime
}

// GetTitle returns the workout title
func (m SessionModel) GetTitle() string {
	return m.title
}

// SessionResult contains the results of a completed workout session
type SessionResult struct {
	Title     string
	StartTime time.Time
	EndTime   time.Time
	Exercises []ExerciseData
	Finished  bool
	// Summary says what was done in a finished workout, in lines that fit the terminal.
	// The caller prints it: the session's own screen is gone when the session returns.
	Summary string
}

// RunBlankSession starts a session without exercises, with templates as in
// NewBlankSession. opts are added to the program's options.
func RunBlankSession(title string, templates []api.ExerciseTemplate, opts ...tea.ProgramOption) (*SessionResult, error) {
	return runModel(NewBlankSession(title, templates), opts...)
}

// RunSessionFromRoutine starts a session from a routine, with types as in
// NewSessionFromRoutine. opts are added to the program's options.
func RunSessionFromRoutine(routine *api.Routine, types map[string]string, opts ...tea.ProgramOption) (*SessionResult, error) {
	return runModel(NewSessionFromRoutine(routine, types), opts...)
}

func runModel(model SessionModel, opts ...tea.ProgramOption) (*SessionResult, error) {
	p := common.NewProgram(model, append([]tea.ProgramOption{tea.WithAltScreen()}, opts...)...)

	finalModel, err := p.Run()
	if err != nil {
		return nil, err
	}

	if m, ok := finalModel.(SessionModel); ok {
		result := &SessionResult{
			Title:     m.GetTitle(),
			StartTime: m.GetStartTime(),
			EndTime:   time.Now(),
			Exercises: m.GetExercises(),
			Finished:  m.IsFinished(),
		}
		if result.Finished {
			result.Summary = m.renderSummary()
		}
		return result, nil
	}

	return nil, nil
}
