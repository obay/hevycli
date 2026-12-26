package common

import (
	"io"

	"github.com/charmbracelet/bubbles/list"
)

// ListMargin is how many columns narrower than the terminal a list with a
// WideDelegate is. Its title, page dots and key help are indented after they are
// fitted to the list's width, so without a margin the terminal would cut off their
// end: the "…" of a cut text, or the dot of the last page.
const ListMargin = 4

// WideDelegate draws the rows of a list across the whole terminal. They need no
// margin, and in a very narrow terminal it would leave no room for the names.
type WideDelegate struct {
	list.DefaultDelegate
}

// Render draws one row. m is a copy, so the list itself keeps its width.
func (d WideDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	width := m.Width() + ListMargin
	if m.FilterState() == list.Filtering && m.FilterValue() == "" {
		// The rows are dimmed until a filter is typed. The default delegate cuts
		// them to fit the indent of a normal row, which can be smaller.
		width -= d.Styles.DimmedTitle.GetPaddingLeft() - d.Styles.NormalTitle.GetPaddingLeft()
	}
	m.SetWidth(width)
	d.DefaultDelegate.Render(w, m, index, item)
}

// ListRoom is how many columns or rows a list gets in a terminal that has size of
// them, with around of them used by other parts of the screen. A terminal with no
// size reports 0, and Bubble Tea does not cut its screen: there the list gets its
// initial size. With 0 columns or fewer a list draws no rows.
func ListRoom(size, around, initial int) int {
	if size <= 0 {
		return initial
	}
	return size - around
}
