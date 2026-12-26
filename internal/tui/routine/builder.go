package routine

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
	"github.com/obay/hevycli/internal/tui/common"
)

// Mode represents the current interaction mode
type Mode int

const (
	ModeTitle Mode = iota
	ModeExerciseList
	ModeAddExercise
	ModeEditSets
	ModeConfirm
)

// RoutineExercise represents an exercise in the routine being built
type RoutineExercise struct {
	Template    api.ExerciseTemplate
	Sets        int
	RestSeconds int
	Notes       string
}

// exerciseListItem for the routine exercise list
type exerciseListItem struct {
	exercise RoutineExercise
	index    int
}

func (i exerciseListItem) Title() string {
	return fmt.Sprintf("%d. %s", i.index+1, output.Sanitize(i.exercise.Template.Title))
}

func (i exerciseListItem) Description() string {
	return fmt.Sprintf("%d sets • %ds rest", i.exercise.Sets, i.exercise.RestSeconds)
}

func (i exerciseListItem) FilterValue() string {
	return i.exercise.Template.Title
}

// templateListItem for the exercise template selection
type templateListItem struct {
	template api.ExerciseTemplate
}

func (i templateListItem) Title() string { return output.Sanitize(i.template.Title) }
func (i templateListItem) Description() string {
	return output.Sanitize(i.template.PrimaryMuscleGroup + " • " + i.template.Equipment)
}
func (i templateListItem) FilterValue() string { return i.template.Title }

// BuilderModel is the routine builder TUI model
type BuilderModel struct {
	client         *api.Client
	mode           Mode
	title          string
	titleInput     textinput.Model
	exercises      []RoutineExercise
	exerciseList   list.Model
	templateList   list.Model
	templateSearch textinput.Model
	allTemplates   []api.ExerciseTemplate
	filteredTempls []api.ExerciseTemplate
	setsInput      textinput.Model
	restInput      textinput.Model
	notesInput     textinput.Model
	editingIndex   int
	confirmScroll  int   // lines of exercises above the ones the confirm screen shows
	editErr        error // why the edit screen refused its input
	loading        bool  // the exercise templates are being fetched
	saving         bool  // the create request is running
	err            error // the failure shown on screen
	failure        error // the last failed load or save, until a save works
	saved          bool
	createdRoutine *api.Routine
	quitting       bool
	width          int
	height         int
	omit           omission                // what the screen leaves out to fit; set by fitted
	wrapped        map[wrapKey]string      // the texts wrapped so far; set by fitted
	shortLists     map[omission]list.Model // the list of the screen as shortened returns it; set by fitted
}

// omission says what a screen leaves out in a short terminal. Each step also
// leaves out everything before it: the parts that matter least go first.
type omission int

const (
	omitNothing omission = iota
	omitBlankLines
	omitDetails // the line below each exercise of the lists, and their page dots
	omitCounts  // the number of exercises, and the titles of the lists
	omitName    // the name of the builder
	omitTitle   // the title of the routine, or of the exercise in edit
	omitMarker  // what says on the confirm screen that there are more exercises
	omitHelp
	omitAllButOne // all but an error and the field or exercise that keys act on
)

// Labels of the text inputs
const (
	titleLabel  = "Title: "
	searchLabel = "Search: "
	setsLabel   = "Sets: "
	restLabel   = "Rest (seconds): "
	notesLabel  = "Notes: "
)

// confirmQuestion is what enter answers on the confirm screen.
const confirmQuestion = "Save Routine?"

// Widest sizes of the text inputs, in columns of typed text
const (
	textWidth   = 40
	numberWidth = 10
)

// Sizes of the lists until the terminal reports its own, and in a terminal that
// has none
const (
	listWidth          = 60
	exerciseListHeight = 10 // the least in every terminal; shortened adds to it
	templateListHeight = 12
)

// NewBuilderModel creates a new routine builder model
func NewBuilderModel(client *api.Client) BuilderModel {
	// Title input
	ti := textinput.New()
	ti.Placeholder = "Enter routine title..."
	ti.Focus()
	ti.CharLimit = 100
	ti.Width = textWidth
	ti.PromptStyle = common.FocusedStyle
	ti.TextStyle = common.NormalItemStyle

	// Template search input
	ts := textinput.New()
	ts.Placeholder = "Search exercises..."
	ts.CharLimit = 50
	ts.Width = textWidth
	ts.PromptStyle = common.FocusedStyle

	// Sets input
	si := textinput.New()
	si.Placeholder = "3"
	si.CharLimit = 2
	si.Width = numberWidth
	si.PromptStyle = common.FocusedStyle

	// Rest input
	ri := textinput.New()
	ri.Placeholder = "90"
	ri.CharLimit = 4
	ri.Width = numberWidth
	ri.PromptStyle = common.FocusedStyle

	// Notes input
	ni := textinput.New()
	ni.Placeholder = "Optional notes..."
	ni.CharLimit = 200
	ni.Width = textWidth
	ni.PromptStyle = common.FocusedStyle

	// Exercise list for routine. Both lists hide their own help line: it names
	// keys the builder does not pass on, and each screen has a help line.
	delegate := exerciseDelegate()

	el := list.New([]list.Item{}, delegate, listWidth, exerciseListHeight)
	el.Title = "Exercises"
	el.SetShowStatusBar(false)
	el.SetFilteringEnabled(false)
	el.SetShowHelp(false)
	el.Styles.Title = common.SubtitleStyle

	// Template list for adding exercises
	tl := list.New([]list.Item{}, delegate, listWidth, templateListHeight)
	tl.Title = "Select Exercise"
	// The screen shows the number of exercises above the list.
	tl.SetShowStatusBar(false)
	tl.SetFilteringEnabled(false)
	tl.SetShowHelp(false)
	tl.Styles.Title = common.TitleStyle

	return BuilderModel{
		client:         client,
		mode:           ModeTitle,
		titleInput:     ti,
		exerciseList:   el,
		templateList:   tl,
		templateSearch: ts,
		setsInput:      si,
		restInput:      ri,
		notesInput:     ni,
		loading:        true,
	}
}

