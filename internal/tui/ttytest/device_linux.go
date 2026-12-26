package ttytest

import (
	"fmt"

	"golang.org/x/sys/unix"
)

// deviceName unlocks the terminal device that belongs to fd and returns its path.
func deviceName(fd int) (string, error) {
	if err := unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0); err != nil {
		return "", err
	}
	n, err := unix.IoctlGetInt(fd, unix.TIOCGPTN)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("/dev/pts/%d", n), nil
}
