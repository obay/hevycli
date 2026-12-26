//go:build unix

package common

import "os"

// openTerminal opens the terminal the process runs in, or returns nil without one.
func openTerminal() *os.File {
	f, err := os.Open("/dev/tty")
	if err != nil {
		return nil
	}
	return f
}