// exerciseDelegate draws the exercises of both lists.
func exerciseDelegate() common.WideDelegate {
	delegate := common.WideDelegate{DefaultDelegate: list.NewDefaultDelegate()}
	delegate.Styles.SelectedTitle = common.SelectedItemStyle
	delegate.Styles.SelectedDesc = lipgloss.NewStyle().Foreground(common.SecondaryColor)
	return delegate
}

// Messages
type templatesLoadedMsg struct {
	templates []api.ExerciseTemplate
}

type routineCreatedMsg struct {
	routine *api.Routine
}

type errMsg struct {
	err error
}

// loadTemplates fetches every exercise template from the API
func loadTemplates(client *api.Client) tea.Cmd {
	return func() tea.Msg {
		templates, err := cmdutil.FetchAllExercises(client)
		if err != nil {
			return errMsg{err: fmt.Errorf("failed to fetch exercises: %w", err)}
		}
		return templatesLoadedMsg{templates: templates}
	}
}

// createRoutine saves the routine to the API
func createRoutine(client *api.Client, title string, exercises []RoutineExercise) tea.Cmd {
	return func() tea.Msg {
		// Build the request
		var apiExercises []api.CreateRoutineExercise
		for _, ex := range exercises {
			sets := make([]api.CreateRoutineSet, ex.Sets)
			for j := 0; j < ex.Sets; j++ {
				sets[j] = api.CreateRoutineSet{
					Type: api.SetTypeNormal,
				}
			}
			restSeconds := ex.RestSeconds
			var notes *string
			if ex.Notes != "" {
				notes = &ex.Notes
			}
			apiExercises = append(apiExercises, api.CreateRoutineExercise{
				ExerciseTemplateID: ex.Template.ID,
				SupersetID:         nil,
				RestSeconds:        &restSeconds,
				Notes:              notes,
				Sets:               sets,
			})
		}

		req := &api.CreateRoutineRequest{
			Routine: api.CreateRoutineData{
				Title:     title,
				Exercises: apiExercises,
			},
		}

		routine, err := client.CreateRoutine(req)
		if err != nil {
			return errMsg{err: fmt.Errorf("failed to create routine: %w", err)}
		}

		return routineCreatedMsg{routine: routine}
	}
}

// Init initializes the model
func (m BuilderModel) Init() tea.Cmd {
	return tea.Batch(
		textinput.Blink,
		loadTemplates(m.client),
	)
}

// Update handles messages
func (m BuilderModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyPress(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		width := common.ListRoom(msg.Width, common.ListMargin, listWidth)
		m.exerciseList.SetWidth(width)                                                    // shortened sets its height
		m.templateList.SetSize(width, common.ListRoom(msg.Height, 0, templateListHeight)) // renderList cuts it to its room
		m.fitInputs()

	case templatesLoadedMsg:
		m.allTemplates = msg.templates
		m.loading = false
		m.filterTemplates()

	case routineCreatedMsg:
		m.createdRoutine = msg.routine
		m.failure = nil
		m.saved = true
		m.saving = false
		m.quitting = true
		return m, tea.Quit

	case errMsg:
		m.err = msg.err
		m.failure = msg.err
		m.loading = false
		m.saving = false
	}

	// Lists handle messages other than keys here; keys reach them only through
	// handleKeyPress, so that typed text cannot move or quit a list.
	var listCmd tea.Cmd
	switch m.mode {
	case ModeExerciseList:
		m.exerciseList, listCmd = m.exerciseList.Update(msg)
	case ModeAddExercise:
		m.templateList, listCmd = m.templateList.Update(msg)
	}

	inputCmd := m.updateInputs(msg)
	return m, tea.Batch(listCmd, inputCmd)
}

// minInputColumns is the least room a text input takes beside its label. With
// less, the label goes on the line above.
const minInputColumns = 10

// besideLabel reports whether a text input fits on the line of its label. A
// terminal with no size reports 0 columns, and Bubble Tea does not cut its lines.
func (m BuilderModel) besideLabel(label string) bool {
	return m.width <= 0 || m.width-lipgloss.Width(label) >= minInputColumns
}

