package paneview

import "golang.org/x/sys/unix"

// discard drops the output that nobody has read from the terminal fd yet.
func discard(fd uintptr) { _ = unix.IoctlSetInt(int(fd), unix.TCFLSH, unix.TCOFLUSH) }
