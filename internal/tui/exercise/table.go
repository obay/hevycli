package exercise

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
	"github.com/obay/hevycli/internal/tui/common"
)

// TableResult represents the result of the table interaction
type TableResult struct {
	Selected  *api.ExerciseTemplate
	Cancelled bool
}

// TableModel is the interactive exercise table model
type TableModel struct {
	client       *api.Client
	table        table.Model
	textInput    textinput.Model
	allExercises []api.ExerciseTemplate
	filtered     []api.ExerciseTemplate
	loading      bool
	err          error
	quitting     bool
	selected     *api.ExerciseTemplate
	searchFocus  bool
	layout       tableLayout
	width        int
	height       int
}

// The size of the table before the terminal's size is known, and in a terminal
// that has none.
const (
	tableWidth = 0  // no limit: the rows are as wide as the columns
	tableRows  = 19 // without the headings
)

// NewTableModel creates a new exercise table model
func NewTableModel(client *api.Client) TableModel {
	// Search input
	ti := textinput.New()
	ti.Placeholder = "Type to search exercises..."
	ti.CharLimit = 100
	ti.Width = 50
	ti.PromptStyle = common.FocusedStyle
	ti.TextStyle = common.NormalItemStyle

	columns, indent := fitColumns(tableWidth)
	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
	)
	t.SetStyles(tableStyles(indent))
	t.SetWidth(tableWidth)
	t.SetHeight(headingLines + tableRows) // after the styles, which set the height of the headings

	return TableModel{
		client:      client,
		table:       t,
		textInput:   ti,
		loading:     true,
		searchFocus: false,
		layout:      tableLayouts[0],
	}
}

// tableStyles are the styles of the table, whose cells have indent empty columns
// on each side.
func tableStyles(indent int) table.Styles {
	s := table.DefaultStyles()
	s.Cell = s.Cell.Padding(0, indent)
	s.Header = s.Header.
		Padding(0, indent).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(common.MutedColor).
		BorderBottom(true).
		Bold(true).
		Foreground(common.PrimaryColor)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(common.PrimaryColor).
		Bold(true)
	return s
}

// The widths of the name column: in a terminal with room for it, and the least it
// keeps before another column is left out.
const (
	nameWidth    = 40
	minNameWidth = 20
)

// maxName is the width of the longest name that is shown whole.
const maxName = 38

// fitColumns returns the columns of the table in a terminal of this width, and how
// many empty columns are on each side of a cell. The name gives up its spare room
// first. Then whole columns are left out from the right, with width 0, which the
// table does not draw. The name alone needs no indent. A terminal with no size
// reports 0 columns, and gets every column at its full width.
func fitColumns(width int) (columns []table.Column, indent int) {
	columns = []table.Column{
		{Title: "Title", Width: nameWidth},
		{Title: "Primary Muscle", Width: 20},
		{Title: "Equipment", Width: 15},
		{Title: "Custom", Width: 6},
	}
	indent = 1
	if width <= 0 {
		return columns, indent
	}

	for last := len(columns) - 1; last > 0; last-- {
		room := width - 2*indent
		for _, column := range columns[1 : last+1] {
			room -= column.Width + 2*indent
		}
		if room >= minNameWidth {
			columns[0].Width = min(room, nameWidth)
			return columns, indent
		}
		columns[last].Width = 0
	}
	columns[0].Width = min(width, nameWidth)
	return columns, 0
}

// tableLayout says which parts of the screen show. The search box and one
// exercise always do.
type tableLayout struct {
	gaps     bool // the empty lines
	count    bool // the number of exercises found
	headings bool // the names of the columns, with the line below them
	title    bool
	help     bool
}

// tableLayouts are the layouts from the highest to the lowest. Each leaves out
// one more part, those that matter least first.
var tableLayouts = []tableLayout{
	{gaps: true, count: true, headings: true, title: true, help: true},
	{count: true, headings: true, title: true, help: true},
	{headings: true, title: true, help: true},
	{title: true, help: true},
	{help: true},
	{},
}

// headingLines is how many lines the names of the columns take, with the line
// below them.
const headingLines = 2

// Around is how many lines the screen has besides the exercises, with a help bar
// of helpLines lines.
func (l tableLayout) Around(helpLines int) int {
	lines := 1 // the search box
	if l.title {
		lines++
	}
	if l.count {
		lines++
	}
	if l.headings {
		lines += headingLines
	}
	if l.help {
		lines += helpLines
	}
	if l.gaps {
		lines += 5 // two below the title, one each below the box and the count and above the help
	}
	return lines
}

