// Steps are labelled things, each with a mark for its state.
package main

import (
	"github.com/infracost/cliux/out"
	"github.com/infracost/cliux/view"
)

func main() {
	out.Println(view.Steps{
		{Label: "Connect AWS", State: view.Done},
		{Label: "Read billing data", State: view.Done},
		{Label: "Scan repos", State: view.Running},
		{Label: "Invite team", State: view.Pending},
	})
}
