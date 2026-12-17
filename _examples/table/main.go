// Table is rows under headers.
package main

import (
	"github.com/infracost/cliux/out"
	"github.com/infracost/cliux/view"
)

func main() {
	out.Println(view.Table{
		Headers: []string{"Repo", "Resources", "Monthly cost"},
		Rows: [][]string{
			{"infracost/ic", "128", "$4,102.50"},
			{"infracost/dram", "64", "$1,250.00"},
			{"infracost/cli", "12", "$98.20"},
		},
		Footer: []string{"Total", "204", "$5,450.70"},
		Align:  []view.Align{view.Left, view.Right, view.Right},
	})
}
