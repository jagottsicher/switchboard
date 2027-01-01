//go:build darwin || freebsd || netbsd || openbsd || dragonfly

package paneview

import "golang.org/x/sys/unix"

// discard drops the output that nobody has read from the terminal fd yet. Without that, a process
// that ends waits on macOS until somebody has.
func discard(fd uintptr) {
	const write = 2 // FWRITE of sys/fcntl.h
	_ = unix.IoctlSetPointerInt(int(fd), unix.TIOCFLUSH, write)
}
