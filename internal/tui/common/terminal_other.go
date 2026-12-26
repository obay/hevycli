//go:build !unix

package common

import "os"

// openTerminal returns nil: Bubble Tea then opens the terminal itself. The colour
// query is not sent on Windows, so there is no reply to leave out.
func openTerminal() *os.File { return nil }
