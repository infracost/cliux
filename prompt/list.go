package prompt

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/infracost/cliux/theme"
	"github.com/infracost/cliux/view"
)

// filterAfter is how many options a list takes before typing filters it.
const filterAfter = 10

// list is the scrolling, filterable rows Select and MultiSelect share.
type list struct {
	n         int    // option count
	shown     []int  // option indexes that match the filter
	cursor    int    // index into shown
	offset    int    // first shown row on screen
	filter    string // typed text
	filtering bool
	height    int // rows before scrolling; 0 fits the terminal
}

func newList(n, height int, filtering bool) list {
	l := list{n: n, height: height, filtering: filtering}
	l.refilter(func(int) string { return "" })
	return l
}

// refilter keeps the options whose label holds the filter.
func (l *list) refilter(label func(int) string) {
	l.shown = l.shown[:0]
	f := strings.ToLower(l.filter)
	for i := range l.n {
		if f == "" || strings.Contains(strings.ToLower(ansi.Strip(label(i))), f) {
			l.shown = append(l.shown, i)
		}
	}
	l.cursor, l.offset = 0, 0
}

// current is the option under the cursor, or -1.
func (l *list) current() int {
	if len(l.shown) == 0 {
		return -1
	}
	return l.shown[l.cursor]
}

// focus puts the cursor on option i if it is shown.
func (l *list) focus(i int) {
	for n, s := range l.shown {
		if s == i {
			l.cursor = n
		}
	}
}

func (l *list) move(d int) {
	if len(l.shown) == 0 {
		return
	}
	l.cursor = (l.cursor + d + len(l.shown)) % len(l.shown)
}

func (l *list) jump(to int) {
	if len(l.shown) == 0 {
		return
	}
	l.cursor = max(0, min(len(l.shown)-1, to))
}

// rows is how many options fit on screen, given the lines around them.
func (l *list) rows(f *frame, chrome int) int {
	if l.height > 0 {
		return l.height
	}
	return max(3, f.height-chrome)
}

// window is the rows on screen, scrolled to keep the cursor in view.
func (l *list) window(h int) (int, int) {
	h = min(h, len(l.shown))
	if l.cursor < l.offset {
		l.offset = l.cursor
	}
	if l.cursor >= l.offset+h {
		l.offset = l.cursor - h + 1
	}
	l.offset = max(0, min(l.offset, len(l.shown)-h))
	return l.offset, l.offset + h
}

// filterLine is the text typed so far, or how to start.
func (l *list) filterLine() string {
	if l.filter == "" {
		return theme.Muted("/ Type to filter")
	}
	return theme.Accented("/") + " " + l.filter + theme.Muted("▏")
}

// position says where the window is when the list scrolls.
func (l *list) position(from, to int) string {
	if from == 0 && to == len(l.shown) {
		return ""
	}
	return theme.Muted(fmt.Sprintf("%d–%d of %d", from+1, to, len(l.shown)))
}

// extra is the most lines group headings and help can take at width, for
// sizing the window: a blank line and a heading for each run of a group, a
// blank line after each run, and the longest wrapped help.
func extra[T any](opts []Option[T], width int) int {
	e, help := 0, 0
	for i, o := range opts {
		prev := ""
		if i > 0 {
			prev = opts[i-1].Group
		}
		switch {
		case o.Group != "" && o.Group != prev:
			e += 2
		case o.Group == "" && prev != "":
			e++
		}
		if o.Help != "" {
			help = max(help, len(helpLines(o.Help, width)))
		}
	}
	return e + help
}

// heading is the line above option o when it starts a group in the window.
func heading[T any](o Option[T], prev *Option[T], first bool) []string {
	if o.Group == "" {
		// Ungrouped options after a group stand apart from it.
		if prev != nil && prev.Group != "" && !first {
			return []string{""}
		}
		return nil
	}
	if prev != nil && prev.Group == o.Group && !first {
		return nil
	}
	if first {
		return []string{"  " + theme.Muted(o.Group)}
	}
	return []string{"", "  " + theme.Muted(o.Group)}
}

// helpLines are the focused option's help, under the list.
func helpLines(help string, width int) []string {
	if help == "" {
		return nil
	}
	lines := strings.Split(view.Wrap(help, width), "\n")
	for i, l := range lines {
		lines[i] = "  " + theme.Muted(l)
	}
	return append([]string{""}, lines...)
}

// optionLine is one option: its label, and its detail or the reason it is
// off at the right edge.
func optionLine(label, detail, disabled string, focused bool, width int) []string {
	if disabled != "" {
		label, detail = theme.Muted(label), theme.Muted(disabled)
	} else if detail != "" {
		detail = theme.Muted(detail)
	}
	if focused && disabled == "" {
		label = theme.Bold(label)
	}
	if detail == "" {
		return strings.Split(view.Wrap(label, width), "\n")
	}
	return strings.Split(view.Pair(label, detail, width), "\n")
}
