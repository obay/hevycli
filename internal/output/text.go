package output

import (
	"strings"
	"unicode"

	"github.com/rivo/uniseg"
)

const ellipsis = "..."

// Truncate shortens s to at most width terminal columns, ending in "..." when
// something was cut. It cuts between whole visible characters, so an emoji or
// accented letter made of several code points is kept or dropped as one.
// width must be at least the three columns "..." takes.
func Truncate(s string, width int) string {
	if uniseg.StringWidth(s) <= width {
		return s
	}
	used, end := len(ellipsis), 0
	g := uniseg.NewGraphemes(s)
	for g.Next() {
		used += g.Width()
		if used > width {
			break
		}
		_, end = g.Positions()
	}
	return s[:end] + ellipsis
}

// PadRight adds spaces to s until it is width terminal columns wide. fmt's
// %-*s counts code points, which misaligns emoji and separate accent marks.
func PadRight(s string, width int) string {
	return s + strings.Repeat(" ", max(0, width-uniseg.StringWidth(s)))
}

// Sanitize replaces control characters with spaces, so stored text such as an
// exercise title cannot inject terminal escape sequences into human output.
func Sanitize(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}
