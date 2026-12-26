//go:build !unix

package common

import (
	"os"
	"time"
)

// The colour query is not sent on Windows, so there is no reply to leave out: Bubble
// Tea opens the terminal itself, and no key has to wait for the rest of a reply.

func openTerminal() *os.File { return nil }

func inputWithin(*os.File, time.Duration) bool { return false }
