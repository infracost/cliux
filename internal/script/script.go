// Package script holds the scripted answers prompttest puts on a ctx.
package script

import (
	"context"
	"sync"
	"time"
)

// Kind is what a step does.
type Kind int

// The step kinds.
const (
	Pick Kind = iota
	Check
	Type
	Yes
	No
	Cancel
)

// Step is one scripted answer.
type Step struct {
	Kind Kind
	Args []string
}

// Script is the answers left, in order.
type Script struct {
	mu    sync.Mutex
	steps []Step
	// Delay, when set, plays the steps on a terminal at this pace per key.
	Delay time.Duration
}

// New is a script of steps.
func New(steps []Step, delay time.Duration) *Script {
	return &Script{steps: steps, Delay: delay}
}

// Next takes the next step.
func (s *Script) Next() (Step, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.steps) == 0 {
		return Step{}, false
	}
	st := s.steps[0]
	s.steps = s.steps[1:]
	return st, true
}

type key struct{}

// With puts s on ctx.
func With(ctx context.Context, s *Script) context.Context {
	return context.WithValue(ctx, key{}, s)
}

// From is the script on ctx, or nil.
func From(ctx context.Context) *Script {
	s, _ := ctx.Value(key{}).(*Script)
	return s
}
