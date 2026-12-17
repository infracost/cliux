// Input reads one line of text.
package main

import (
	"context"
	"errors"
	"os"

	"github.com/infracost/cliux/out"
	"github.com/infracost/cliux/prompt"
)

func main() {
	name, err := prompt.Input{
		Title:       "Project name",
		Placeholder: "my-project",
		Validate: func(s string) error {
			if s == "" {
				return errors.New("Type a name.")
			}
			return nil
		},
	}.Run(context.Background())
	if err != nil {
		exit(err)
	}
	out.Println("name:", name)
}

// exit ends the program with the cliux exit code for err.
func exit(err error) {
	switch {
	case errors.Is(err, prompt.ErrCancelled):
		os.Exit(130)
	case errors.Is(err, prompt.ErrNotInteractive):
		out.Error(err, "Run it in a terminal.")
		os.Exit(2)
	default:
		out.Error(err)
		os.Exit(1)
	}
}
