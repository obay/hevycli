package cmdutil

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/config"
	"github.com/obay/hevycli/internal/output"
)

// Printer prints the result of a command in the format that was asked for. Every command
// gets its own from NewPrinter, and prints like this:
//
//	if printer.Structured() {
//		return printer.Print(result)
//	}
//	// the view for people, or plain
type Printer struct {
	Format output.FormatType
	// Formatter lays out tables, for the view for people and for plain.
	Formatter output.Formatter
}

// NewPrinter returns a Printer for the format of --output or, without it, of cfg.
func NewPrinter(cmd *cobra.Command, cfg *config.Config) Printer {
	format := output.FormatType(cfg.Display.OutputFormat)
	if cmd.Flags().Changed("output") {
		value, _ := cmd.Flags().GetString("output")
		format = output.FormatType(value)
	}
	return Printer{
		Format: format,
		Formatter: output.NewFormatter(output.Options{
			Format:  format,
			NoColor: !cfg.Display.Color,
			Writer:  os.Stdout,
		}),
	}
}

// Structured reports whether the whole result is printed as one value, as JSON.
func (p Printer) Structured() bool { return p.Format.Structured() }

// Print prints a result as JSON.
func (p Printer) Print(result any) error {
	text, err := p.Formatter.Format(result)
	if err != nil {
		return err
	}
	fmt.Println(text)
	return nil
}
