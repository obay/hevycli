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

	// FormatError formats an error for output
	FormatError(err error) string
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
	Writer  io.Writer
}

// TableData defines the interface for data that can be rendered as a table
type TableData interface {
	Headers() []string
	Rows() [][]string
}

// NewFormatter creates a formatter based on options
func NewFormatter(opts Options) Formatter {
	if opts.Writer == nil {
		opts.Writer = os.Stdout
	}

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

// Print outputs the formatted data to the writer
func Print(f Formatter, data interface{}, w io.Writer) error {
	output, err := f.Format(data)
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, output+"\n")
	return err
}

// PrintError outputs the formatted error to stderr, or to stdout in axi: an agent reads
// one stream and finds the result or the error there.
func PrintError(f Formatter, err error) {
	w := os.Stderr
	if _, ok := f.(AXIFormatter); ok {
		w = os.Stdout
	}
	_, _ = io.WriteString(w, f.FormatError(err)+"\n")
}
