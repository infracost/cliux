package view

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/infracost/cliux/internal/paint"
	"github.com/infracost/cliux/term"
	"github.com/infracost/cliux/theme"
)

// Sections are titled parts of a screen, one under another.
type Sections []Section

// Section is a title, a rule under it, then its lines.
type Section struct {
	Title, Aside string // Aside sits muted at the right edge
	Lines        []string
}

// Render draws the sections at width, a blank row between each.
func (s Sections) Render(width int) string {
	var lines []string
	for i, sec := range s {
		if i > 0 {
			lines = append(lines, "")
		}
		title := ansi.Truncate(sec.Title, width, "…")
		head := theme.Bold(title)
		if gap := width - Width(title) - Width(sec.Aside); sec.Aside != "" && gap >= 2 {
			head += strings.Repeat(" ", gap) + theme.Muted(sec.Aside)
		}
		lines = append(lines, head, Rule(width))
		lines = append(lines, sec.Lines...)
	}
	return strings.Join(lines, "\n")
}

func (s Sections) String() string { return s.Render(term.Width()) }

// Keys is one row of key help. It wraps when narrow.
type Keys []Key

// Key is a key and what pressing it does.
type Key struct {
	Key, Does string
	Primary   bool // the key Enter stands for: accent fill
}

// Render draws the keys, as many to a line as fit in width.
func (k Keys) Render(width int) string {
	const gap = "    "
	var lines []string
	line := ""
	for _, key := range k {
		does := theme.Muted(key.Does)
		if key.Primary {
			does = theme.Bold(key.Does)
		}
		item := Keycap(key.Key, key.Primary) + " " + does
		switch {
		case line == "":
			line = item
		case Width(line+gap+item) <= width:
			line += gap + item
		default:
			lines = append(lines, line)
			line = item
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func (k Keys) String() string { return k.Render(term.Width()) }

// Fields are aligned label: value rows.
type Fields []Field

// Field is a label and its value. An empty value shows as a muted "-".
type Field struct{ Label, Value string }

// Render draws the fields, the values lined up after the longest label.
func (f Fields) Render(width int) string {
	lw := 0
	for _, field := range f {
		lw = max(lw, Width(field.Label))
	}
	lines := make([]string, 0, len(f))
	for _, field := range f {
		label := field.Label + strings.Repeat(" ", lw-Width(field.Label))
		value := field.Value
		if value == "" {
			value = theme.Muted("-")
		}
		lines = append(lines, hang(theme.Muted(label)+"  ", value, width))
	}
	return strings.Join(lines, "\n")
}

func (f Fields) String() string { return f.Render(term.Width()) }

// List is bullets in the accent, each item's later lines hung under its first.
type List []string

// Render draws the list at width.
func (l List) Render(width int) string {
	lines := make([]string, 0, len(l))
	for _, item := range l {
		lines = append(lines, hang(theme.Accented("•")+"  ", item, width))
	}
	return strings.Join(lines, "\n")
}

func (l List) String() string { return l.Render(term.Width()) }

// Steps are labelled things, each with a mark for its state.
type Steps []Step

// Step is one row of Steps.
type Step struct {
	Label string
	State State
}

// Render draws the steps at width.
func (s Steps) Render(width int) string {
	lines := make([]string, 0, len(s))
	for _, step := range s {
		label := step.Label
		switch step.State {
		case Pending, Skipped, Dismissed:
			label = theme.Muted(label)
		}
		lines = append(lines, hang(Mark(step.State)+"  ", label, width))
	}
	return strings.Join(lines, "\n")
}

func (s Steps) String() string { return s.Render(term.Width()) }

// Kind is what a callout is for.
type Kind int

// The callout kinds. Each sets the bar's color.
const (
	Info Kind = iota // info blue
	Tip              // the app's accent
	Warn             // warning amber
	Fail             // failure red
)

// Callout is a note set apart by a bar down its left edge.
type Callout struct {
	Kind  Kind   // Info (default), Tip, Warn, Fail
	Title string // optional, bold
	Body  string
}

// Render draws the callout at width.
func (c Callout) Render(width int) string {
	color := theme.Info
	switch c.Kind {
	case Tip:
		color = theme.Accented
	case Warn:
		color = theme.Warn
	case Fail:
		color = theme.Fail
	}
	var body []string
	if c.Title != "" {
		body = append(body, strings.Split(Wrap(theme.Bold(c.Title), width-2), "\n")...)
	}
	if c.Body != "" {
		body = append(body, strings.Split(Wrap(c.Body, width-2), "\n")...)
	}
	bar := color("▌")
	if !paint.Enabled() {
		bar = "│"
	}
	for i, l := range body {
		body[i] = bar + " " + l
	}
	return strings.Join(body, "\n")
}

func (c Callout) String() string { return c.Render(term.Width()) }

// Error is an error and what to do about it.
type Error struct {
	Err   error
	Hints []string // each shown as "→ hint"
}

// Render draws the error at width. A nil Err draws nothing.
func (e Error) Render(width int) string {
	if e.Err == nil {
		return ""
	}
	msg := strings.Split(Wrap(e.Err.Error(), max(1, width-3)), "\n")
	lines := make([]string, 0, len(msg)+len(e.Hints))
	for i, l := range msg {
		lead := "   "
		if i == 0 {
			lead = Mark(Failed) + "  "
		}
		lines = append(lines, lead+theme.Bold(theme.Fail(l)))
	}
	for _, h := range e.Hints {
		lines = append(lines, Indent(hang(Arrow()+"  ", h, width-3), 3))
	}
	return strings.Join(lines, "\n")
}

func (e Error) String() string { return e.Render(term.Width()) }
