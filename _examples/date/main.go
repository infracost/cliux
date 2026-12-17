// Date picks a day: type it, or move through a calendar.
package main

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/infracost/cliux/out"
	"github.com/infracost/cliux/prompt"
)

func main() {
	day, err := prompt.Date{
		Title: "Start the budget on",
	}.Run(context.Background())
	if err != nil {
		exit(err)
	}
	out.Println("start:", day.Format(time.DateOnly))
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