// fitInputs gives every text input the columns that the terminal and its label
// leave, also on the screens that are not open: the size arrives only once.
func (m *BuilderModel) fitInputs() {
	fit := func(input *textinput.Model, label string, widest int) {
		columns := m.width
		if columns > 0 && m.besideLabel(label) {
			columns -= lipgloss.Width(label)
		}
		common.FitTextInput(input, columns, widest)
	}
	fit(&m.titleInput, titleLabel, textWidth)
	fit(&m.templateSearch, searchLabel, textWidth)
	fit(&m.setsInput, setsLabel, numberWidth)
	fit(&m.restInput, restLabel, numberWidth)
	fit(&m.notesInput, notesLabel, textWidth)
}

// updateInputs passes a message to the text inputs of the current mode. Only
// the focused input reacts to keys.
func (m *BuilderModel) updateInputs(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch m.mode {
	case ModeTitle:
		m.titleInput, cmd = m.titleInput.Update(msg)
	case ModeAddExercise:
		prevSearch := m.templateSearch.Value()
		m.templateSearch, cmd = m.templateSearch.Update(msg)
		if m.templateSearch.Value() != prevSearch {
			m.filterTemplates()
		}
	case ModeEditSets:
		var setsCmd, restCmd, notesCmd tea.Cmd
		m.setsInput, setsCmd = m.setsInput.Update(msg)
		m.restInput, restCmd = m.restInput.Update(msg)
		m.notesInput, notesCmd = m.notesInput.Update(msg)
		cmd = tea.Batch(setsCmd, restCmd, notesCmd)
	}
	return cmd
}

// acceptsText reports whether the current mode has a text input to type into.
func (m BuilderModel) acceptsText() bool {
	return m.mode == ModeTitle || m.mode == ModeAddExercise || m.mode == ModeEditSets
}

// handleKeyPress processes key events based on current mode
func (m BuilderModel) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// No screen shows while the routine is saved, so a key would act unseen, and
	// a second Enter would create the routine twice. Only quitting works.
	if m.saving && msg.Type != tea.KeyCtrlC {
		return m, nil
	}

	// Text goes to the input before any shortcut is matched: several letters can
	// arrive as one message, and String() of the text "tab" equals the tab key's.
	// The input compares strings too; marking the text as pasted, which puts its
	// String() in brackets, makes it insert the text as it is. Alt+letter is an
	// editing key of the input, not text.
	if msg.Type == tea.KeyRunes && !msg.Alt {
		if m.acceptsText() {
			msg.Paste = true
			cmd := m.updateInputs(msg)
			return m, cmd
		}
		if len(msg.Runes) > 1 {
			return m.handleLetters(msg)
		}
	}

	switch msg.String() {
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit

	case "esc":
		switch m.mode {
		case ModeTitle:
			m.quitting = true
			return m, tea.Quit
		case ModeExerciseList:
			m.mode = ModeTitle
			m.titleInput.Focus()
		case ModeAddExercise:
			m.mode = ModeExerciseList
			m.templateSearch.SetValue("")
			m.filterTemplates()
		case ModeEditSets:
			m.editErr = nil
			m.mode = ModeExerciseList
			m.setsInput.Blur()
			m.restInput.Blur()
			m.notesInput.Blur()
		case ModeConfirm:
			// Only a failed save can leave an error here, and it ends with the screen.
			m.err = nil
			m.mode = ModeExerciseList
		}
		return m, nil

	case "enter":
		return m.handleEnter()

	case "a":
		if m.mode == ModeExerciseList {
			m.mode = ModeAddExercise
			m.templateSearch.Focus()
			return m, nil
		}

	case "d":
		if m.mode == ModeExerciseList && len(m.exercises) > 0 {
			selected := m.exerciseList.Index()
			if selected >= 0 && selected < len(m.exercises) {
				m.exercises = append(m.exercises[:selected], m.exercises[selected+1:]...)
				m.updateExerciseList()
			}
			return m, nil
		}

	case "K", "J":
		if m.mode == ModeExerciseList {
			step := 1
			if msg.String() == "K" {
				step = -1
			}
			m.moveSelectedExercise(step)
			return m, nil
		}

	case "s":
		if m.mode == ModeExerciseList && len(m.exercises) > 0 && m.title != "" {
			m.mode = ModeConfirm
			m.confirmScroll = 0
			return m, nil
		}

	case "up", "down":
		var cmd tea.Cmd
		switch m.mode {
		case ModeExerciseList:
			m.exerciseList, cmd = m.exerciseList.Update(msg)
			return m, cmd
		case ModeAddExercise:
			m.templateList, cmd = m.templateList.Update(msg)
			return m, cmd
		case ModeConfirm:
			step := 1
			if msg.String() == "up" {
				step = -1
			}
			// From the lines on screen, which a resize or an error can have moved.
			screen := m.fitted().layoutConfirm()
			m.confirmScroll = max(0, min(screen.first+step, screen.last))
			return m, nil
		}

	case "tab":
		if m.mode == ModeEditSets {
			if m.setsInput.Focused() {
				m.setsInput.Blur()
				m.restInput.Focus()
			} else if m.restInput.Focused() {
				m.restInput.Blur()
				m.notesInput.Focus()
			} else {
				m.notesInput.Blur()
				m.setsInput.Focus()
			}
			return m, nil
		}
	}

	// Any other key, such as space or backspace, edits the focused input.
	cmd := m.updateInputs(msg)
	return m, cmd
}

