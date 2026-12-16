//go:build linux

package main

import "golang.org/x/sys/unix"

// flushFD discards bytes already queued in a terminal's input buffer.
func flushFD(fd int) {
	_ = unix.IoctlSetInt(fd, unix.TCFLSH, unix.TCIFLUSH)
}
