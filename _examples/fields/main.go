// Fields are aligned label: value rows.
package main

import (
	"github.com/infracost/cliux/out"
	"github.com/infracost/cliux/view"
)

func main() {
	out.Println(view.Fields{
		{Label: "Org", Value: "Acme"},
		{Label: "Account", Value: "123456789012"},
		{Label: "Region", Value: "us-east-1"},
		{Label: "Budget", Value: ""},
	})
}
