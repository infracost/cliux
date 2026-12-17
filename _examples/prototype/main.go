// Prototype is a mock flow to copy: pick, confirm, fake work, result.
// Run it with --play to watch it answer itself.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/infracost/cliux/out"
	"github.com/infracost/cliux/prompt"
	"github.com/infracost/cliux/prompt/prompttest"
	"github.com/infracost/cliux/spinner"
	"github.com/infracost/cliux/term"
	"github.com/infracost/cliux/view"
)

func main() {
	play := flag.Bool("play", false, "answer every prompt by itself")
	flag.Parse()

	ctx := context.Background()
	if *play {
		ctx = prompttest.Play(ctx, prompttest.Pick("Acme Staging"), prompttest.Yes())
	}
	if err := run(ctx); err != nil {
		exit(err)
	}
}

func run(ctx context.Context) error {
	account, err := prompt.Select[string]{
		Title:   "Which AWS account?",
		Options: prompt.Strings("Acme Production", "Acme Staging", "Acme Sandbox"),
	}.Run(ctx)
	if err != nil {
		return err
	}

	ok, err := prompt.Confirm{
		Title:   fmt.Sprintf("Scan %s now?", account),
		Detail:  "This reads billing data. It changes nothing.",
		Default: true,
	}.Run(ctx)
	if err != nil {
		return err
	}
	if !ok {
		out.Hint("Run this again when you are ready.")
		return nil
	}

	err = spinner.Spinner{Title: "Connecting", Done: "Scan finished"}.Run(ctx, func(ctx context.Context) error {
		time.Sleep(time.Second)
		spinner.SetTitle(ctx, "Reading billing data")
		time.Sleep(1500 * time.Millisecond)
		spinner.SetTitle(ctx, "Looking for savings")
		time.Sleep(1500 * time.Millisecond)
		return nil
	})
	if err != nil {
		return err
	}

	out.Println()
	steps := view.Steps{
		{Label: "Connect " + account, State: view.Done},
		{Label: "Read billing data", State: view.Done},
		{Label: "Find savings", State: view.Done},
	}
	tip := view.Callout{
		Kind:  view.Tip,
		Title: "Save $1,240 a month",
		Body:  "3 idle load balancers and 8 unused volumes. Run the fix to remove them.",
	}
	// Indent 2 to line up with the spinner and prompt lines above.
	out.Println(view.Indent(steps.Render(term.Width()-2), 2))
	out.Println()
	out.Println(view.Indent(tip.Render(term.Width()-2), 2))
	return nil
}

// exit ends the program with the cliux exit code for err.
func exit(err error) {
	switch {
	case errors.Is(err, prompt.ErrCancelled):
		os.Exit(130)
	case errors.Is(err, prompt.ErrNotInteractive):
		out.Error(err, "Run it in a terminal, or pass --play.")
		os.Exit(2)
	default:
		out.Error(err)
		os.Exit(1)
	}
}
