// Marks are one glyph per state, each in its color.
package main

import (
	"github.com/infracost/cliux/out"
	"github.com/infracost/cliux/view"
)

func main() {
	states := []struct {
		state view.State
		name  string
	}{
		{view.Pending, "Pending"},
		{view.Running, "Running"},
		{view.Done, "Done"},
		{view.Warned, "Warned"},
		{view.Failed, "Failed"},
		{view.Skipped, "Skipped"},
		{view.Dismissed, "Dismissed"},
	}
	for _, s := range states {
		out.Printf("%s  %s\n", view.Mark(s.state), s.name)
	}
}
