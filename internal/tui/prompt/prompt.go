package prompt

import (
	"fmt"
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
	layout    textLayout
	width     int
	height    int
}

// textLayout says which parts of the text prompt show. The typed text always does.
type textLayout struct {
	gaps    bool // the empty lines between the parts
	padding bool // the empty lines inside the box, at its top and bottom
	box     bool
	help    bool
	title   bool
}

// textLayouts are the layouts from the highest to the lowest. Each leaves out one
// more part, those that matter least first.
var textLayouts = []textLayout{
	{gaps: true, padding: true, box: true, help: true, title: true},
	{padding: true, box: true, help: true, title: true},
	{box: true, help: true, title: true},
	{help: true, title: true},
	{title: true},
	{},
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
		layout:    textLayouts[0],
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
		m.fitTerminal()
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
	return m.layout.box && (m.width <= 0 || m.width >= minBoxedWidth)
}

// fitTerminal picks the highest layout that fits in the terminal: Bubble Tea
// drops the top lines of a screen that is higher. The height of a layout is
// measured, because the help wraps in a narrow terminal. A terminal with no size
// reports 0 rows, and gets every part.
func (m *textInputModel) fitTerminal() {
	for _, layout := range textLayouts {
		m.layout = layout
		m.fitTextInput()
		if m.height <= 0 || lipgloss.Height(m.View()) <= m.height {
			break
		}
	}
}

// textBoxStyle is the box around the text prompt.
var textBoxStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(common.PrimaryColor).
	Padding(1, 2)

// room is how many columns the terminal has for the prompt's own lines, inside the
// box where there is one. A terminal with no size reports 0 columns, and so does room.
func (m textInputModel) room() int {
	if m.width > 0 && m.boxed() {
		return m.width - textBoxStyle.GetHorizontalFrameSize()
	}
	return m.width
}

// fitTextInput gives the typed text the columns the terminal has room for.
func (m *textInputModel) fitTextInput() {
	columns := m.room()
	if m.boxed() {
		columns-- // one spare
	}
	common.FitTextInput(&m.textInput, columns, 60)
}

