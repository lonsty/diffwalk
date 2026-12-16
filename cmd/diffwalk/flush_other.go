//go:build !linux && !darwin && !dragonfly && !freebsd && !netbsd && !openbsd

package main

func flushFD(int) {}
