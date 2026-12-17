// MultiSelect ticks any number of options in a list.
package main

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/infracost/cliux/out"
	"github.com/infracost/cliux/prompt"
)

func main() {
	clouds, err := prompt.MultiSelect[string]{
		Title:   "Which clouds do you use?",
		Options: prompt.Strings("AWS", "Azure", "Google Cloud", "Oracle Cloud"),
		Checked: []int{0},
		Min:     1,
	}.Run(context.Background())
	if err != nil {
		exit(err)
	}
	out.Println("clouds:", strings.Join(clouds, ", "))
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
