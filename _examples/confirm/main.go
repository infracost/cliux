// Confirm asks a yes or no question.
package main

import (
	"context"
	"errors"
	"os"

	"github.com/infracost/cliux/out"
	"github.com/infracost/cliux/prompt"
)

func main() {
	ok, err := prompt.Confirm{
		Title:  "Delete the old runs?",
		Detail: "This removes 12 runs older than 90 days.",
	}.Run(context.Background())
	if err != nil {
		exit(err)
	}
	out.Println("delete:", ok)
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
