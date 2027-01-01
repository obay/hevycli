package output

import (
	"fmt"

	"github.com/obay/hevycli/internal/toon"
)

// AXIFormatter formats output for agents, as TOON. It makes the TOON from the JSON, so
// both have the same fields, in the same order.
type AXIFormatter struct{}

// Format converts data to TOON.
func (AXIFormatter) Format(data interface{}) (string, error) {
	text, err := marshal(data)
	if err != nil {
		return "", err
	}
	if text, err = toon.FromJSON(text); err != nil {
		return "", &NotTOONError{err}
	}
	return string(text), nil
}

// FormatError formats an error with the fields that it has in JSON. They are texts, and
// every text fits TOON.
func (f AXIFormatter) FormatError(err error, help ...string) string {
	text, _ := f.Format(WithHelp{newErrorResponse(err), help})
	return text
}

// NotTOONError says that a result holds something that TOON would change.
type NotTOONError struct{ Reason error }

func (e *NotTOONError) Error() string {
	return fmt.Sprintf("the result cannot be printed with -o axi: %v; use -o json", e.Reason)
}

func (e *NotTOONError) Unwrap() error { return e.Reason }
