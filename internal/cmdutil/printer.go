package cmdutil

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/config"
	"github.com/obay/hevycli/internal/output"
	"github.com/obay/hevycli/internal/toon"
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
	Color  bool
	Config *config.Config
	// Verbose is --verbose. In the view for people it shows times in full.
	Verbose bool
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
	color := useColor(cmd, cfg)
	verbose, _ := cmd.Flags().GetBool("verbose")
	return Printer{
		Format:  format,
		Color:   color,
		Config:  cfg,
		Verbose: verbose,
		Formatter: output.NewFormatter(output.Options{
			Format:  format,
			NoColor: !color,
			// The setting has always printed narrower tables, which a script may read.
			Padded: cfg.Display.Color,
		}),
	}
}

// useColor reports whether to print in colour: not with --no-color, HEVYCLI_NO_COLOR or
// NO_COLOR, and otherwise as cfg says. --no-color=false turns on what cfg turns off.
func useColor(cmd *cobra.Command, cfg *config.Config) bool {
	if os.Getenv("HEVYCLI_NO_COLOR") != "" || os.Getenv("NO_COLOR") != "" {
		return false
	}
	if cmd.Flags().Changed("no-color") {
		noColor, _ := cmd.Flags().GetBool("no-color")
		return !noColor
	}
	return cfg.Display.Color
}

// Structured reports whether the whole result is printed as one value, as JSON or axi.
func (p Printer) Structured() bool { return p.Format.Structured() }

// Print prints a result as JSON or axi. Its fields and names are those of its JSON.
func (p Printer) Print(result any) error {
	return p.print(result, "")
}

// PrintRecord prints a workout or routine that a user may edit and send back. In axi it
// ends with the end mark that a TOON file needs.
func (p Printer) PrintRecord(kind string, record any) error {
	if p.Format == output.FormatAXI {
		return p.print(record, "\n"+toon.EndMark(kind))
	}
	return p.print(record, "")
}

// PrintSaved prints the record that Hevy has just saved. If the record does not fit the
// format, the error says that it is saved: whoever sends it again has it twice.
func (p Printer) PrintSaved(kind, id string, record any) error {
	err := p.Print(record)
	if failed := p.Saved(kind, id); failed != nil {
		return failed
	}
	var notTOON *output.NotTOONError
	if errors.As(err, &notTOON) {
		return fmt.Errorf("the %s was saved in Hevy, do not send it again. It cannot be printed with -o axi: %w. To read it, run: hevycli %s get %s -o json",
			kind, notTOON.Reason, kind, id)
	}
	return err
}

// Saved returns an error if the output could not be written after Hevy saved a record.
func (p Printer) Saved(kind, id string) error {
	if err := output.WriteError(); err != nil {
		return fmt.Errorf("the %s was saved in Hevy, do not send it again. %w. To read it, run: hevycli %s get %s", kind, err, kind, id)
	}
	return nil
}

func (p Printer) print(value any, end string) error {
	text, err := p.Formatter.Format(value)
	if err != nil {
		return err
	}
	output.Println(text + end)
	return output.WriteError()
}
