// Package live tracks the running spinner, so output prints above it and a
// prompt can hide it.
package live

import (
	"context"
	"sync"
	"sync/atomic"

	tea "github.com/charmbracelet/bubbletea"
)

// Spinner is a running spinner.
type Spinner struct {
	P  *tea.Program
	mu sync.Mutex
	// paused counts nested pauses.
	paused int
	title  string
}

// TitleMsg replaces the spinner's title.
type TitleMsg string

// PrintMsg is a line to print above the spinner.
type PrintMsg string

var active atomic.Pointer[Spinner]

// Active is the running top-level spinner, or nil.
func Active() *Spinner { return active.Load() }

// Start makes s the running spinner until the returned func is called.
func Start(s *Spinner) func() {
	active.Store(s)
	return func() { active.CompareAndSwap(s, nil) }
}

type key struct{}

// With puts s on ctx.
func With(ctx context.Context, s *Spinner) context.Context {
	return context.WithValue(ctx, key{}, s)
}

// From is the spinner on ctx, or nil.
func From(ctx context.Context) *Spinner {
	s, _ := ctx.Value(key{}).(*Spinner)
	return s
}

// Pause takes the spinner off the screen until Resume.
func (s *Spinner) Pause() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.paused++
	if s.paused == 1 {
		_ = s.P.ReleaseTerminal()
	}
}

// Resume puts the spinner back.
func (s *Spinner) Resume() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.paused--
	if s.paused == 0 {
		_ = s.P.RestoreTerminal()
	}
}

// Paused reports whether a prompt has the screen.
func (s *Spinner) Paused() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.paused > 0
}

// Println prints line above the spinner. Once the spinner has stopped, the
// line is dropped rather than blocking.
func (s *Spinner) Println(line string) { s.P.Send(PrintMsg(line)) }

// SetTitle replaces the spinner's title.
func (s *Spinner) SetTitle(title string) {
	s.mu.Lock()
	s.title = title
	s.mu.Unlock()
	s.P.Send(TitleMsg(title))
}

// Title is the title last set with SetTitle.
func (s *Spinner) Title() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.title
}

// NewSpinner tracks p, showing title.
func NewSpinner(p *tea.Program, title string) *Spinner { return &Spinner{P: p, title: title} }