// handleLetters processes several letters that arrived as one message on a screen
// without a text input: shortcuts pressed quickly, or one held down. Each letter
// acts as its own key press, on the screen that the letters before it opened.
// Pasted text does nothing, and neither does text that spells a key's name.
func (m BuilderModel) handleLetters(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.Paste || common.IsKeyName(string(msg.Runes)) {
		return m, nil
	}

	var model tea.Model = m
	var cmds []tea.Cmd
	for _, r := range msg.Runes {
		var cmd tea.Cmd
		model, cmd = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		cmds = append(cmds, cmd)
	}
	return model, tea.Batch(cmds...)
}

// handleEnter processes enter key based on current mode
func (m BuilderModel) handleEnter() (tea.Model, tea.Cmd) {
	switch m.mode {
	case ModeTitle:
		if title := strings.TrimSpace(m.titleInput.Value()); title != "" {
			m.title = title
			m.mode = ModeExerciseList
			m.titleInput.Blur()
		}

	case ModeExerciseList:
		// Edit selected exercise sets
		if len(m.exercises) > 0 {
			selected := m.exerciseList.Index()
			if selected >= 0 && selected < len(m.exercises) {
				m.editingIndex = selected
				ex := m.exercises[selected]
				m.setsInput.SetValue(fmt.Sprintf("%d", ex.Sets))
				m.restInput.SetValue(fmt.Sprintf("%d", ex.RestSeconds))
				m.notesInput.SetValue(ex.Notes)
				m.mode = ModeEditSets
				m.setsInput.Focus()
				m.restInput.Blur()
				m.notesInput.Blur()
			}
		}

	case ModeAddExercise:
		// Select exercise template
		if len(m.filteredTempls) > 0 {
			selected := m.templateList.SelectedItem()
			if item, ok := selected.(templateListItem); ok {
				// Add exercise with defaults
				m.exercises = append(m.exercises, RoutineExercise{
					Template:    item.template,
					Sets:        3,
					RestSeconds: 90,
					Notes:       "",
				})
				m.updateExerciseList()
				m.mode = ModeExerciseList
				m.templateSearch.SetValue("")
				m.filterTemplates()
			}
		}

	case ModeEditSets:
		// Save exercise settings
		if m.editingIndex >= 0 && m.editingIndex < len(m.exercises) {
			sets, rest, err := m.parseSetsAndRest()
			m.editErr = err
			if err != nil {
				return m, nil
			}
			m.exercises[m.editingIndex].Sets = sets
			m.exercises[m.editingIndex].RestSeconds = rest
			m.exercises[m.editingIndex].Notes = m.notesInput.Value()
			m.updateExerciseList()
		}
		m.mode = ModeExerciseList
		m.setsInput.Blur()
		m.restInput.Blur()
		m.notesInput.Blur()

	case ModeConfirm:
		// Save routine. The error of an earlier try would make this one look failed.
		m.err = nil
		m.saving = true
		return m, createRoutine(m.client, m.title, m.exercises)
	}

	return m, nil
}

// maxSets is the most sets the builder accepts for one exercise.
const maxSets = 20

// parseSetsAndRest reads the sets and rest fields of the edit screen. If one is
// invalid, it moves the focus there and returns an error that says what is
// accepted.
func (m *BuilderModel) parseSetsAndRest() (sets, rest int, err error) {
	sets, err = strconv.Atoi(strings.TrimSpace(m.setsInput.Value()))
	if err != nil || sets < 1 || sets > maxSets {
		m.restInput.Blur()
		m.notesInput.Blur()
		m.setsInput.Focus()
		return 0, 0, fmt.Errorf("sets must be a whole number from 1 to %d", maxSets)
	}
	rest, err = strconv.Atoi(strings.TrimSpace(m.restInput.Value()))
	if err != nil || rest < 0 {
		m.setsInput.Blur()
		m.notesInput.Blur()
		m.restInput.Focus()
		return 0, 0, errors.New("rest must be a whole number of seconds, 0 or more")
	}
	return sets, rest, nil
}

// filterTemplates filters templates based on search input and selects the first
// match: the old position may lie past the end of the new list
func (m *BuilderModel) filterTemplates() {
	query := strings.ToLower(m.templateSearch.Value())
	if query == "" {
		m.filteredTempls = m.allTemplates
	} else {
		m.filteredTempls = nil
		for _, t := range m.allTemplates {
			if strings.Contains(strings.ToLower(t.Title), query) ||
				strings.Contains(strings.ToLower(t.PrimaryMuscleGroup), query) {
				m.filteredTempls = append(m.filteredTempls, t)
			}
		}
	}
	m.updateTemplateList()
	m.templateList.ResetSelected()
}

// updateTemplateList updates the template list items
func (m *BuilderModel) updateTemplateList() {
	items := make([]list.Item, len(m.filteredTempls))
	for i, t := range m.filteredTempls {
		items[i] = templateListItem{template: t}
	}
	m.templateList.SetItems(items)
}

// updateExerciseList updates the exercise list items and keeps the selected
// position. If that is past the new end, it selects the last exercise: the list
// itself would stay past its end or jump to the top of the page before
func (m *BuilderModel) updateExerciseList() {
	items := make([]list.Item, len(m.exercises))
	for i, ex := range m.exercises {
		items[i] = exerciseListItem{exercise: ex, index: i}
	}
	selected := m.exerciseList.Index()
	m.exerciseList.SetItems(items)
	m.exerciseList.Select(max(0, min(selected, len(items)-1)))
}

