package ttytest

import (
	"unsafe"

	"golang.org/x/sys/unix"
)

// deviceName unlocks the terminal device that belongs to fd and returns its path.
func deviceName(fd int) (string, error) {
	if err := unix.IoctlSetInt(fd, unix.TIOCPTYGRANT, 0); err != nil {
		return "", err
	}
	if err := unix.IoctlSetInt(fd, unix.TIOCPTYUNLK, 0); err != nil {
		return "", err
	}
	var name [128]byte // the size that TIOCPTYGNAME fills
	//nolint:staticcheck // x/sys/unix has no wrapper that returns this name
	if _, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), unix.TIOCPTYGNAME, uintptr(unsafe.Pointer(&name[0]))); errno != 0 {
		return "", errno
	}
	return unix.ByteSliceToString(name[:]), nil
}
