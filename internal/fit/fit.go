// Package fit steps colors down to what a stream can show.
package fit

import (
	"bytes"
	"io"
	"os"
	"sync"

	"github.com/charmbracelet/colorprofile"
	"github.com/infracost/cliux/internal/paint"
	"github.com/infracost/cliux/internal/tty"
)

// Stream is a file with its color profile, detected on first use.
type Stream struct {
	f    *os.File
	once sync.Once
	prof colorprofile.Profile
	term bool
}

// The two streams cliux writes to.
var (
	Stdout = &Stream{f: os.Stdout}
	Stderr = &Stream{f: os.Stderr}
)

func (s *Stream) detect() {
	s.once.Do(func() {
		s.term = tty.IsTerminal(s.f)
		s.prof = colorprofile.Detect(s.f, os.Environ())
		// Below 24-bit, use the 8 colors every terminal theme sets.
		if s.prof == colorprofile.ANSI256 {
			s.prof = colorprofile.ANSI
		}
	})
}

// Terminal reports whether the stream is a terminal.
func (s *Stream) Terminal() bool {
	s.detect()
	return s.term
}

// Profile is the stream's color profile.
func (s *Stream) Profile() colorprofile.Profile {
	s.detect()
	if !paint.Enabled() && s.prof > colorprofile.Ascii {
		return colorprofile.Ascii
	}
	return s.prof
}

// String fits str to the stream.
func (s *Stream) String(str string) string { return To(s.Profile(), str) }

// Write fits p to the stream and writes it.
func (s *Stream) Write(p []byte) (int, error) {
	if _, err := io.WriteString(s.f, s.String(string(p))); err != nil {
		return 0, err
	}
	return len(p), nil
}

// To fits str to profile p.
func To(p colorprofile.Profile, str string) string {
	if p == colorprofile.TrueColor {
		return str
	}
	var b bytes.Buffer
	w := &colorprofile.Writer{Forward: &b, Profile: p}
	_, _ = w.WriteString(str)
	return b.String()
}
