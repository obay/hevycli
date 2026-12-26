//go:build unix

package common

import (
	"errors"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// openTerminal opens the terminal the process runs in, or returns nil without one.
func openTerminal() *os.File {
	f, err := os.Open("/dev/tty")
	if err != nil {
		return nil
	}
	return f
}

// inputWithin reports whether f has input to read before wait is over. It uses
// select because poll does not work on /dev/tty on macOS.
func inputWithin(f *os.File, wait time.Duration) bool {
	fd := int(f.Fd())
	if fd >= unix.FD_SETSIZE {
		return false
	}
	deadline := time.Now().Add(wait)
	for {
		timeout := unix.NsecToTimeval(max(0, time.Until(deadline)).Nanoseconds())
		var fds unix.FdSet
		fds.Set(fd)
		n, err := unix.Select(fd+1, &fds, nil, nil, &timeout)
		if !errors.Is(err, unix.EINTR) {
			return err == nil && n > 0
		}
	}
}
