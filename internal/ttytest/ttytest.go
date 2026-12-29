//go:build darwin || linux

// Package ttytest runs a command on a real terminal device in a test.
package ttytest

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// RunCommand runs cmd in a new terminal, which is its standard input, output and
// error, and types nothing. Where a sandbox forbids terminals the test is
// skipped, but never in CI. It returns what cmd printed, with "\n" line ends. If cmd
// has not ended by itself after limit, the test fails and cmd is killed.
func RunCommand(t *testing.T, cmd *exec.Cmd, limit time.Duration) string {
	t.Helper()
	keyboard, device := open(t)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = device, device, device
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := cmd.Start(); err != nil {
		t.Fatalf("start the command: %v", err)
	}

	var shown strings.Builder
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = io.Copy(&shown, keyboard) // ends with an error on Linux when device closes
	}()
	stuck := time.AfterFunc(limit, func() {
		t.Errorf("the command did not end by itself within %v", limit)
		_ = cmd.Process.Kill()
	})
	_ = cmd.Wait() // the caller reads the exit code from cmd.ProcessState
	stuck.Stop()
	_ = device.Close()
	<-done
	return strings.ReplaceAll(shown.String(), "\r\n", "\n")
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
