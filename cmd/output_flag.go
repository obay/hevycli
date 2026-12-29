package cmd

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/output"
)

// outputFlag is the value of --output. It accepts only the formats hevycli
// can print, so any other value fails while the flags are parsed, before a
// command runs.
type outputFlag string

func (f *outputFlag) Set(value string) error {
	switch output.FormatType(value) {
	case output.FormatJSON, output.FormatTable, output.FormatPlain:
		*f = outputFlag(value)
		return nil
	default:
		return errors.New("must be json, table or plain")
	}
}

func (f *outputFlag) String() string { return string(*f) }

// Type is "string" because commands read the flag with GetString.
func (f *outputFlag) Type() string { return "string" }

// hideOutputValueInUsage makes the flag list of root and every command below
// it show --output as if it had no value. For a flag type it does not know,
// pflag decides from the current value, not the default, whether to print the
// default, so once --output was set its line ended in: (default "").
func hideOutputValueInUsage(root *cobra.Command) {
	usage := root.UsageFunc()
	root.SetUsageFunc(func(cmd *cobra.Command) error {
		value := outputFmt
		outputFmt = ""
		defer func() { outputFmt = value }()
		return usage(cmd)
	})
}

func unusedToProveThatLintBlocks() {}
