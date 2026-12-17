// Package golden compares rendered output with files in testdata. Run tests
// with -update to rewrite them.
package golden

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/infracost/cliux/internal/paint"
)

var update = flag.Bool("update", false, "rewrite golden files")

// Mode is a background and color setting to render in.
type Mode struct {
	Name    string
	Dark    bool
	NoColor bool
}

// Modes are dark, light and NO_COLOR.
var Modes = []Mode{{Name: "dark", Dark: true}, {Name: "light"}, {Name: "nocolor", Dark: true, NoColor: true}}

// Each runs f once per mode, with the background and NO_COLOR set.
func Each(t *testing.T, f func(t *testing.T, m Mode)) {
	t.Helper()
	for _, m := range Modes {
		t.Run(m.Name, func(t *testing.T) {
			paint.SetDark(m.Dark)
			if m.NoColor {
				t.Setenv("NO_COLOR", "1")
			} else {
				t.Setenv("NO_COLOR", "")
			}
			f(t, m)
		})
	}
}

// Assert compares got with testdata/<name>.golden.
func Assert(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name+".golden")
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run with -update to create it)", err)
	}
	if string(want) != got {
		t.Errorf("%s differs (run with -update to accept):\n--- want\n%s\n--- got\n%s", path, visible(string(want)), visible(got))
	}
}

func visible(s string) string { return strings.ReplaceAll(s, "\x1b", `\e`) }
