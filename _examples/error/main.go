// Error is an error and what to do about it.
package main

import (
	"errors"

	"github.com/infracost/cliux/out"
	"github.com/infracost/cliux/view"
)

func main() {
	out.Println(view.Error{
		Err:   errors.New("could not assume role arn:aws:iam::123456789012:role/infracost"),
		Hints: []string{"Check the role trusts this account.", "Run dram setup to pick another role."},
	})
}
