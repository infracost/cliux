// Package tty reads terminal facts for the packages that draw.
package tty

import (
	"math"
	"os"

	"golang.org/x/term"
)

// IsTerminal reports whether f is a terminal. /dev/null is not.
func IsTerminal(f *os.File) bool {
	fd := f.Fd()
	return fd <= math.MaxInt && term.IsTerminal(int(fd))
}

// Size is stderr's width and height; 80×24 when unknown.
func Size() (int, int) {
	fd := os.Stderr.Fd()
	if fd > math.MaxInt {
		return 80, 24
	}
	w, h, err := term.GetSize(int(fd))
	if err != nil || w <= 0 || h <= 0 {
		return 80, 24
	}
	return w, h
}