// moveSelectedExercise swaps the selected exercise with the one step places
// away and keeps it selected. At either end of the list it does nothing.
func (m *BuilderModel) moveSelectedExercise(step int) {
	from := m.exerciseList.Index()
	to := from + step
	if from >= len(m.exercises) || to < 0 || to >= len(m.exercises) {
		return
	}
	m.exercises[from], m.exercises[to] = m.exercises[to], m.exercises[from]
	m.updateExerciseList()
	m.exerciseList.Select(to)
}

// View renders the model
func (m BuilderModel) View() string {
	if m.quitting {
		if m.saved && m.createdRoutine != nil {
			return common.SuccessStyle.Render(fmt.Sprintf("✓ Routine '%s' created successfully!\n  ID: %s\n",
				output.Sanitize(m.createdRoutine.Title), output.Sanitize(m.createdRoutine.ID)))
		}
		return ""
	}
	return m.fitted().renderScreen()
}

// fitted returns the model with as little left out as its screen needs to fit in
// the terminal: Bubble Tea drops the top lines of a higher screen. A terminal with
// no size reports 0 rows, and gets everything.
//
// Nothing that comes back in a higher terminal takes rows from the exercises: a
// text returns when the screen with it shows as many as the highest screen that
// has no room for it. Until then the rows it needs more stay empty. The blank lines
// of the add-exercise screen wait a little longer: see leaveOut.
func (m BuilderModel) fitted() BuilderModel {
	m.omit = omitNothing
	m.wrapped = map[wrapKey]string{}
	m.shortLists = map[omission]list.Model{}
	return m.leaveOut()
}

// leaveOut leaves out as much more as the screen needs to fit in the rows of
// m.height, and to show no fewer exercises than in a lower terminal.
func (m BuilderModel) leaveOut() BuilderModel {
	for m.height > 0 && m.omit < omitAllButOne && lipgloss.Height(m.renderScreen()) > m.height {
		m.omit++
	}
	room := m.exerciseRoom()
	if m.height <= 0 || m.omit == omitAllButOne || room == 0 {
		return m
	}

	lowest := m
	lowest.height = 1
	lower := m
	lower.omit++
	lower.height = lipgloss.Height(lowest.renderScreen()) - 1
	if m.mode == ModeAddExercise && m.omit == omitNothing {
		// The blank lines of this screen wait for the rows of one more exercise.
		// Where they only just fit, they would take the place of an exercise.
		delegate := exerciseDelegate()
		lower.height += delegate.Height() + delegate.Spacing()
	}
	lower.height = min(m.height, lower.height)
	if room >= lower.height {
		return m // each exercise takes at least a row
	}
	least := lower.leaveOut().exerciseRoom()
	if room >= least {
		return m
	}
	for m.omit < omitHelp && m.exerciseRoom() < least {
		m.omit++
	}
	// More exercises than that would have to go again when the next text returns.
	for m.height > 1 {
		shorter := m
		shorter.height--
		if shorter.exerciseRoom() < least {
			break
		}
		m = shorter
	}
	return m
}

// exerciseRoom returns how much of the exercises the screen shows at once: rows of
// a list, or lines of the confirm screen. It is 0 on a screen without exercises.
func (m BuilderModel) exerciseRoom() int {
	var l list.Model
	switch {
	case m.saving:
		return 0
	case m.mode == ModeConfirm:
		return m.layoutConfirm().room
	case m.mode == ModeExerciseList && len(m.exercises) > 0:
		l = m.fitList(m.exerciseListParts())
	case m.mode == ModeAddExercise && !m.loading:
		l = m.fitList(m.templateListParts())
	default:
		return 0
	}
	return min(l.Paginator.PerPage, len(l.Items()))
}

// gap ends a text and leaves a blank line below it, if there is room for one.
func (m BuilderModel) gap() string {
	if m.omit >= omitBlankLines {
		return "\n"
	}
	return "\n\n"
}

// renderScreen renders the screen of the current mode.
func (m BuilderModel) renderScreen() string {
	if m.omit == omitAllButOne {
		return m.renderAllButOne()
	}

	var b strings.Builder
	b.WriteString(m.renderHeader())

	// Saving state. Fetching the templates does not hide the screens: keys work
	// meanwhile, and the user must see what they do.
	if m.saving {
		b.WriteString(m.renderSaving())
		if m.omit < omitBlankLines {
			b.WriteString("\n")
		}
		return b.String()
	}

	switch m.mode {
	case ModeTitle:
		b.WriteString(m.renderTitleMode())
	case ModeExerciseList:
		b.WriteString(m.renderExerciseListMode())
	case ModeAddExercise:
		b.WriteString(m.renderAddExerciseMode())
	case ModeEditSets:
		b.WriteString(m.renderEditSetsMode())
	case ModeConfirm:
		b.WriteString(m.renderConfirmMode())
	}

	if m.omit >= omitHelp {
		// Without the help line, the line break before it would be an empty row.
		return strings.TrimRight(b.String(), "\n")
	}
	return b.String()
}

