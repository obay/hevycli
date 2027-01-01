package output

import (
	"fmt"
	"strings"
)

// PlainFormatter formats output as plain pipe-delimited text
type PlainFormatter struct {
	opts      Options
	separator string
}

// NewPlainFormatter creates a new plain text formatter
func NewPlainFormatter(opts Options) *PlainFormatter {
	return &PlainFormatter{
		opts:      opts,
		separator: "|",
	}
}

// Format converts data to plain text format, one line per row: control
// characters in a cell, line breaks included, are replaced.
func (f *PlainFormatter) Format(data interface{}) (string, error) {
	// Check if data implements TableData interface
	td, ok := data.(TableData)
	if !ok {
		// For non-table data, just return string representation
		return fmt.Sprintf("%v", data), nil
	}

	var lines []string
	for _, row := range sanitizeRows(td.Rows()) {
		lines = append(lines, strings.Join(row, f.separator))
	}
	return strings.Join(lines, "\n"), nil
}

// FormatError formats an error as plain text, which has no help: its lines stay as they are
func (f *PlainFormatter) FormatError(err error, _ ...string) string {
	return fmt.Sprintf("error: %s", SanitizeLines(err.Error()))
}
