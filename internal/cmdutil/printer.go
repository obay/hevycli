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
	// quiet is --quiet: it leaves out the next commands.
	quiet bool
	cmd   *cobra.Command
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
	quiet, _ := cmd.Flags().GetBool("quiet")
	return Printer{
		Format:  format,
		Color:   color,
		Config:  cfg,
		Verbose: verbose,
		quiet:   quiet,
		cmd:     cmd,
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

// PrintWithNext prints a result as JSON or axi that ends with the next commands to run.
func (p Printer) PrintWithNext(result any, steps []string) error {
	if p.quiet {
		steps = nil
	}
	return p.Print(output.WithHelp{Result: result, Help: steps})
}

// Next ends the view for people with the next commands to run.
func (p Printer) Next(steps []string) {
	if p.Human() && !p.quiet {
		output.Printf("%s", output.NextSteps(steps))
	}
}

// NextAfterList is Next for a list. Scripts read the rows of a list line by line, so its
// view changes only once, when axi is switched on.
func (p Printer) NextAfterList(steps []string) {
	if toon.On {
		p.Next(steps)
	}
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
// format, the error says that it is saved: whoever sends it again has it twice. steps are
// the next commands to run.
func (p Printer) PrintSaved(kind, id string, record any, steps ...string) error {
	err := p.PrintWithNext(record, steps)
	if failed := p.Saved(kind, id); failed != nil {
		return failed
	}
	var notTOON *output.NotTOONError
	if errors.As(err, &notTOON) {
		_ = p.cmd.Flags().Set("output", string(output.FormatJSON)) // for the next command
		return WithNext(fmt.Errorf("the %s was saved in Hevy, do not send it again. It cannot be printed with -o axi: %w. To read it, run: hevycli %s get %s -o json",
			kind, notTOON.Reason, kind, id), Step(p.cmd, kind+" get", []string{Quote(id)}))
	}
	return err
}

// Saved returns an error if the output could not be written after Hevy saved a record.
func (p Printer) Saved(kind, id string) error {
	if err := output.WriteError(); err != nil {
		return WithNext(fmt.Errorf("the %s was saved in Hevy, do not send it again. Only %w. To read it, run: hevycli %s get %s", kind, err, kind, id),
			Step(p.cmd, kind+" get", []string{Quote(id)}))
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
