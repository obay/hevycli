package exercise

import (
	"fmt"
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

// ExerciseItem represents an exercise in the list
type ExerciseItem struct {
	exercise api.ExerciseTemplate
}

func (i ExerciseItem) Title() string { return output.Sanitize(i.exercise.Title) }
func (i ExerciseItem) Description() string {
	return output.Sanitize(i.exercise.PrimaryMuscleGroup + " • " + i.exercise.Equipment)
}
func (i ExerciseItem) FilterValue() string { return i.exercise.Title }

// SearchModel is the interactive exercise search model
type SearchModel struct {
	client    *api.Client
	textInput textinput.Model
	list      list.Model
	exercises []api.ExerciseTemplate
	filtered  []api.ExerciseTemplate
	loading   bool
	err       error
	selected  *api.ExerciseTemplate
	quitting  bool
	escHelp   string // what esc does, for the help line
	layout    searchLayout
	width     int
	height    int
}

// searchWidth is the width of the search box in a terminal with room for it.
const searchWidth = 40

// The size of the list before the terminal's size is known, and in a terminal
// that has none.
const (
	listWidth  = 60
	listHeight = 15
)

// NewSearchModel creates a new exercise search model
func NewSearchModel(client *api.Client) SearchModel {
	ti := textinput.New()
	ti.Placeholder = "Search exercises..."
	ti.Focus()
	ti.CharLimit = 50
	ti.Width = searchWidth
	ti.PromptStyle = common.FocusedStyle
	ti.TextStyle = common.NormalItemStyle

	l := list.New([]list.Item{}, exerciseDelegate(searchLayouts[0]), listWidth, listHeight)
	l.Title = "Exercise Templates"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(false)
	// The list's own help line names keys that type into the search field here.
	l.SetShowHelp(false)
	l.Styles.Title = common.TitleStyle

	return SearchModel{
		client:    client,
		textInput: ti,
		list:      l,
		loading:   true,
		escHelp:   "quit",
		layout:    searchLayouts[0],
	}
}

// exerciseDelegate draws the exercises of the list.
func exerciseDelegate(layout searchLayout) common.WideDelegate {
	delegate := common.WideDelegate{DefaultDelegate: list.NewDefaultDelegate()}
	delegate.Styles.SelectedTitle = common.SelectedItemStyle
	delegate.Styles.SelectedDesc = lipgloss.NewStyle().Foreground(common.SecondaryColor)
	delegate.ShowDescription = layout.details
	if !layout.gaps {
		delegate.SetSpacing(0)
	}
	return delegate
}

// searchLayout says which parts of the screen show. The search box and one
// exercise always do.
type searchLayout struct {
	listHeader bool // the list's own title and number of items
	gaps       bool // the empty lines, and the list's page marker
	count      bool // the number of exercises found
	title      bool
	details    bool // the muscle group and equipment below each exercise
	help       bool
}

// searchLayouts are the layouts from the highest to the lowest. Each leaves out
// one more part, those that matter least first.
var searchLayouts = []searchLayout{
	{listHeader: true, gaps: true, count: true, title: true, details: true, help: true},
	{gaps: true, count: true, title: true, details: true, help: true},
	{count: true, title: true, details: true, help: true},
	{title: true, details: true, help: true},
	{details: true, help: true},
	{help: true},
	{},
}

// Around is how many lines the screen has besides the list, with a help bar of
// helpLines lines.
func (l searchLayout) Around(helpLines int) int {
	lines := 1 // the search box
	if l.title {
		lines++
	}
	if l.count {
		lines++
	}
	if l.help {
		lines += helpLines
	}
	if l.gaps {
		lines += 5 // two below the title, one each below the box and the count and above the help
	}
	return lines
}

// minList is how many lines the list has with one exercise.
func (l searchLayout) minList() int {
	lines := 1
	if l.details {
		lines++
	}
	if l.gaps {
		lines++ // the page marker
	}
	if l.listHeader {
		lines += 5 // the title and the number of items, with the empty lines below them
	}
	return lines
}

// fitTerminal picks the highest layout that fits in the terminal and gives the
// list the lines that it leaves: Bubble Tea drops the top lines of a screen that
// is higher. A terminal with no size reports 0 columns and rows, and gets every
// part and the list in its initial size.
func (m *SearchModel) fitTerminal() {
	helpLines := lipgloss.Height(common.JoinHelp(m.helpKeys(true), m.width))

	m.layout = searchLayouts[0]
	if m.height > 0 {
		for _, layout := range searchLayouts {
			m.layout = layout
			if layout.Around(helpLines)+layout.minList() <= m.height {
				break
			}
		}
	}

	m.list.SetShowTitle(m.layout.listHeader)
	m.list.SetShowStatusBar(m.layout.listHeader)
	m.list.SetShowPagination(m.layout.gaps)
	m.list.SetDelegate(exerciseDelegate(m.layout))
	m.list.SetSize(
		common.ListRoom(m.width, common.ListMargin, listWidth),
		max(m.layout.minList(), common.ListRoom(m.height, m.layout.Around(helpLines), listHeight)))
	m.markCutListLines()
}

// markCutListLines makes the list end its number of items and its "No items" lines
// in "…" where the terminal is too narrow for them: the list itself does not fit
// them to its width.
func (m *SearchModel) markCutListLines() {
	defaults := list.DefaultStyles()
	indent := defaults.StatusBar.GetPaddingLeft()
	if m.width > 0 {
		indent = min(indent, m.width-1) // leave a column for the "…"
	}
	width := m.width
	room := width - indent // 0 or less only in a terminal with no size
	m.list.Styles.StatusBar = defaults.StatusBar.PaddingLeft(indent).
		Transform(func(line string) string { return common.CutLine(line, room) })
	m.list.Styles.NoItems = defaults.NoItems.
		Transform(func(line string) string { return common.CutLine(line, width) })
}

// errorLayouts are the layouts of the screen with a load error, from the highest
// to the lowest. It has no list and no number of exercises.
var errorLayouts = []searchLayout{
	{gaps: true, title: true, help: true},
	{title: true, help: true},
	{help: true},
}

// fitError returns the highest layout that fits in the terminal with the load
// error, and the lines of the error that fit.
func (m SearchModel) fitError() (searchLayout, string) {
	helpLines := lipgloss.Height(common.JoinHelp(m.helpKeys(false), m.width))
	return common.FitLoadError(m.err, errorLayouts, helpLines, m.width, m.height)
}

// NewPickerModel creates a search over exercises that are already loaded, to run
// inside another model. escHelp says what esc does there. The outer model passes
// messages on until Done, and must not run the command that comes with it: that
// command quits the program.
func NewPickerModel(exercises []api.ExerciseTemplate, escHelp string) SearchModel {
	m := NewSearchModel(nil)
	m.exercises = exercises
	m.loading = false
	m.escHelp = escHelp
	m.filterExercises()
	return m
}

// Messages
type exercisesLoadedMsg struct {
	exercises []api.ExerciseTemplate
}

type errMsg struct {
	err error
}

// loadExercises fetches every exercise from the API
func loadExercises(client *api.Client) tea.Cmd {
	return func() tea.Msg {
		exercises, err := cmdutil.FetchAllExercises(client)
		if err != nil {
			return errMsg{err: fmt.Errorf("failed to fetch exercises: %w", err)}
		}
		return exercisesLoadedMsg{exercises: exercises}
	}
}

// Init initializes the model
func (m SearchModel) Init() tea.Cmd {
	return tea.Batch(
		textinput.Blink,
		loadExercises(m.client),
	)
}

// Update handles messages
func (m SearchModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	// The search box always has focus.
	msg = common.AsText(msg)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit

		case "enter":
			if !m.loading && len(m.filtered) > 0 {
				selected := m.list.SelectedItem()
				if item, ok := selected.(ExerciseItem); ok {
					m.selected = &item.exercise
					m.quitting = true
					return m, tea.Quit
				}
			}

		case "up", "down":
			var cmd tea.Cmd
			m.list, cmd = m.list.Update(msg)
			cmds = append(cmds, cmd)
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.fitTerminal()
		common.FitTextInput(&m.textInput, msg.Width, searchWidth)

	case exercisesLoadedMsg:
		m.exercises = msg.exercises
		m.loading = false
		// Apply any text typed while loading, so the list matches the search box.
		m.filterExercises()

	case errMsg:
		m.err = msg.err
		m.loading = false
	}

	// Update text input
	var tiCmd tea.Cmd
	prevValue := m.textInput.Value()
	m.textInput, tiCmd = m.textInput.Update(msg)
	cmds = append(cmds, tiCmd)

	// Filter if search changed
	if m.textInput.Value() != prevValue {
		m.filterExercises()
	}

	return m, tea.Batch(cmds...)
}

