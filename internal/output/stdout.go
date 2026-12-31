package output

import (
	"fmt"
	"os"
)

// Stdout is standard output. Everything a command prints goes there, through Printf and
// Println or directly, because it remembers a failed write: see WriteError.
var Stdout = &stdout{}

type stdout struct{ err error }

// Write writes to os.Stdout until a write fails, and then no more: what follows a gap
// would look like a whole result.
func (s *stdout) Write(p []byte) (int, error) {
	if s.err != nil {
		return 0, s.err
	}
	n, err := os.Stdout.Write(p)
	s.err = err
	return n, err
}

// Printf is fmt.Printf to Stdout.
func Printf(format string, args ...any) { _, _ = fmt.Fprintf(Stdout, format, args...) }

// Println is fmt.Println to Stdout.
func Println(args ...any) { _, _ = fmt.Fprintln(Stdout, args...) }

// WriteError returns an error if something could not be written to Stdout.
func WriteError() error {
	if Stdout.err == nil {
		return nil
	}
	return fmt.Errorf("the output could not be written: %w", Stdout.err)
}
