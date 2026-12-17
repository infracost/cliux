// Status lines go to stderr, one mark each.
package main

import (
	"github.com/infracost/cliux/out"
)

func main() {
	out.Step("Reading %d files", 12)
	out.Success("Connected to %s", "Acme")
	out.Warn("%d repos have no budget", 3)
	out.Fail("Could not read %s", "infracost.yml")
	out.Hint("Run %s to fix this", "dram setup")
}
