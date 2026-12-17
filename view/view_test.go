package view

import (
	"errors"
	"strings"
	"testing"

	"github.com/infracost/cliux/internal/golden"
	"github.com/stretchr/testify/assert"
)

func TestGolden(t *testing.T) {
	table := Table{
		Headers: []string{"Repo", "Env", "Cost"},
		Rows: [][]string{
			{"infracost/ic", "prod", "$4.10"},
			{"infracost/ic", "", "$1.10"},
			{"infracost/dram", "dev", "$3.80"},
		},
		Footer: []string{"Total", "", "$9.00"},
		Align:  []Align{Left, Left, Right},
		Merge:  []bool{true},
	}
	boxed := table
	boxed.Boxed, boxed.RowLines = true, true
	names := []string{"marks", "rule", "keycaps", "sections", "keys", "fields", "list", "steps", "callout", "error", "table", "boxed", "pair"}
	golden.Each(t, func(t *testing.T, m golden.Mode) {
		for _, name := range names {
			golden.Assert(t, name+"."+m.Name, render(name, table, boxed))
		}
	})
}

// render draws case name now, in the mode Each set.
func render(name string, table, boxed Table) string {
	switch name {
	case "marks":
		return strings.Join([]string{
			Mark(Pending), Mark(Running), Mark(Done), Mark(Warned), Mark(Failed), Mark(Skipped), Mark(Dismissed), Arrow(),
		}, " ")
	case "rule":
		return Rule(40)
	case "keycaps":
		return Keycap("Enter", true) + " " + Keycap("q", false)
	case "sections":
		return Sections{{Title: "Sessions to review", Aside: "Last 30 days", Lines: []string{"a", "b"}}, {Title: "Dram will"}}.Render(50)
	case "keys":
		return Keys{{Key: "Enter", Does: "Review", Primary: true}, {Key: "c", Does: "Change settings"}, {Key: "q", Does: "Quit"}}.Render(30)
	case "fields":
		return Fields{{Label: "Org", Value: "Acme"}, {Label: "Repository", Value: ""}}.Render(50)
	case "list":
		return List{"A bullet long enough to wrap onto a second line here", "Short"}.Render(30)
	case "steps":
		return Steps{{Label: "Clone", State: Done}, {Label: "Parse", State: Running}, {Label: "Price", State: Pending}}.Render(40)
	case "callout":
		return Callout{Kind: Tip, Title: "Tip", Body: "Run dram setup to change this later."}.Render(30)
	case "error":
		return Error{Err: errors.New("could not reach the API"), Hints: []string{"Check your network.", "Run with --debug."}}.Render(50)
	case "table":
		return table.Render(60)
	case "boxed":
		return boxed.Render(60)
	case "pair":
		return Pair("left", "right", 20) + "\n" + Pair("a long left side", "right", 20)
	}
	return ""
}

func TestTableFitsWidth(t *testing.T) {
	tb := Table{
		Headers:  []string{"Name", "Description"},
		Rows:     [][]string{{"one", strings.Repeat("word ", 30)}, {"two", strings.Repeat("x", 80)}},
		Truncate: []bool{false, false},
	}
	for _, l := range strings.Split(tb.Render(40), "\n") {
		assert.LessOrEqual(t, Width(l), 40, l)
	}
	tb.Truncate = []bool{false, true}
	assert.Equal(t, 3, strings.Count(tb.Render(40), "\n"))
}

func TestTableEmpty(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	assert.Equal(t, "", Table{}.Render(40))
	assert.Equal(t, "Nothing yet", Table{Empty: "Nothing yet"}.Render(40))
	assert.Contains(t, Table{Headers: []string{"A"}, Empty: "Nothing yet"}.Render(40), "Nothing yet")
}

func TestWidthIgnoresColorsAndLinks(t *testing.T) {
	assert.Equal(t, 4, Width("\x1b[1mbold\x1b[0m"))
	assert.Equal(t, 4, Width("\x1b]8;;https://x.io\x1b\\link\x1b]8;;\x1b\\"))
}

func TestErrorNilDrawsNothing(t *testing.T) {
	assert.Equal(t, "", Error{}.Render(40))
}

func TestLinkDropsControlCharacters(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	assert.Contains(t, Link("docs", "https://x.io"), "\x1b]8;;https://x.io")
	assert.Equal(t, "docs", Link("docs", "https://x.io/\x1b]0;pwned\x07"))
	assert.Equal(t, "docs", Link("docs", "https://x.io/\x07"))
}
