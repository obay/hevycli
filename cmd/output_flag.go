package cmd

import (
	"errors"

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
