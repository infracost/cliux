// Package term answers two questions: is a person at a terminal, and how
// wide is it.
package term

import (
	"os"

	"github.com/infracost/cliux/internal/tty"
)

// Interactive reports whether stdin and stderr are terminals and the
// controlling terminal opens. Prompts need all three.
func Interactive() bool {
	return tty.IsTerminal(os.Stdin) && tty.IsTerminal(os.Stderr) && tty.CanOpen()
}

// HasTerminal reports whether a person is at a terminal even though stdin is
// piped, as when an install script is piped to a shell.
func HasTerminal() bool { return tty.IsTerminal(os.Stderr) && tty.CanOpen() }

// Width is the width of stderr in columns; 80 when unknown.
func Width() int {
	w, _ := tty.Size()
	return w
}
