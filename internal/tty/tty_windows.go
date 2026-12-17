//go:build windows

package tty

import "os"

// CanOpen reports whether the console opens. A char-device stdin is not
// enough: agent harnesses pass one with no console.
func CanOpen() bool {
	in, err := os.OpenFile("CONIN$", os.O_RDWR, 0)
	if err != nil {
		return false
	}
	_ = in.Close()
	out, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if err != nil {
		return false
	}
	_ = out.Close()
	return true
}
