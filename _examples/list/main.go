// List is bullets in the accent.
package main

import (
	"github.com/infracost/cliux/out"
	"github.com/infracost/cliux/view"
)

func main() {
	out.Println(view.List{
		"Connect your AWS account.",
		"Pick the repos to scan. Long items wrap, and their later lines hang under the first line.",
		"Invite your team.",
	})
}
