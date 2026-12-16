//go:build darwin || dragonfly || freebsd || netbsd || openbsd

package main

import "golang.org/x/sys/unix"

// flushFD discards bytes already queued in a terminal's input buffer. On BSD
// and macOS TIOCFLUSH takes a pointer to a flags int; FREAD (1) flushes the
// input queue.
func flushFD(fd int) {
	_ = unix.IoctlSetPointerInt(fd, unix.TIOCFLUSH, 1)
}
