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
	width        int
	height       int
}

// NewTableModel creates a new exercise table model
func NewTableModel(client *api.Client) TableModel {
	// Search input
	ti := textinput.New()
	ti.Placeholder = "Type to search exercises..."
	ti.CharLimit = 100
	ti.Width = 50
	ti.PromptStyle = common.FocusedStyle
	ti.TextStyle = common.NormalItemStyle

	// Table columns
	columns := []table.Column{
		{Title: "Title", Width: 40},
		{Title: "Primary Muscle", Width: 20},
		{Title: "Equipment", Width: 15},
		{Title: "Custom", Width: 6},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(20),
	)

	// Style the table
	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(common.MutedColor).
		BorderBottom(true).
		Bold(true).
		Foreground(common.PrimaryColor)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(common.PrimaryColor).
		Bold(true)
	t.SetStyles(s)

	return TableModel{
		client:      client,
		table:       t,
		textInput:   ti,
		loading:     true,
		searchFocus: false,
	}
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
		// At least 3, the header and one row: the table panics on a negative
		// number of rows.
		m.table.SetHeight(max(3, msg.Height-10))
		m.table.SetWidth(msg.Width - 4)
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

// minLabelledWidth is the narrowest terminal in which the search line has its
// label.
const minLabelledWidth = 20

// labelled reports whether the search line has its label. A terminal with no
// size reports 0 columns, and Bubble Tea does not cut its lines.
func (m TableModel) labelled() bool {
	return m.width <= 0 || m.width >= minLabelledWidth
}

// fitSearch gives the typed search the columns the terminal has room for, so
// that the terminal does not cut off its end. Below 20 columns the search line
// has no label, and below 5 columns no "> " either.
func (m *TableModel) fitSearch() {
	m.textInput.Prompt = "> "
	m.textInput.Width = 60
	if m.width > 0 {
		if m.width < 5 {
			m.textInput.Prompt = ""
		}
		reserved := lipgloss.Width(m.textInput.Prompt) + 1 // the cursor
		if m.labelled() {
			reserved += lipgloss.Width(searchLabel)
		}
		// At least 1: the text input panics on a negative width.
		m.textInput.Width = max(1, min(m.width-reserved, 60))
	}

	// The text input picks the part of the text to show when the cursor leaves
	// the part shown before, not when the width changes. Go to the end and back.
	position := m.textInput.Position()
	m.textInput.CursorEnd()
	m.textInput.SetCursor(position)
}

// handleLetters processes several letters that arrived as one message while the
// search box is closed: keys pressed quickly, or one held down. Each letter acts
// as its own key press, so those after "/" are typed into the search box. Pasted
// text does nothing, and neither does text that spells a key's name.
func (m TableModel) handleLetters(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.Paste || isKeyName(string(msg.Runes)) {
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

// isKeyName reports whether text is the name of a key, such as "esc" or "ctrl+c".
func isKeyName(text string) bool {
	// Bubble Tea numbers its keys from KeyF20, the lowest, to KeyBackspace.
	for t := tea.KeyF20; t <= tea.KeyBackspace; t++ {
		if t != tea.KeyRunes && text == (tea.Key{Type: t}).String() {
			return true
		}
	}
	return false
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

// updateTableRows updates the table with filtered exercises
func (m *TableModel) updateTableRows() {
	rows := make([]table.Row, len(m.filtered))
	for i, ex := range m.filtered {
		custom := "No"
		if ex.IsCustom {
			custom = "Yes"
		}
		rows[i] = table.Row{
			output.Truncate(output.Sanitize(ex.Title), 38),
			output.Sanitize(ex.PrimaryMuscleGroup),
			output.Sanitize(ex.Equipment),
			custom,
		}
	}
	m.table.SetRows(rows)
}

// View renders the model
func (m TableModel) View() string {
	var b strings.Builder

	// Title
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(common.PrimaryColor).
		MarginBottom(1)
	b.WriteString(titleStyle.Render("Exercise Templates"))
	b.WriteString("\n\n")

	// Search input
	if m.labelled() {
		label := searchLabel
		if m.searchFocus {
			label = lipgloss.NewStyle().Foreground(common.PrimaryColor).Render(label)
		}
		b.WriteString(label)
	}
	b.WriteString(m.textInput.View())
	b.WriteString("\n\n")

	// Loading or error state
	if m.loading {
		b.WriteString(lipgloss.NewStyle().Foreground(common.MutedColor).Render("Loading exercises..."))
		b.WriteString("\n")
	} else if m.err != nil {
		b.WriteString(common.ErrorStyle.Render("Error: " + output.SanitizeLines(m.err.Error())))
		b.WriteString("\n")
	} else {
		// Count
		countStyle := lipgloss.NewStyle().Foreground(common.MutedColor)
		b.WriteString(countStyle.Render(fmt.Sprintf("%d exercise(s)", len(m.filtered))))
		b.WriteString("\n\n")

		// Table
		b.WriteString(m.table.View())
	}

	// Help
	b.WriteString("\n")
	helpText := "/ search • esc clear/quit • q quit"
	if m.searchFocus {
		helpText = "type to search • enter/esc back to table • ctrl+c quit"
	} else if len(m.filtered) > 0 {
		// While loading, after a load error and without a match there is no row
		// to move to or select.
		helpText = "↑/↓ navigate • enter select • " + helpText
	}
	b.WriteString(common.HelpStyle.Render(helpText))

	return b.String()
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
	p := tea.NewProgram(model, append([]tea.ProgramOption{tea.WithAltScreen()}, opts...)...)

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

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
