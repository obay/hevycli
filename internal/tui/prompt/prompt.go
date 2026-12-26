package prompt

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/obay/hevycli/internal/output"
	"github.com/obay/hevycli/internal/tui/common"
)

// TextInput prompts the user for text input with a beautiful TUI
func TextInput(title, placeholder, help string) (string, error) {
	model := newTextInputModel(title, placeholder, help)
	p := common.NewProgram(model)

	finalModel, err := p.Run()
	if err != nil {
		return "", err
	}

	if m, ok := finalModel.(textInputModel); ok {
		if m.cancelled {
			return "", fmt.Errorf("cancelled")
		}
		return m.value, nil
	}

	return "", fmt.Errorf("unexpected model type")
}

// textInputModel is the Bubble Tea model for text input
type textInputModel struct {
	title     string
	help      string
	textInput textinput.Model
	value     string
	cancelled bool
	width     int
	height    int
}

func newTextInputModel(title, placeholder, help string) textInputModel {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.Focus()
	ti.CharLimit = 256
	ti.Width = 50
	ti.PromptStyle = common.FocusedStyle
	ti.TextStyle = common.NormalItemStyle
	ti.Cursor.Style = common.CursorStyle

	return textInputModel{
		title:     title,
		help:      help,
		textInput: ti,
	}
}

func (m textInputModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m textInputModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// The text box always has focus.
	msg = common.AsText(msg)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.cancelled = true
			return m, tea.Quit
		case "enter":
			m.value = m.textInput.Value()
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.fitTextInput()
	}

	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

// minBoxedWidth is the narrowest terminal in which the prompt draws its box.
// The box leaves 10 columns less for the typed text.
const minBoxedWidth = 20

// boxed reports whether the prompt draws its box. A terminal with no size
// reports 0 columns, and Bubble Tea does not cut its lines.
func (m textInputModel) boxed() bool {
	return m.width <= 0 || m.width >= minBoxedWidth
}

// fitTextInput gives the typed text the columns the terminal has room for.
func (m *textInputModel) fitTextInput() {
	columns := m.width
	if m.boxed() {
		columns -= 7 // border, padding, and one spare
	}
	common.FitTextInput(&m.textInput, columns, 60)
}

func (m textInputModel) View() string {
	var b strings.Builder

	// Title box
	titleBox := lipgloss.NewStyle().
		Bold(true).
		Foreground(common.PrimaryColor).
		MarginBottom(1).
		Render(m.title)

	b.WriteString(titleBox)
	b.WriteString("\n\n")

	// Input field
	b.WriteString(m.textInput.View())
	b.WriteString("\n\n")

	// Help text
	helpText := common.HelpStyle.Render(m.help + " • esc cancel")
	b.WriteString(helpText)

	if !m.boxed() {
		return b.String()
	}

	// Wrap in a box
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(common.PrimaryColor).
		Padding(1, 2).
		Render(b.String())
}

// SelectOption represents an option in a selection list
type SelectOption struct {
	ID          string
	Title       string
	Description string
}

func (o SelectOption) FilterValue() string { return o.Title }

// selectItem wraps SelectOption for the list component
type selectItem struct {
	option SelectOption
}

func (i selectItem) Title() string       { return output.Sanitize(i.option.Title) }
func (i selectItem) Description() string { return output.Sanitize(i.option.Description) }
func (i selectItem) FilterValue() string { return i.option.Title }

// listMargin is how many columns narrower than the terminal a list is. Its title
// and key help are indented after they are cut to the list's width, so without a
// margin the terminal would cut off the "…" at their end.
const listMargin = 4

// Sizes of the lists until the terminal reports its own, and in a terminal that
// has none
const (
	listWidth        = 60
	searchListHeight = 15
)

// selectHeight is that height for the select list: it grows with the number of
// options, up to 20 lines.
func selectHeight(options int) int {
	return min(options*3+4, 20)
}

// optionDelegate draws the option rows across the whole terminal. They need no
// margin, and in a very narrow terminal it would leave no room for the names.
type optionDelegate struct {
	list.DefaultDelegate
}

// Render draws one row. m is a copy, so the list itself keeps its width.
func (d optionDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	width := m.Width() + listMargin
	if m.FilterState() == list.Filtering && m.FilterValue() == "" {
		// The rows are dimmed until a filter is typed. The default delegate cuts
		// them to fit the indent of a normal row, which can be smaller.
		width -= d.Styles.DimmedTitle.GetPaddingLeft() - d.Styles.NormalTitle.GetPaddingLeft()
	}
	m.SetWidth(width)
	d.DefaultDelegate.Render(w, m, index, item)
}

// Select prompts the user to select from a list of options
func Select(title string, options []SelectOption, help string) (*SelectOption, error) {
	if len(options) == 0 {
		return nil, fmt.Errorf("no options provided")
	}

	model := newSelectModel(title, options, help)
	p := common.NewProgram(model, tea.WithAltScreen())

	finalModel, err := p.Run()
	if err != nil {
		return nil, err
	}

	if m, ok := finalModel.(selectModel); ok {
		return m.result()
	}

	return nil, fmt.Errorf("unexpected model type")
}

