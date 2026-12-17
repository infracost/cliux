// Callout is a note set apart by a bar down its left edge.
package main

import (
	"github.com/infracost/cliux/out"
	"github.com/infracost/cliux/view"
)

func main() {
	out.Println(view.Callout{
		Kind:  view.Tip,
		Title: "Save $320 a month",
		Body:  "Move 4 instances from gp2 to gp3 volumes. Run dram setup to change this.",
	})
}