// fitTerminal picks the highest layout that fits in the terminal and gives the
// exercises the lines that it leaves: Bubble Tea drops the top lines of a screen
// that is higher. A terminal with no size reports 0 columns and rows, and gets
// every part and the table in its initial size.
func (m *TableModel) fitTerminal() {
	helpLines := max(
		lipgloss.Height(common.JoinHelp(tableRowKeys, m.width)),
		lipgloss.Height(common.JoinHelp(tableSearchKeys, m.width)),
	)

	m.layout = tableLayouts[0]
	if m.height > 0 {
		for _, layout := range tableLayouts {
			m.layout = layout
			if layout.Around(helpLines) < m.height {
				break
			}
		}
	}

	columns, indent := fitColumns(m.width)
	m.table.SetStyles(tableStyles(indent))
	m.table.SetColumns(columns)
	m.updateTableRows()
	m.table.SetWidth(common.ListRoom(m.width, 0, tableWidth))
	// At least one exercise: the table panics on a negative number of rows. Its
	// height includes the headings, also where View leaves them out.
	m.table.SetHeight(headingLines + max(1, common.ListRoom(m.height, m.layout.Around(helpLines), tableRows)))

	// The table does not scroll to the chosen exercise when its height changes,
	// only when the cursor moves.
	if cursor := m.table.Cursor(); cursor > 0 {
		m.table.GotoTop()
		m.table.MoveDown(cursor)
	}
}

// tableErrorLayouts are the layouts of the screen with a load error, from the
// highest to the lowest. It has no exercises and no number of them.
var tableErrorLayouts = []tableLayout{
	{gaps: true, title: true, help: true},
	{title: true, help: true},
	{help: true},
}

// fitError returns the highest layout that fits in the terminal with the load
// error, and the lines of the error that fit. It is the same with the search box
// open and closed.
func (m TableModel) fitError() (tableLayout, string) {
	helpLines := max(
		lipgloss.Height(common.JoinHelp(tableKeys, m.width)),
		lipgloss.Height(common.JoinHelp(tableSearchKeys, m.width)),
	)
	return common.FitLoadError(m.err, tableErrorLayouts, helpLines, m.width, m.height)
}

// tableExercisesLoadedMsg is sent when exercises are loaded
type tableExercisesLoadedMsg struct {
	exercises []api.ExerciseTemplate
}

// tableLoadErrorMsg is sent when loading fails
type tableLoadErrorMsg struct {
	err error
}

// tableLoadExercises fetches all exercises from the API
func tableLoadExercises(client *api.Client) tea.Cmd {
	return func() tea.Msg {
		exercises, err := cmdutil.FetchAllExercises(client)
		if err != nil {
			return tableLoadErrorMsg{err: fmt.Errorf("failed to fetch exercises: %w", err)}
		}
		return tableExercisesLoadedMsg{exercises: exercises}
	}
}

// Init initializes the model
func (m TableModel) Init() tea.Cmd {
	return tableLoadExercises(m.client)
}

// Update handles messages
func (m TableModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	if m.searchFocus {
		msg = common.AsText(msg)
	} else if key, ok := msg.(tea.KeyMsg); ok && key.Type == tea.KeyRunes && len(key.Runes) > 1 && !key.Alt {
		return m.handleLetters(key)
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		// By type, not by name: the typed text "ctrl+c" has the same name as the key.
		if msg.Type == tea.KeyCtrlC {
			m.quitting = true
			return m, tea.Quit
		}

		if m.searchFocus {
			switch msg.String() {
			case "esc":
				m.searchFocus = false
				m.textInput.Blur()
				return m, nil
			case "enter":
				m.searchFocus = false
				m.textInput.Blur()
				return m, nil
			default:
				var cmd tea.Cmd
				prevValue := m.textInput.Value()
				m.textInput, cmd = m.textInput.Update(msg)
				if m.textInput.Value() != prevValue {
					m.filterExercises()
				}
				return m, cmd
			}
		}

		switch msg.String() {
		case "q":
			m.quitting = true
			return m, tea.Quit
		case "esc":
			if m.textInput.Value() != "" {
				m.textInput.SetValue("")
				m.filterExercises()
			} else {
				m.quitting = true
				return m, tea.Quit
			}
		case "/":
			m.searchFocus = true
			m.textInput.Focus()
			return m, textinput.Blink
		case "enter":
			if !m.loading && len(m.filtered) > 0 {
				idx := m.table.Cursor()
				if idx >= 0 && idx < len(m.filtered) {
					m.selected = &m.filtered[idx]
					return m, tea.Quit
				}
			}
		}

		// Pass navigation keys to table
		var cmd tea.Cmd
		m.table, cmd = m.table.Update(msg)
		cmds = append(cmds, cmd)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.fitTerminal()
		m.fitSearch()

	case tableExercisesLoadedMsg:
		m.allExercises = msg.exercises
		m.loading = false
		// Apply any text typed while loading, so the list matches the search box.
		m.filterExercises()

	case tableLoadErrorMsg:
		m.err = msg.err
		m.loading = false
	}

	return m, tea.Batch(cmds...)
}

// searchLabel is what the search line starts with where there is room for it.
const searchLabel = "Search: "

// tableSearchWidth is the width of the search box in a terminal with room for it.
const tableSearchWidth = 60

// minLabelledWidth is the narrowest terminal in which the search line has its
// label.
const minLabelledWidth = 20