// result returns the selection, or an error when the picker ended without one:
// cancelled, or quit by a key the list handles itself, such as q.
func (m selectModel) result() (*SelectOption, error) {
	if m.cancelled || m.selected == nil {
		return nil, fmt.Errorf("cancelled")
	}
	return m.selected, nil
}

// selectModel is the Bubble Tea model for selection
type selectModel struct {
	title     string
	help      string
	list      list.Model
	options   []SelectOption
	selected  *SelectOption
	cancelled bool
	width     int
	height    int
}

func newSelectModel(title string, options []SelectOption, help string) selectModel {
	items := make([]list.Item, len(options))
	for i, opt := range options {
		items[i] = selectItem{option: opt}
	}

	delegate := optionDelegate{list.NewDefaultDelegate()}
	delegate.Styles.SelectedTitle = common.SelectedItemStyle
	delegate.Styles.SelectedDesc = lipgloss.NewStyle().Foreground(common.SecondaryColor)
	delegate.Styles.NormalTitle = common.NormalItemStyle
	delegate.Styles.NormalDesc = lipgloss.NewStyle().Foreground(common.MutedColor)

	l := list.New(items, delegate, listWidth, selectHeight(len(options)))
	l.Title = title
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.Styles.Title = common.TitleStyle
	l.Styles.FilterPrompt = common.FocusedStyle
	l.Styles.FilterCursor = common.CursorStyle

	return selectModel{
		title:   title,
		help:    help,
		list:    l,
		options: options,
	}
}

func (m selectModel) Init() tea.Cmd {
	return nil
}

