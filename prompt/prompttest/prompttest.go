// Package prompttest answers prompts from a script, for tests, demos and
// prototypes that play themselves.
package prompttest

import (
	"context"
	"time"

	"github.com/infracost/cliux/internal/script"
)

// Step is one scripted answer.
type Step struct{ s script.Step }

// Script answers each prompt run with ctx from steps, in order. Prompts then
// run with no terminal, through their real models, so validation still runs.
// A prompt with no step left returns an error naming its title.
func Script(ctx context.Context, steps ...Step) context.Context {
	return script.With(ctx, script.New(unwrap(steps), 0))
}

// Play is Script that draws each prompt and types its keys at a person's
// pace, for screen recordings. Without a terminal it acts as Script.
func Play(ctx context.Context, steps ...Step) context.Context {
	return script.With(ctx, script.New(unwrap(steps), 150*time.Millisecond))
}

func unwrap(steps []Step) []script.Step {
	out := make([]script.Step, len(steps))
	for i, s := range steps {
		out[i] = s.s
	}
	return out
}

// Pick answers a Select with the option labelled label.
func Pick(label string) Step { return Step{script.Step{Kind: script.Pick, Args: []string{label}}} }

// Check answers a MultiSelect with exactly the options labelled labels.
func Check(labels ...string) Step { return Step{script.Step{Kind: script.Check, Args: labels}} }

// Type answers an Input, or a Date as YYYY-MM-DD.
func Type(text string) Step { return Step{script.Step{Kind: script.Type, Args: []string{text}}} }

// Yes answers a Confirm with yes.
func Yes() Step { return Step{script.Step{Kind: script.Yes}} }

// No answers a Confirm with no.
func No() Step { return Step{script.Step{Kind: script.No}} }

// Cancel presses Esc on any prompt.
func Cancel() Step { return Step{script.Step{Kind: script.Cancel}} }
