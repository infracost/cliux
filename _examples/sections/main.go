// Sections are titled parts of a screen, one under another.
package main

import (
	"github.com/infracost/cliux/out"
	"github.com/infracost/cliux/view"
)

func main() {
	out.Println(view.Sections{
		{Title: "Account", Aside: "123456789012", Lines: []string{"Org: Acme", "Role: infracost-readonly"}},
		{Title: "Findings", Aside: "3 open", Lines: []string{"2 unused volumes", "1 idle load balancer"}},
	})
}