func (m selectModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.list.FilterState() == list.Filtering {
		msg = common.AsText(msg)
	} else if key, ok := msg.(tea.KeyMsg); ok && key.Type == tea.KeyRunes && len(key.Runes) > 1 && !key.Alt {
		return m.handleLetters(key)
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Don't handle keys if filtering
		if m.list.FilterState() == list.Filtering {
			break
		}

		switch msg.String() {
		case "ctrl+c", "esc":
			m.cancelled = true
			return m, tea.Quit
		case "enter":
			if item, ok := m.list.SelectedItem().(selectItem); ok {
				m.selected = &item.option
			}
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetSize(
			common.ListRoom(msg.Width, listMargin, listWidth),
			common.ListRoom(msg.Height, 6, selectHeight(len(m.options))))
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

// handleLetters processes several letters that arrived as one message while the
// filter box is closed: keys pressed quickly, or one held down. Each letter acts
// as its own key press, and those after "/" are typed into the filter box. Pasted
// text does nothing, and neither does text that spells a key's name.
func (m selectModel) handleLetters(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.Paste || common.IsKeyName(string(msg.Runes)) {
		return m, nil
	}

	var cmds []tea.Cmd
	for i, r := range msg.Runes {
		letters := []rune{r}
		filtering := m.list.FilterState() == list.Filtering
		if filtering {
			// Typed as one text: the list filters in the background, and the matches
			// for a shorter text could arrive last and replace the right ones.
			letters = msg.Runes[i:]
		}
		model, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: letters})
		m = model.(selectModel)
		cmds = append(cmds, cmd)
		if filtering {
			break
		}
	}
	return m, tea.Batch(cmds...)
}

func (m selectModel) View() string {
	var b strings.Builder

	b.WriteString(m.list.View())
	b.WriteString("\n")
	b.WriteString(common.HelpStyle.Render(m.help + " • / filter • esc cancel"))

	return b.String()
}

// SearchSelect prompts the user to search and select from a dynamically loaded list
type SearchSelectConfig struct {
	Title       string
	Placeholder string
	Help        string
	LoadFunc    func() ([]SelectOption, error)
}

// SearchSelect prompts with search functionality and async loading
func SearchSelect(config SearchSelectConfig) (*SelectOption, error) {
	model := newSearchSelectModel(config)
	p := common.NewProgram(model, tea.WithAltScreen())

	finalModel, err := p.Run()
	if err != nil {
		return nil, err
	}

	if m, ok := finalModel.(searchSelectModel); ok {
		return m.result()
	}

	return nil, fmt.Errorf("unexpected model type")
}

// result returns the selection, or an error when the picker ended without
// one: cancelled, quit by a signal, or failed to load its options.
func (m searchSelectModel) result() (*SelectOption, error) {
	if m.loadErr != nil {
		return nil, m.loadErr
	}
	if m.cancelled || m.selected == nil {
		return nil, fmt.Errorf("cancelled")
	}
	return m.selected, nil
}

// searchSelectModel is the model for search and select
type searchSelectModel struct {
	config     SearchSelectConfig
	textInput  textinput.Model
	list       list.Model
	allOptions []SelectOption
	filtered   []SelectOption
	loading    bool
	loadErr    error
	selected   *SelectOption
	cancelled  bool
	width      int
	height     int
}

// searchWidth is the width of the search box in a terminal with room for it.
const searchWidth = 50

func newSearchSelectModel(config SearchSelectConfig) searchSelectModel {
	ti := textinput.New()
	ti.Placeholder = config.Placeholder
	ti.Focus()
	ti.CharLimit = 100
	ti.Width = searchWidth
	ti.PromptStyle = common.FocusedStyle
	ti.TextStyle = common.NormalItemStyle

	delegate := optionDelegate{list.NewDefaultDelegate()}
	delegate.Styles.SelectedTitle = common.SelectedItemStyle
	delegate.Styles.SelectedDesc = lipgloss.NewStyle().Foreground(common.SecondaryColor)

	l := list.New([]list.Item{}, delegate, listWidth, searchListHeight)
	l.Title = ""
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(false)
	// The list's own help line names keys that type into the search field here.
	l.SetShowHelp(false)

	return searchSelectModel{
		config:    config,
		textInput: ti,
		list:      l,
		loading:   true,
	}
}

type optionsLoadedMsg struct {
	options []SelectOption
}

type loadErrMsg struct {
	err error
}

func loadOptions(loadFunc func() ([]SelectOption, error)) tea.Cmd {
	return func() tea.Msg {
		options, err := loadFunc()
		if err != nil {
			return loadErrMsg{err: err}
		}
		return optionsLoadedMsg{options: options}
	}
}

func (m searchSelectModel) Init() tea.Cmd {
	return tea.Batch(
		textinput.Blink,
		loadOptions(m.config.LoadFunc),
	)
}

func (m searchSelectModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	// The search box always has focus.
	msg = common.AsText(msg)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.cancelled = true
			return m, tea.Quit
		case "enter":
			if !m.loading && len(m.filtered) > 0 {
				if item, ok := m.list.SelectedItem().(selectItem); ok {
					m.selected = &item.option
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
		m.list.SetSize(
			common.ListRoom(msg.Width, listMargin, listWidth),
			common.ListRoom(msg.Height, 12, searchListHeight))
		common.FitTextInput(&m.textInput, msg.Width, searchWidth)

	case optionsLoadedMsg:
		m.allOptions = msg.options
		m.loading = false
		// Re-apply any query typed while loading so the visible filter and
		// the selectable items agree.
		m.filterOptions()

	case loadErrMsg:
		m.loadErr = msg.err
		m.loading = false
		return m, tea.Quit
	}

	// Update text input
	var tiCmd tea.Cmd
	prevValue := m.textInput.Value()
	m.textInput, tiCmd = m.textInput.Update(msg)
	cmds = append(cmds, tiCmd)

	// Filter if search changed
	if m.textInput.Value() != prevValue {
		m.filterOptions()
	}

	return m, tea.Batch(cmds...)
}

// filterOptions filters the options based on search input and selects the first
// match: the old position may lie past the end of the new list
func (m *searchSelectModel) filterOptions() {
	query := strings.ToLower(m.textInput.Value())
	if query == "" {
		m.filtered = m.allOptions
	} else {
		m.filtered = nil
		for _, opt := range m.allOptions {
			if strings.Contains(strings.ToLower(opt.Title), query) ||
				strings.Contains(strings.ToLower(opt.Description), query) {
				m.filtered = append(m.filtered, opt)
			}
		}
	}
	m.updateList()
	m.list.ResetSelected()
}

func (m *searchSelectModel) updateList() {
	items := make([]list.Item, len(m.filtered))
	for i, opt := range m.filtered {
		items[i] = selectItem{option: opt}
	}
	m.list.SetItems(items)
}

func (m searchSelectModel) View() string {
	var b strings.Builder

	// Title
	b.WriteString(common.TitleStyle.Render(m.config.Title))
	b.WriteString("\n\n")

	// Search input
	b.WriteString(m.textInput.View())
	b.WriteString("\n\n")

	// Loading or error state
	if m.loading {
		b.WriteString(lipgloss.NewStyle().Foreground(common.MutedColor).Render("Loading..."))
		b.WriteString("\n")
	} else if m.loadErr != nil {
		b.WriteString(common.ErrorStyle.Render("Error: " + output.SanitizeLines(m.loadErr.Error())))
		b.WriteString("\n")
	} else {
		// Results count
		b.WriteString(lipgloss.NewStyle().Foreground(common.MutedColor).Render(
			fmt.Sprintf("%d item(s) found", len(m.filtered))))
		b.WriteString("\n\n")

		// List
		b.WriteString(m.list.View())
	}

	// Help
	b.WriteString("\n")
	helpText := "esc cancel"
	if len(m.filtered) > 0 {
		// While loading, after a load error and without a match there is no row
		// to move to or select.
		helpText = "↑/↓ navigate • enter select • " + helpText
	}
	b.WriteString(common.HelpStyle.Render(m.config.Help + " • " + helpText))

	return b.String()
}
