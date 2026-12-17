// Spinner shows a spinner while work runs.
package main

import (
	"context"
	"os"
	"time"

	"github.com/infracost/cliux/out"
	"github.com/infracost/cliux/spinner"
)

func main() {
	err := spinner.Spinner{Title: "Fetching prices", Done: "Prices fetched"}.Run(context.Background(), func(ctx context.Context) error {
		time.Sleep(2 * time.Second)
		spinner.SetTitle(ctx, "Pricing 42 resources")
		time.Sleep(2 * time.Second)
		return nil
	})
	if err != nil {
		out.Error(err)
		os.Exit(1)
	}
}
