// Keys is one row of key help.
package main

import (
	"github.com/infracost/cliux/out"
	"github.com/infracost/cliux/view"
)

func main() {
	out.Println(view.Keys{
		{Key: "Enter", Does: "open", Primary: true},
		{Key: "↑/↓", Does: "move"},
		{Key: "/", Does: "filter"},
		{Key: "Esc", Does: "back"},
	})
}
