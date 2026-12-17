// Command importcheck imports every cliux package and prints the
// environment, so a test can see that importing does nothing.
package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	_ "github.com/infracost/cliux/out"
	_ "github.com/infracost/cliux/prompt"
	_ "github.com/infracost/cliux/prompt/prompttest"
	_ "github.com/infracost/cliux/spinner"
	_ "github.com/infracost/cliux/term"
	_ "github.com/infracost/cliux/theme"
	_ "github.com/infracost/cliux/view"
)

func main() {
	env := os.Environ()
	sort.Strings(env)
	_ = os.WriteFile(os.Args[1], []byte(strings.Join(env, "\n")), 0o644)
	fmt.Print("")
}
