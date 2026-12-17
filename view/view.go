// Package view draws cliux's static pieces as strings. Nothing here writes
// to the terminal, so it is safe in tests and in --json paths.
package view

import (
	"os"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/infracost/cliux/internal/paint"
	"github.com/infracost/cliux/theme"
)

// State is one thing's status. Marks and Steps share it.
type State int

// The states, each with one glyph and one color.
const (
	Pending   State = iota // · muted
	Running                // ◐ info
	Done                   // ✓ success
	Warned                 // ! warn
	Failed                 // ✗ fail
	Skipped                // ○ muted
	Dismissed              // ✗ muted: a choice, not an error
)

// Mark is the glyph for s, in its color.
func Mark(s State) string {
	switch s {
	case Running:
		return theme.Info("◐")
	case Done:
		return theme.Success("✓")
	case Warned:
		return theme.Warn("!")
	case Failed:
		return theme.Fail("✗")
	case Skipped:
		return theme.Muted("○")
	case Dismissed:
		return theme.Muted("✗")
	default:
		return theme.Muted("·")
	}
}

// Arrow points at what to do next.
func Arrow() string { return theme.Info("→") }

// Rule is the glass hairline: a neutral highlight on the left, a quiet
// middle at 38%, and the accent on the right.
func Rule(width int) string {
	if width < 1 {
		return ""
	}
	if !paint.Enabled() {
		return strings.Repeat("─", width)
	}
	c := theme.Colors()
	neutral := paint.RGB(string(c.Rule))
	middle := paint.RGB(paint.Pick(paint.RuleMidDark, paint.RuleMidLight))
	end := paint.RGB(string(c.Accent))
	var b strings.Builder
	for x := range width {
		t := float64(x) / float64(max(1, width-1))
		if t < 0.38 {
			b.WriteString(paint.FgCode(blend(neutral, middle, t/0.38)))
		} else {
			b.WriteString(paint.FgCode(blend(middle, end, (t-0.38)/0.62)))
		}
		b.WriteString("─")
	}
	return b.String() + paint.Reset
}

func blend(a, b [3]int, t float64) [3]int {
	for i := range a {
		a[i] += int(float64(b[i]-a[i]) * t)
	}
	return a
}

// Keycap draws a key the person can press. The primary key is the one Enter
// stands for: the accent fill, the same on either background.
func Keycap(key string, primary bool) string {
	if !paint.Enabled() {
		return "[" + key + "]"
	}
	c := theme.Colors()
	fgHex, bgHex := string(c.Text), string(c.Band)
	if primary {
		fgHex, bgHex = string(c.OnAccent), paint.CurrentAccent().Dark
	}
	return paint.Bg(bgHex, paint.Fg(fgHex, paint.Bold(" "+key+" ")))
}

// Pair sets left and right on one line of width, or on two when they would
// touch.
func Pair(left, right string, width int) string {
	gap := width - Width(left) - Width(right)
	if gap < 2 {
		pad := max(0, width-Width(right))
		return Wrap(left, width) + "\n" + strings.Repeat(" ", pad) + right
	}
	return left + strings.Repeat(" ", gap) + right
}

// Wrap breaks s into lines of at most width columns, keeping its colors.
func Wrap(s string, width int) string {
	if width < 1 {
		return s
	}
	return ansi.Wrap(s, width, "")
}

// Indent sets every line of s in by n spaces.
func Indent(s string, n int) string {
	if n <= 0 {
		return s
	}
	pad := strings.Repeat(" ", n)
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		if l != "" {
			lines[i] = pad + l
		}
	}
	return strings.Join(lines, "\n")
}

// Width is how many columns s takes, without its colors and links.
func Width(s string) int {
	w := 0
	for _, l := range strings.Split(s, "\n") {
		w = max(w, ansi.StringWidth(l))
	}
	return w
}

// Link makes text open url when clicked, in terminals that support it.
func Link(text, url string) string {
	if url == "" || !paint.Enabled() || os.Getenv("TERM") == "dumb" || hasControl(url) {
		return text
	}
	return "\x1b]8;;" + url + "\x1b\\" + text + "\x1b]8;;\x1b\\"
}

// hasControl reports whether s holds a control character, which could end
// a link's escape sequence early.
func hasControl(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) {
			return true
		}
	}
	return false
}

// hang wraps s to width after a lead, its later lines set under the first.
func hang(lead, s string, width int) string {
	n := Width(lead)
	body := Wrap(s, max(1, width-n))
	return lead + strings.ReplaceAll(body, "\n", "\n"+strings.Repeat(" ", n))
}