func (m textInputModel) View() string {
	var parts []string
	if m.layout.title {
		title := lipgloss.NewStyle().Bold(true).Foreground(common.PrimaryColor)
		parts = append(parts, title.Render(common.CutLine(m.title, m.room())))
	}
	parts = append(parts, m.textInput.View())
	if m.layout.help {
		help := common.HelpStyle.UnsetMarginTop()
		parts = append(parts, help.Render(common.JoinHelp([]string{m.help, "esc cancel"}, m.room())))
	}

	separator := "\n"
	if m.layout.gaps {
		separator = "\n\n\n"
	}
	view := strings.Join(parts, separator)

	if !m.boxed() {
		return view
	}
	box := textBoxStyle
	if !m.layout.padding {
		box = box.PaddingTop(0).PaddingBottom(0)
	}
	return box.Render(view)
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

// Sizes of the lists until the terminal reports its own, and in a terminal that
// has none
const (
	listWidth        = 60
	searchListHeight = 15
)

// selectHeight is that height for the select list: it has room for all options,
// up to 5. With more, the prompt would not fit a terminal of 24 rows.
func selectHeight(options int) int {
	const (
		optionLines = 3 // name, description and a blank line
		otherLines  = 6 // title, page dots and key help, with their blank lines
	)
	return min(options, 5)*optionLines + otherLines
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
	layout    selectLayout
	width     int
	height    int
}

// selectLayout says which parts of the select screen show. One option always does,
// and so does the filter box while it is open: it takes the place of the title.
type selectLayout struct {
	titleGap bool // the empty lines below the title
	helpGaps bool // the empty line above each help
	keyHelp  bool // the list's own key help
	pages    bool // the list's page marker
	details  bool // the description below each option
	help     bool
	title    bool
}

// selectLayouts are the layouts from the highest to the lowest. Each leaves out
// one more part, those that matter least first.
var selectLayouts = []selectLayout{
	{titleGap: true, helpGaps: true, keyHelp: true, pages: true, details: true, help: true, title: true},
	{helpGaps: true, keyHelp: true, pages: true, details: true, help: true, title: true},
	{keyHelp: true, pages: true, details: true, help: true, title: true},
	{pages: true, details: true, help: true, title: true},
	{details: true, help: true, title: true},
	{help: true, title: true},
	{title: true},
	{},
}

// selectDelegate draws the options of the select list.
func selectDelegate(layout selectLayout) common.WideDelegate {
	delegate := common.WideDelegate{DefaultDelegate: list.NewDefaultDelegate()}
	delegate.Styles.SelectedTitle = common.SelectedItemStyle
	delegate.Styles.SelectedDesc = lipgloss.NewStyle().Foreground(common.SecondaryColor)
	delegate.Styles.NormalTitle = common.NormalItemStyle
	delegate.Styles.NormalDesc = lipgloss.NewStyle().Foreground(common.MutedColor)
	delegate.ShowDescription = layout.details
	return delegate
}

// fitTerminal picks the highest layout that fits in the terminal: Bubble Tea
// drops the top lines of a screen that is higher. The height of a layout is
// measured, because it changes when the filter box or the full key help opens. A
// terminal with no size reports 0 rows, and gets every part.
func (m *selectModel) fitTerminal() {
	for _, layout := range selectLayouts {
		m.setLayout(layout)
		if m.height <= 0 || lipgloss.Height(m.View()) <= m.height {
			break
		}
	}
}

func (m *selectModel) setLayout(layout selectLayout) {
	m.layout = layout

	defaults := list.DefaultStyles()
	m.list.Styles.Title = common.TitleStyle
	m.list.Styles.TitleBar = defaults.TitleBar
	if !layout.titleGap {
		m.list.Styles.Title = common.TitleStyle.UnsetMarginBottom()
		m.list.Styles.TitleBar = defaults.TitleBar.PaddingBottom(0)
	}
	m.list.Styles.HelpStyle = defaults.HelpStyle
	if !layout.helpGaps {
		m.list.Styles.HelpStyle = defaults.HelpStyle.PaddingTop(0)
	}

	m.list.SetShowTitle(layout.title)
	// Without a title, a closed filter box would leave an empty line.
	m.list.SetShowFilter(layout.title || m.list.FilterState() == list.Filtering)
	m.list.SetShowHelp(layout.keyHelp)
	m.list.SetShowPagination(layout.pages)
	m.list.SetDelegate(selectDelegate(layout))
	m.list.SetSize(
		common.ListRoom(m.width, common.ListMargin, listWidth),
		common.ListRoom(m.height, m.helpLines(), selectHeight(len(m.options))))
}

func newSelectModel(title string, options []SelectOption, help string) selectModel {
	items := make([]list.Item, len(options))
	for i, opt := range options {
		items[i] = selectItem{option: opt}
	}

	l := list.New(items, selectDelegate(selectLayouts[0]), listWidth, selectHeight(len(options)))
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
		layout:  selectLayouts[0],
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
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	m.fitTerminal()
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
	if !m.layout.help {
		return m.list.View()
	}
	return m.list.View() + "\n" + m.helpBar()
}

// helpBar is the prompt's own help, below the list, in lines that fit the terminal.
func (m selectModel) helpBar() string {
	style := common.HelpStyle
	if !m.layout.helpGaps {
		style = style.UnsetMarginTop()
	}
	return style.Render(common.JoinHelp([]string{m.help, "/ filter", "esc cancel"}, m.width))
}

// helpLines is how many lines of the screen the layout gives to that help.
func (m selectModel) helpLines() int {
	if !m.layout.help {
		return 0
	}
	return lipgloss.Height(m.helpBar())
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
	layout     searchLayout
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

	l := list.New([]list.Item{}, searchDelegate(searchLayouts[0]), listWidth, searchListHeight)
	// The prompt draws its own title and number of options above the list.
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	// The list's own help line names keys that type into the search field here.
	l.SetShowHelp(false)

	return searchSelectModel{
		config:    config,
		textInput: ti,
		list:      l,
		loading:   true,
		layout:    searchLayouts[0],
	}
}

// searchDelegate draws the options of the search list.
func searchDelegate(layout searchLayout) common.WideDelegate {
	delegate := common.WideDelegate{DefaultDelegate: list.NewDefaultDelegate()}
	delegate.Styles.SelectedTitle = common.SelectedItemStyle
	delegate.Styles.SelectedDesc = lipgloss.NewStyle().Foreground(common.SecondaryColor)
	delegate.ShowDescription = layout.details
	if !layout.gaps {
		delegate.SetSpacing(0)
	}
	return delegate
}

// searchLayout says which parts of the search-and-select screen show. The search
// box and one option always do.
type searchLayout struct {
	gaps    bool // the empty lines, and the list's page marker
	count   bool // the number of options found
	title   bool
	details bool // the description below each option
	help    bool
}

// searchLayouts are the layouts from the highest to the lowest. Each leaves out
// one more part, those that matter least first.
var searchLayouts = []searchLayout{
	{gaps: true, count: true, title: true, details: true, help: true},
	{count: true, title: true, details: true, help: true},
	{title: true, details: true, help: true},
	{details: true, help: true},
	{help: true},
	{},
}

// searchErrorLayouts are the layouts of the screen with a load error, from the
// highest to the lowest. It has no list and no number of options.
var searchErrorLayouts = []searchLayout{
	{gaps: true, title: true, help: true},
	{title: true, help: true},
	{help: true},
}

// Around is how many lines the screen has besides the list or the load error,
// with a help of helpLines lines.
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

// minList is how many lines the list has with one option.
func (l searchLayout) minList() int {
	lines := 1
	if l.details {
		lines++
	}
	if l.gaps {
		lines++ // the page marker
	}
	return lines
}

// fitTerminal picks the highest layout that fits in the terminal and gives the
// list the lines that it leaves: Bubble Tea drops the top lines of a screen that
// is higher. A terminal with no size reports 0 rows, and gets every part.
func (m *searchSelectModel) fitTerminal() {
	helpLines := lipgloss.Height(m.helpBar(true))

	m.layout = searchLayouts[0]
	if m.height > 0 {
		for _, layout := range searchLayouts {
			m.layout = layout
			if layout.Around(helpLines)+layout.minList() <= m.height {
				break
			}
		}
	}

	m.list.SetShowPagination(m.layout.gaps)
	m.list.SetDelegate(searchDelegate(m.layout))
	m.list.SetSize(
		common.ListRoom(m.width, common.ListMargin, listWidth),
		max(m.layout.minList(), common.ListRoom(m.height, m.layout.Around(helpLines), searchListHeight)))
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
		m.fitTerminal()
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

// helpBar returns the help in lines that fit the terminal. withRows says whether
// it offers the keys that need an option in the list.
func (m searchSelectModel) helpBar(withRows bool) string {
	parts := []string{m.config.Help}
	if withRows {
		parts = append(parts, "↑/↓ navigate", "enter select")
	}
	return common.JoinHelp(append(parts, "esc cancel"), m.width)
}

func (m searchSelectModel) View() string {
	var loadError string
	if m.loadErr != nil {
		m.layout, loadError = common.FitLoadError(m.loadErr, searchErrorLayouts, lipgloss.Height(m.helpBar(false)), m.width, m.height)
	}

	gap := ""
	if m.layout.gaps {
		gap = "\n"
	}
	muted := lipgloss.NewStyle().Foreground(common.MutedColor)

	var b strings.Builder

	// Title
	if m.layout.title {
		b.WriteString(common.TitleStyle.UnsetMarginBottom().Render(common.CutLine(m.config.Title, m.width)))
		b.WriteString("\n" + gap + gap)
	}

	// Search input
	b.WriteString(m.textInput.View())
	b.WriteString("\n" + gap)

	// Loading or error state
	if m.loading {
		b.WriteString(muted.Render(common.CutLine("Loading...", m.width)))
		b.WriteString(gap)
	} else if m.loadErr != nil {
		b.WriteString(common.ErrorStyle.Render(loadError))
		b.WriteString(gap)
	} else {
		// Results count
		if m.layout.count {
			count := fmt.Sprintf("%d item(s) found", len(m.filtered))
			b.WriteString(muted.Render(common.CutLine(count, m.width)))
			b.WriteString("\n" + gap)
		}

		// List
		b.WriteString(m.list.View())
	}

	// Help
	if m.layout.help {
		// While loading, after a load error and without a match there is no row to
		// move to or select.
		b.WriteString("\n" + gap)
		b.WriteString(muted.Render(m.helpBar(len(m.filtered) > 0)))
	}

	return b.String()
}