// renderAllButOne renders the last error and what the keys act on, cut to the
// height of the terminal. The error leaves at least one line for the other.
func (m BuilderModel) renderAllButOne() string {
	var failure []string
	if text := m.renderError(); text != "" {
		failure = strings.Split(text, "\n")
	}
	room := m.height
	if len(failure) > 0 {
		room = max(1, m.height-1)
	}

	text, end := m.renderKeyPart()
	lines := strings.Split(text, "\n")
	if cut := len(lines) - room; cut > 0 && end {
		lines = lines[cut:]
	} else if cut > 0 {
		lines = lines[:room]
	}
	failure = failure[:min(len(failure), m.height-len(lines))]
	return strings.Join(append(failure, lines...), "\n")
}

// renderKeyPart renders the part of the screen that the keys act on. end reports
// whether its last lines matter most, not its first.
func (m BuilderModel) renderKeyPart() (text string, end bool) {
	switch {
	case m.saving:
		return m.renderSaving(), false
	case m.mode == ModeTitle:
		return m.renderInput(titleLabel, m.titleInput), true
	case m.mode == ModeExerciseList && len(m.exercises) == 0:
		return m.renderNoExercises(), false
	case m.mode == ModeExerciseList:
		return m.renderSelected(m.exerciseList), true
	case m.mode == ModeAddExercise:
		search := m.renderInput(searchLabel, m.templateSearch)
		if len(m.filteredTempls) == 0 {
			return search, true
		}
		return search + "\n" + m.renderSelected(m.templateList), true
	case m.mode == ModeEditSets && m.restInput.Focused():
		return m.renderInput(restLabel, m.restInput), true
	case m.mode == ModeEditSets && m.notesInput.Focused():
		return m.renderInput(notesLabel, m.notesInput), true
	case m.mode == ModeEditSets:
		return m.renderInput(setsLabel, m.setsInput), true
	default:
		return m.wrap(&common.SubtitleStyle, confirmQuestion), false
	}
}

// renderSelected renders only the selected row of a list.
func (m BuilderModel) renderSelected(l list.Model) string {
	l = m.shortened(l)
	l.SetHeight(1)
	return l.View()
}

func (m BuilderModel) renderSaving() string {
	return m.wrap(&mutedStyle, "Loading...")
}

// renderError renders the last failure, or why the edit screen refused its input.
func (m BuilderModel) renderError() string {
	switch {
	case m.mode == ModeEditSets && m.editErr != nil:
		return m.wrap(&common.ErrorStyle, fmt.Sprintf("Error: %v", m.editErr))
	case m.err != nil:
		return m.wrap(&common.ErrorStyle, "Error: "+output.SanitizeLines(m.err.Error()))
	}
	return ""
}

// renderHelp renders the help line, if there is room for one.
func (m BuilderModel) renderHelp(text string) string {
	if m.omit >= omitHelp {
		return ""
	}
	return m.wrap(&common.HelpStyle, text)
}

// renderHeader renders what every screen starts with: the name of the builder and
// the last failure.
func (m BuilderModel) renderHeader() string {
	header := ""
	if m.omit < omitName {
		header = m.wrap(&common.TitleStyle, "Create Routine") + m.gap()
	}
	if m.err != nil {
		header += m.wrap(&common.ErrorStyle, "Error: "+output.SanitizeLines(m.err.Error())) + m.gap()
	}
	return header
}

// Styles of the texts that common has no style for
var (
	plainStyle = lipgloss.NewStyle()
	mutedStyle = lipgloss.NewStyle().Foreground(common.MutedColor)
)

// wrapKey names a wrapped text. The width is the same for a whole drawing.
type wrapKey struct {
	style   *lipgloss.Style
	margins bool
	text    string
}

// wrap renders a text in the columns of the terminal: Bubble Tea cuts off the
// rest of a longer line. A terminal with no size reports 0 columns, and Bubble
// Tea does not cut its lines. The margins of the style are blank lines.
//
// It wraps each text once per drawing: leaveOut lays the screen out many times,
// and wrapping is the slowest part of that.
func (m BuilderModel) wrap(style *lipgloss.Style, text string) string {
	key := wrapKey{style: style, margins: m.omit < omitBlankLines, text: text}
	if done, ok := m.wrapped[key]; ok {
		return done
	}
	sized := *style
	if !key.margins {
		sized = sized.UnsetMargins()
	}
	if m.width > 0 && lipgloss.Width(text) > m.width {
		sized = sized.Width(m.width)
	}
	done := sized.Render(text)
	if m.wrapped != nil {
		m.wrapped[key] = done
	}
	return done
}

// renderList renders a list between the texts above it and the help line.
func (m BuilderModel) renderList(above string, l list.Model, help string) string {
	return above + fillLastPage(m.fitList(above, l, help)).View() + belowList(help)
}

// fillLastPage returns a list to draw whose last page is as full as the others: it
// starts with the last exercises of the page before. Without them it shows only the
// exercises left over, which can be fewer in a higher terminal.
//
// The exercises shown twice are in the list twice, so that its page dots stay
// right. Its indexes are not those of the list that keys act on.
func fillLastPage(l list.Model) list.Model {
	items := l.Items()
	missing := l.Paginator.PerPage - l.Paginator.ItemsOnPage(len(items))
	if missing <= 0 || l.Paginator.Page == 0 {
		return l
	}
	first := l.Paginator.Page * l.Paginator.PerPage // of the last page
	selected := l.Index()
	l.SetItems(slices.Concat(items[:first], items[first-missing:]))
	l.Select(selected + missing)
	return l
}

