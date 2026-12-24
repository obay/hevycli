package cmdutil

import "fmt"

// inputError is a mistake in what the user passed: an argument, a flag, a
// value or an input file. Its message is that of the error it wraps.
type inputError struct{ error }

// Code returns the error code that JSON output shows.
func (inputError) Code() string { return "INVALID_INPUT" }

func (e inputError) Unwrap() error { return e.error }

// InvalidInput marks err as a mistake in what the user passed.
func InvalidInput(err error) error { return inputError{err} }

// InvalidInputf is fmt.Errorf for a mistake in what the user passed.
func InvalidInputf(format string, args ...any) error {
	return InvalidInput(fmt.Errorf(format, args...))
}