// labelled reports whether the search line has its label. A terminal with no
// size reports 0 columns, and Bubble Tea does not cut its lines.
func (m TableModel) labelled() bool {
	return m.width <= 0 || m.width >= minLabelledWidth
}

// fitSearch gives the typed search the columns that the terminal and the label
// leave.
func (m *TableModel) fitSearch() {
	columns := m.width
	if columns > 0 && m.labelled() {
		columns -= lipgloss.Width(searchLabel)
	}
	common.FitTextInput(&m.textInput, columns, tableSearchWidth)
}

// handleLetters processes several letters that arrived as one message while the
// search box is closed: keys pressed quickly, or one held down. Each letter acts
// as its own key press, so those after "/" are typed into the search box. Pasted
// text does nothing, and neither does text that spells a key's name.
func (m TableModel) handleLetters(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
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

// filterExercises filters exercises based on search input and puts the cursor on
// the first match. A key pressed while the table had no rows left it on none.
func (m *TableModel) filterExercises() {
	query := strings.ToLower(m.textInput.Value())
	if query == "" {
		m.filtered = m.allExercises
	} else {
		m.filtered = nil
		for _, ex := range m.allExercises {
			if strings.Contains(strings.ToLower(ex.Title), query) ||
				strings.Contains(strings.ToLower(ex.PrimaryMuscleGroup), query) ||
				strings.Contains(strings.ToLower(ex.Equipment), query) {
				m.filtered = append(m.filtered, ex)
			}
		}
	}
	m.updateTableRows()
	// GotoTop, not SetCursor(0): SetCursor leaves the table scrolled down, with the
	// first match off screen.
	m.table.GotoTop()
}

// updateTableRows updates the table with filtered exercises, their names cut to
// the name column
func (m *TableModel) updateTableRows() {
	room := m.table.Columns()[0].Width
	rows := make([]table.Row, len(m.filtered))
	for i, ex := range m.filtered {
		custom := "No"
		if ex.IsCustom {
			custom = "Yes"
		}
		name := output.Sanitize(ex.Title)
		if room < maxName {
			name = common.CutLine(name, room)
		} else {
			name = output.Truncate(name, maxName)
		}
		rows[i] = table.Row{
			name,
			output.Sanitize(ex.PrimaryMuscleGroup),
			output.Sanitize(ex.Equipment),
			custom,
		}
	}
	m.table.SetRows(rows)
}

// The keys of the help bar: without rows, with rows and in the search box.
var (
	tableKeys       = []string{"/ search", "esc clear/quit", "q quit"}
	tableRowKeys    = append([]string{"↑/↓ navigate", "enter select"}, tableKeys...)
	tableSearchKeys = []string{"type to search", "enter/esc back to table", "ctrl+c quit"}
)

// View renders the model
func (m TableModel) View() string {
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
		b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(common.PrimaryColor).Render(common.CutLine("Exercise Templates", m.width)))
		b.WriteString("\n" + gap + gap)
	}

	// Search input
	if m.labelled() {
		label := searchLabel
		if m.searchFocus {
			label = lipgloss.NewStyle().Foreground(common.PrimaryColor).Render(label)
		}
		b.WriteString(label)
	}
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
		// Count
		if m.layout.count {
			count := fmt.Sprintf("%d exercise(s)", len(m.filtered))
			b.WriteString(muted.Render(common.CutLine(count, m.width)))
			b.WriteString("\n" + gap)
		}

		// Table
		rows := m.table.View()
		if !m.layout.headings {
			rows = strings.SplitN(rows, "\n", headingLines+1)[headingLines]
		}
		b.WriteString(rows)
	}

	// Help
	if m.layout.help {
		b.WriteString("\n" + gap)
		b.WriteString(muted.Render(common.JoinHelp(m.helpKeys(), m.width)))
	}

	return b.String()
}

// helpKeys returns the keys of the help bar.
func (m TableModel) helpKeys() []string {
	if m.searchFocus {
		return tableSearchKeys
	}
	if len(m.filtered) == 0 {
		// While loading, after a load error and without a match there is no row
		// to move to or select.
		return tableKeys
	}
	return tableRowKeys
}

// GetResult returns the table result
func (m TableModel) GetResult() TableResult {
	return TableResult{
		Selected:  m.selected,
		Cancelled: m.quitting || m.selected == nil,
	}
}

// RunTable runs the interactive table and returns the result. opts are added to
// the program's options. If the exercises could not be loaded, it returns that
// error once the user leaves.
func RunTable(client *api.Client, opts ...tea.ProgramOption) (TableResult, error) {
	model := NewTableModel(client)
	p := common.NewProgram(model, append([]tea.ProgramOption{tea.WithAltScreen()}, opts...)...)

	finalModel, err := p.Run()
	if err != nil {
		return TableResult{Cancelled: true}, err
	}

	if m, ok := finalModel.(TableModel); ok {
		if m.err != nil {
			return TableResult{Cancelled: true}, m.err
		}
		return m.GetResult(), nil
	}

	return TableResult{Cancelled: true}, nil
}