// belowList returns what follows a list: the help line, if there is one.
func belowList(help string) string {
	if help == "" {
		return ""
	}
	return "\n" + help
}

// fitList shortens a list if the screen would be higher than the terminal: Bubble
// Tea drops the top lines of such a screen. Once the screen leaves something out,
// the list takes all the room there is.
func (m BuilderModel) fitList(above string, l list.Model, help string) list.Model {
	l = m.shortened(l)
	if m.height > 0 {
		used := strings.Count(m.renderHeader()+above+belowList(help), "\n")
		if room := max(1, m.height-used); m.omit > omitNothing || room < l.Height() {
			l.SetHeight(room)
		}
	}
	return l
}

// shortened returns the list without its parts that the screen leaves out, and
// before it is cut to its room. It does so once per drawing for each omission: a
// list draws its title and page dots again at each change.
func (m BuilderModel) shortened(l list.Model) list.Model {
	if done, ok := m.shortLists[m.omit]; ok {
		return done
	}
	if hidden := len(l.Items()) - l.Paginator.PerPage; m.mode == ModeExerciseList && m.height > 0 && hidden > 0 {
		// High enough for every exercise and no higher, so that the help line stays
		// near them in a tall terminal. fitList cuts it to its room.
		delegate := exerciseDelegate()
		l.SetHeight(l.Height() + hidden*(delegate.Height()+delegate.Spacing()))
	}
	if m.omit >= omitBlankLines {
		l.Styles.TitleBar = l.Styles.TitleBar.PaddingBottom(0)
		l.Styles.Title = l.Styles.Title.UnsetMargins()
	}
	if m.omit >= omitDetails {
		delegate := exerciseDelegate()
		delegate.ShowDescription = false
		delegate.SetSpacing(0)
		l.SetDelegate(delegate)
		l.SetShowPagination(false)
	}
	if m.omit >= omitCounts {
		l.SetShowTitle(false)
	}
	if m.shortLists != nil {
		m.shortLists[m.omit] = l
	}
	return l
}

// renderInput renders a text input with its label beside it, or above it in a
// narrow terminal.
func (m BuilderModel) renderInput(label string, input textinput.Model) string {
	if m.besideLabel(label) {
		return label + input.View()
	}
	return m.wrap(&plainStyle, strings.TrimSpace(label)) + "\n" + input.View()
}

func (m BuilderModel) renderTitleMode() string {
	var b strings.Builder
	b.WriteString(m.renderInput(titleLabel, m.titleInput))
	b.WriteString(m.gap())
	b.WriteString(m.renderHelp("enter continue • esc cancel"))
	return b.String()
}

func (m BuilderModel) renderExerciseListMode() string {
	if len(m.exercises) == 0 {
		return m.renderRoutineTitle() + m.renderNoExercises() + m.gap() +
			m.renderHelp("[a] add exercise • [esc] back")
	}
	return m.renderList(m.exerciseListParts())
}

// renderRoutineTitle renders the title of the routine, if there is room for it.
func (m BuilderModel) renderRoutineTitle() string {
	if m.omit >= omitTitle {
		return ""
	}
	label := lipgloss.NewStyle().Foreground(common.SecondaryColor).Render(titleLabel)
	return m.wrap(&plainStyle, label+m.title) + m.gap()
}

// exerciseListParts returns the exercise list with the texts around it.
func (m BuilderModel) exerciseListParts() (above string, l list.Model, help string) {
	// Two lines, so that an 80-column terminal does not break one of them.
	help = m.renderHelp(
		"↑/↓ navigate • [a] add • [enter] edit • [d] delete • [s] save • [esc] back\n" +
			"[K/J] move up/down")
	return m.renderRoutineTitle(), m.exerciseList, help
}

func (m BuilderModel) renderNoExercises() string {
	return m.wrap(&mutedStyle, "No exercises added yet. Press 'a' to add exercises.")
}

func (m BuilderModel) renderAddExerciseMode() string {
	if m.loading {
		return m.renderSearch() + m.wrap(&mutedStyle, "Loading exercises...") + m.gap() + m.renderAddExerciseHelp()
	}
	return m.renderList(m.templateListParts())
}

func (m BuilderModel) renderSearch() string {
	return m.renderInput(searchLabel, m.templateSearch) + m.gap()
}

func (m BuilderModel) renderAddExerciseHelp() string {
	help := "esc cancel"
	if len(m.filteredTempls) > 0 {
		// While loading, after a load error and without a match there is no row
		// to move to or select.
		help = "↑/↓ navigate • enter select • " + help
	}
	return m.renderHelp(help)
}

// templateListParts returns the list of exercises to add with the texts around it.
func (m BuilderModel) templateListParts() (above string, l list.Model, help string) {
	above = m.renderSearch()
	if m.omit < omitCounts {
		above += m.wrap(&mutedStyle, fmt.Sprintf("%d exercises found", len(m.filteredTempls))) + m.gap()
	}
	return above, m.templateList, m.renderAddExerciseHelp()
}