// filterExercises filters the exercise list based on search input and selects
// the first match: the old position may lie past the end of the new list
func (m *SearchModel) filterExercises() {
	query := strings.ToLower(m.textInput.Value())
	if query == "" {
		m.filtered = m.exercises
	} else {
		m.filtered = nil
		for _, ex := range m.exercises {
			if strings.Contains(strings.ToLower(ex.Title), query) ||
				strings.Contains(strings.ToLower(ex.PrimaryMuscleGroup), query) ||
				strings.Contains(strings.ToLower(ex.Equipment), query) {
				m.filtered = append(m.filtered, ex)
			}
		}
	}
	m.updateList()
	m.list.ResetSelected()
}

// updateList updates the list items
func (m *SearchModel) updateList() {
	items := make([]list.Item, len(m.filtered))
	for i, ex := range m.filtered {
		items[i] = ExerciseItem{exercise: ex}
	}
	m.list.SetItems(items)
}

// View renders the model
func (m SearchModel) View() string {
	if m.quitting {
		if m.selected != nil {
			return common.SuccessStyle.Render(fmt.Sprintf("Selected: %s\n", output.Sanitize(m.selected.Title)))
		}
		return ""
	}

	var loadError string
	if m.err != nil {
		m.layout, loadError = m.fitError()
	}

	gap := ""
	if m.layout.gaps {
		gap = "\n"
	}
	muted := lipgloss.NewStyle().Foreground(common.MutedColor)

	var b strings.Builder

	// Title
	if m.layout.title {
		b.WriteString(common.TitleStyle.UnsetMarginBottom().Render(common.CutLine("Exercise Search", m.width)))
		b.WriteString("\n" + gap + gap)
	}

	// Search input
	b.WriteString(m.textInput.View())
	b.WriteString("\n" + gap)

	// Loading or error state
	if m.loading {
		b.WriteString(muted.Render(common.CutLine("Loading exercises...", m.width)))
		b.WriteString(gap)
	} else if m.err != nil {
		b.WriteString(common.ErrorStyle.Render(loadError))
		b.WriteString(gap)
	} else {
		// Results count
		if m.layout.count {
			count := fmt.Sprintf("%d exercises found", len(m.filtered))
			b.WriteString(muted.Render(common.CutLine(count, m.width)))
			b.WriteString("\n" + gap)
		}

		// List
		b.WriteString(m.list.View())
	}

	// Help
	if m.layout.help {
		b.WriteString("\n" + gap)
		// While loading, after a load error and without a match there is no row to
		// move to or select.
		b.WriteString(muted.Render(common.JoinHelp(m.helpKeys(len(m.filtered) > 0), m.width)))
	}

	return b.String()
}

// helpKeys returns the keys of the help bar, those that act on a row only withRows.
func (m SearchModel) helpKeys(withRows bool) []string {
	keys := []string{"esc " + m.escHelp}
	if withRows {
		keys = append([]string{"↑/↓ navigate", "enter select"}, keys...)
	}
	return keys
}

// Selected returns the selected exercise, if any
func (m SearchModel) Selected() *api.ExerciseTemplate {
	return m.selected
}

// Done returns true once the user selected an exercise or left the search.
func (m SearchModel) Done() bool {
	return m.quitting
}

// Run starts the interactive exercise search. opts are added to the program's
// options. If the exercises could not be loaded, it returns that error once the
// user leaves.
func Run(client *api.Client, opts ...tea.ProgramOption) (*api.ExerciseTemplate, error) {
	model := NewSearchModel(client)
	p := common.NewProgram(model, append([]tea.ProgramOption{tea.WithAltScreen()}, opts...)...)

	finalModel, err := p.Run()
	if err != nil {
		return nil, err
	}

	if m, ok := finalModel.(SearchModel); ok {
		if m.err != nil {
			return nil, m.err
		}
		return m.Selected(), nil
	}

	return nil, nil
}
