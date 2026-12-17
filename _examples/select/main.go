// Select picks one option from a list.
package main

import (
	"context"
	"errors"
	"os"

	"github.com/infracost/cliux/out"
	"github.com/infracost/cliux/prompt"
)

func main() {
	region, err := prompt.Select[string]{
		Title:   "Which region?",
		Options: prompt.Strings("us-east-1", "us-west-2", "eu-west-1", "eu-west-2", "ap-southeast-1"),
	}.Run(context.Background())
	if err != nil {
		exit(err)
	}
	out.Println("region:", region)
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
