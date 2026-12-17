//go:build !windows

package tty

import "os"

// CanOpen reports whether the controlling terminal opens.
func CanOpen() bool {
	f, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return false
	}
	_ = f.Close()
	return true
}