func (m BuilderModel) renderEditSetsMode() string {
	var b strings.Builder

	if m.omit < omitTitle && m.editingIndex >= 0 && m.editingIndex < len(m.exercises) {
		ex := m.exercises[m.editingIndex]
		b.WriteString(m.wrap(&common.SubtitleStyle, output.Sanitize(ex.Template.Title)))
		b.WriteString(m.gap())
	}

	b.WriteString(m.renderInput(setsLabel, m.setsInput))
	b.WriteString(m.gap())

	b.WriteString(m.renderInput(restLabel, m.restInput))
	b.WriteString(m.gap())

	b.WriteString(m.renderInput(notesLabel, m.notesInput))
	b.WriteString(m.gap())

	if m.editErr != nil {
		b.WriteString(m.renderError())
		b.WriteString(m.gap())
	}

	b.WriteString(m.renderHelp("tab next field • enter save • esc cancel"))

	return b.String()
}

// confirmLayout is the confirm screen, cut to the height of the terminal.
type confirmLayout struct {
	above     string   // the texts above the exercises
	exercises []string // the lines of all exercises
	below     string   // the help line
	room      int      // how many lines of exercises show
	first     int      // the first line that shows
	last      int      // the furthest that first can go; 0 if all lines fit
}

// layoutConfirm works out which lines of the exercises the confirm screen shows.
// If the screen would be higher than the terminal, Bubble Tea would drop its top
// lines, so the exercises get only the lines that the other texts leave.
func (m BuilderModel) layoutConfirm() confirmLayout {
	above := m.wrap(&common.SubtitleStyle, confirmQuestion) + m.gap()
	if m.omit < omitTitle {
		above += m.wrap(&plainStyle, titleLabel+m.title) + "\n"
	}
	if m.omit < omitCounts {
		above += m.wrap(&plainStyle, fmt.Sprintf("Exercises: %d", len(m.exercises))) + m.gap()
	}
	screen := confirmLayout{
		above: above,
		below: m.renderHelp("enter confirm • esc cancel"),
	}
	for i, ex := range m.exercises {
		text := m.wrap(&plainStyle, fmt.Sprintf("  %d. %s (%d sets)", i+1, output.Sanitize(ex.Template.Title), ex.Sets))
		screen.exercises = append(screen.exercises, strings.Split(text, "\n")...)
	}

	total := len(screen.exercises)
	screen.room = total
	if m.height <= 0 {
		return screen
	}
	room := func() int {
		used := strings.Count(m.renderHeader()+screen.above, "\n")
		if m.omit < omitMarker {
			used++ // the line below the exercises, which is empty or says where more are
		}
		if m.omit < omitHelp {
			used += lipgloss.Height(screen.below)
		}
		return m.height - used
	}
	fits := room()
	if m.omit >= omitBlankLines && m.omit < omitMarker {
		fits++ // nothing takes the line of the marker if all lines show
	}
	if total <= 1 || fits >= total { // one line always shows
		return screen
	}
	screen.below = m.renderHelp("↑/↓ scroll • enter confirm • esc cancel")
	screen.room = min(total, max(1, room()))
	screen.last = total - screen.room
	screen.first = min(m.confirmScroll, screen.last)
	return screen
}

func (m BuilderModel) renderConfirmMode() string {
	screen := m.layoutConfirm()

	var more []string
	if screen.first > 0 {
		more = append(more, "↑ more")
	}
	if screen.first < screen.last {
		more = append(more, "↓ more")
	}
	marker := ""
	if len(more) > 0 && m.omit < omitMarker {
		marker = lipgloss.NewStyle().Foreground(common.MutedColor).Render("  " + strings.Join(more, " "))
	}

	shown := screen.exercises[screen.first : screen.first+screen.room]
	if marker != "" || m.omit < omitBlankLines {
		marker += "\n"
	}
	return screen.above + strings.Join(shown, "\n") + "\n" + marker + screen.below
}

// CreatedRoutine returns the created routine, if any
func (m BuilderModel) CreatedRoutine() *api.Routine {
	return m.createdRoutine
}

// errLeftDuringSave is returned by Run when the user leaves before the create
// request is answered.
var errLeftDuringSave = errors.New("stopped while saving: the routine may have been created, so check Hevy before you create it again")

// Run starts the interactive routine builder. opts are added to the program's
// options. It returns no routine and no error if the user leaves without saving,
// and errLeftDuringSave if they leave while the routine is being saved. If
// loading the exercises or saving the routine failed and no later save worked, it
// returns that error once the user leaves.
func Run(client *api.Client, opts ...tea.ProgramOption) (*api.Routine, error) {
	model := NewBuilderModel(client)
	p := common.NewProgram(model, append([]tea.ProgramOption{tea.WithAltScreen()}, opts...)...)

	finalModel, err := p.Run()
	m, ok := finalModel.(BuilderModel)
	// A signal ends the program without a key press, SIGINT with an error too.
	if ok && m.saving {
		if err != nil && !errors.Is(err, tea.ErrInterrupted) {
			return nil, fmt.Errorf("%w: %w", errLeftDuringSave, err)
		}
		return nil, errLeftDuringSave
	}
	if err != nil {
		return nil, err
	}
	if ok {
		if m.failure != nil {
			return nil, m.failure
		}
		return m.CreatedRoutine(), nil
	}

	return nil, nil
}
