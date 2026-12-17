// Package out writes to stdout and stderr with colors fitted to each stream,
// and prints status lines.
package out

import (
	"bytes"
	"fmt"
	"io"
	"sync"

	"github.com/infracost/cliux/internal/fit"
	"github.com/infracost/cliux/internal/live"
	"github.com/infracost/cliux/term"
	"github.com/infracost/cliux/theme"
	"github.com/infracost/cliux/view"
)

// Stdout and Stderr fit colors to their stream: none when piped or under
// NO_COLOR, 8 colors when 24-bit is not supported.
//
// While a spinner runs, text written to a terminal prints above it, a whole
// line at a time: a partial line waits for its newline, and lines written to
// Stdout show on stderr, where the spinner is.
var (
	Stdout io.Writer = &writer{s: fit.Stdout}
	Stderr io.Writer = &writer{s: fit.Stderr}
)

type writer struct {
	s   *fit.Stream
	mu  sync.Mutex
	buf []byte // a partial line held while a spinner runs
}

func (w *writer) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if sp := live.Active(); sp != nil && !sp.Paused() && w.s.Terminal() {
		w.buf = append(w.buf, p...)
		for {
			i := bytes.IndexByte(w.buf, '\n')
			if i < 0 {
				break
			}
			sp.Println(fit.Stderr.String(string(w.buf[:i])))
			w.buf = w.buf[i+1:]
		}
		return len(p), nil
	}
	if len(w.buf) > 0 {
		held := append(w.buf, p...)
		w.buf = nil
		if _, err := w.s.Write(held); err != nil {
			return 0, err
		}
		return len(p), nil
	}
	return w.s.Write(p)
}

// Println writes a line to Stdout.
func Println(a ...any) { _, _ = fmt.Fprintln(Stdout, a...) }

// Printf writes to Stdout.
func Printf(format string, a ...any) { _, _ = fmt.Fprintf(Stdout, format, a...) }

func status(mark, format string, a []any) {
	msg := fmt.Sprintf(format, a...)
	_, _ = fmt.Fprintln(Stderr, "  "+mark+"  "+msg)
}

// Success prints "✓ message" to Stderr.
func Success(format string, a ...any) { status(view.Mark(view.Done), format, a) }

// Warn prints "! message" to Stderr.
func Warn(format string, a ...any) { status(view.Mark(view.Warned), format, a) }

// Fail prints "✗ message" to Stderr.
func Fail(format string, a ...any) { status(view.Mark(view.Failed), format, a) }

// Hint prints "→ message" to Stderr.
func Hint(format string, a ...any) { status(view.Arrow(), format, a) }

// Step prints a muted "· message" to Stderr.
func Step(format string, a ...any) {
	status(view.Mark(view.Pending), "%s", []any{theme.Muted(fmt.Sprintf(format, a...))})
}

// Error prints err and its hints to Stderr.
func Error(err error, hints ...string) {
	if err == nil {
		return
	}
	s := view.Error{Err: err, Hints: hints}.Render(term.Width() - 2)
	_, _ = fmt.Fprintln(Stderr, view.Indent(s, 2))
}
