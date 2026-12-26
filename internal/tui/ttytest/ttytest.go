//go:build darwin || linux

// Package ttytest runs a screen on a real terminal device in a test, with the
// input path a user has. A test that passes tea.WithInput does not cover it.
package ttytest

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// ColourReply is what a terminal sends when it is asked for its background colour.
// Its colour has the letters a and d in it, which are shortcuts on some screens.
const ColourReply = "\x1b]11;rgb:1a1a/1d1d/2d2d\x1b\\"

// Step is one thing the user does: type Keys once the screen shows Wait. Only
// output written after the step before it counts.
type Step struct{ Wait, Keys string }

// Run makes a new terminal standard input and output, calls screen, and does steps
// while it runs. If screen has not returned after 10 seconds, the test fails and
// Ctrl+C is typed to end it. Where a sandbox forbids terminals the test is skipped,
// but never in CI.
func Run(t *testing.T, screen func(), steps ...Step) {
	t.Helper()
	keyboard, device := open(t)

	stdin, stdout := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = device, device
	defer func() { os.Stdin, os.Stdout = stdin, stdout }()

	go func() {
		var shown strings.Builder
		buf := make([]byte, 4096)
		for {
			n, err := keyboard.Read(buf)
			if err != nil {
				return
			}
			shown.Write(buf[:n])
			if len(steps) > 0 && strings.Contains(shown.String(), steps[0].Wait) {
				_, _ = keyboard.WriteString(steps[0].Keys)
				steps = steps[1:]
				shown.Reset()
			}
		}
	}()

	stuck := time.AfterFunc(10*time.Second, func() {
		t.Error("the screen did not end after the last key; typing Ctrl+C")
		_, _ = keyboard.WriteString("\x03")
	})
	defer stuck.Stop()
	screen()
}

// open returns both ends of a new pseudo-terminal of 100 columns and 40 rows.
func open(t *testing.T) (keyboard, device *os.File) {
	t.Helper()
	fd, err := unix.Open("/dev/ptmx", unix.O_RDWR|unix.O_NOCTTY|unix.O_CLOEXEC, 0)
	if errors.Is(err, os.ErrPermission) && os.Getenv("CI") == "" {
		t.Skipf("a sandbox does not let this test open a terminal: %v", err)
	}
	if err != nil {
		t.Fatalf("open /dev/ptmx: %v", err)
	}
	keyboard = os.NewFile(uintptr(fd), "/dev/ptmx")
	t.Cleanup(func() { _ = keyboard.Close() })

	name, err := deviceName(fd)
	if err != nil {
		t.Fatalf("find the terminal device: %v", err)
	}
	device, err = os.OpenFile(name, os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatalf("open the terminal device: %v", err)
	}
	t.Cleanup(func() { _ = device.Close() })

	if err := unix.IoctlSetWinsize(int(device.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Row: 40, Col: 100}); err != nil {
		t.Fatalf("set the terminal size: %v", err)
	}
	return keyboard, device
}
