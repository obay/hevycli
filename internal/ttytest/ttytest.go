//go:build darwin || linux

// Package ttytest runs a screen on a real terminal device in a test, with the
// input path a user has. A test that passes tea.WithInput does not cover it.
package ttytest

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// ColourReply is what a terminal sends when it is asked for its background colour.
// Its colour has the letters a and d in it, which are shortcuts on some screens.
const ColourReply = "\x1b]11;rgb:1a1a/1d1d/2d2d\x1b\\"

// Step is one thing the user does: type Keys once the screen shows Wait. Only
// output written after the step before it counts. Rest, if set, is typed on its own
// after Pause.
type Step struct {
	Wait, Keys string
	Pause      time.Duration
	Rest       string
}

// Run makes a new terminal standard input and output, calls screen, and does steps
// while it runs. If screen has not returned after 10 seconds, the test fails and
// Ctrl+C is typed to end it; a screen that no longer reads keys gets SIGTERM. Where a sandbox forbids terminals the test is skipped,
// but never in CI.
func Run(t *testing.T, screen func(), steps ...Step) {
	t.Helper()
	keyboard, device := open(t)

	stdin, stdout := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = device, device
	defer func() { os.Stdin, os.Stdout = stdin, stdout }()

	// Bubble Tea ends the screen on SIGTERM. A test cannot stop its own goroutine.
	kill := func() { _ = syscall.Kill(os.Getpid(), syscall.SIGTERM) }
	defer typeSteps(t, keyboard, steps, kill)()
	screen()
}

// childEnv is set in the process that RunWithoutStdin starts.
const childEnv = "HEVYCLI_TTYTEST_CHILD"

// RunWithoutStdin is Run for a command whose standard input is not a terminal, such
// as hevycli in a pipe. Only a new process can have its own terminal then, so it runs
// the calling test again in one, where it calls screen and prints what screen returns.
// The first process does steps and returns that text; the new one never returns.
func RunWithoutStdin(t *testing.T, screen func() string, steps ...Step) string {
	t.Helper()
	if os.Getenv(childEnv) != "" {
		fmt.Fprint(os.Stderr, screen())
		os.Exit(0)
	}
	keyboard, device := open(t)

	var result strings.Builder
	cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$")
	// Bubble Tea asks for the colour when it is loaded, but not in this terminal type.
	cmd.Env = append(os.Environ(), childEnv+"=1", "TERM=screen")
	cmd.Stdout, cmd.Stderr = device, &result
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 1}
	if err := cmd.Start(); err != nil {
		t.Fatalf("start a new process: %v", err)
	}
	defer typeSteps(t, keyboard, steps, func() { _ = cmd.Process.Kill() })()
	if err := cmd.Wait(); err != nil {
		t.Fatalf("run the screen in a new process: %v\n%s", err, result.String())
	}
	return result.String()
}

// RunCommand runs cmd in a new terminal, which is its standard input, output and
// error, and types nothing. It returns what cmd printed, with "\n" line ends. If cmd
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

// typeSteps does steps on the terminal in the background. The caller calls stop once
// the screen has returned. If that takes too long, Ctrl+C is typed, then kill is called.
func typeSteps(t *testing.T, keyboard *os.File, steps []Step, kill func()) (stop func()) {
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
				if steps[0].Rest != "" {
					time.Sleep(steps[0].Pause)
					_, _ = keyboard.WriteString(steps[0].Rest)
				}
				steps = steps[1:]
				shown.Reset()
			}
		}
	}()

	stuck := time.AfterFunc(10*time.Second, func() {
		t.Error("the screen did not end after the last key; typing Ctrl+C")
		_, _ = keyboard.WriteString("\x03")
	})
	frozen := time.AfterFunc(12*time.Second, func() {
		t.Error("Ctrl+C did not end the screen; killing it")
		kill()
	})
	return func() { stuck.Stop(); frozen.Stop() }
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
