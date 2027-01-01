package output

import (
	"io"
	"os"

	"github.com/obay/hevycli/internal/toon"
)

// Formatter defines the interface for output formatting
type Formatter interface {
	// Format converts data to the appropriate output format
	Format(data interface{}) (string, error)

	// FormatError formats an error for output, with the next commands to run
	FormatError(err error, help ...string) string
}

// FormatType represents the output format type
type FormatType string

const (
	FormatJSON  FormatType = "json"
	FormatTable FormatType = "table"
	FormatPlain FormatType = "plain"
	FormatAXI   FormatType = "axi" // TOON, for agents; refused unless toon.On
)

// Known reports whether f is a format that hevycli can print.
func (f FormatType) Known() bool {
	switch f {
	case FormatJSON, FormatTable, FormatPlain:
		return true
	}
	return f == FormatAXI && toon.On
}

// Structured reports whether f prints a result or an error as one value, for programs,
// and not as text for people.
func (f FormatType) Structured() bool {
	return f.Known() && (f == FormatJSON || f == FormatAXI)
}

// Options holds formatting options
type Options struct {
	Format  FormatType
	NoColor bool
	// Padded keeps the space around the cells of a table when NoColor is set.
	Padded  bool
	Quiet   bool
	Verbose bool
}

// TableData defines the interface for data that can be rendered as a table
type TableData interface {
	Headers() []string
	Rows() [][]string
}

// NewFormatter creates a formatter based on options
func NewFormatter(opts Options) Formatter {
	if !opts.Format.Known() {
		return NewTableFormatter(opts)
	}
	switch opts.Format {
	case FormatAXI:
		return AXIFormatter{}
	case FormatJSON:
		return NewJSONFormatter(opts)
	case FormatPlain:
		return NewPlainFormatter(opts)
	default:
		return NewTableFormatter(opts)
	}
}

// PrintError outputs the formatted error to stderr, or to stdout in axi: an agent reads
// one stream and finds the result or the error there. If stdout cannot be written, the
// error is on stderr in axi too. help are the next commands to run.
func PrintError(f Formatter, err error, help ...string) {
	text := f.FormatError(err, help...) + "\n"
	if _, ok := f.(AXIFormatter); ok {
		if _, failed := io.WriteString(Stdout, text); failed == nil {
			return
		}
	}
	_, _ = io.WriteString(os.Stderr, text)
}
