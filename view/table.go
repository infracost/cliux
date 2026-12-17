package view

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/infracost/cliux/term"
	"github.com/infracost/cliux/theme"
)

// Align is where a column's cells sit.
type Align int

// The alignments.
const (
	Left Align = iota
	Right
	Center
)

// Table is rows under headers. Long cells wrap unless Truncate is set.
type Table struct {
	Headers  []string
	Rows     [][]string
	Footer   []string
	Align    []Align // per column; Left by default
	MaxWidth []int   // per column; 0 is no cap
	Truncate []bool  // per column: cut with … instead of wrapping
	Merge    []bool  // per column: equal cells in a run show once
	RowLines bool    // a muted rule between rows
	Boxed    bool    // rounded box instead of the open look
	Empty    string  // shown muted when there are no rows
}

func (t Table) String() string { return t.Render(term.Width()) }

// Render draws the table at most width columns wide.
func (t Table) Render(width int) string {
	cols := max(len(t.Headers), len(t.Footer))
	for _, r := range t.Rows {
		cols = max(cols, len(r))
	}
	if cols == 0 {
		if t.Empty != "" {
			return theme.Muted(t.Empty)
		}
		return ""
	}
	rows := t.cells()
	widths := t.widths(cols, rows, width)
	sep, left, right := "  ", "", ""
	if t.Boxed {
		sep, left, right = " "+theme.Muted("│")+" ", theme.Muted("│")+" ", " "+theme.Muted("│")
	}
	total := 0
	for _, w := range widths {
		total += w
	}
	total += Width(sep) * (cols - 1)
	border := func(l, m, r string) string {
		parts := make([]string, cols)
		for i, w := range widths {
			parts[i] = strings.Repeat("─", w+2)
		}
		return theme.Muted(l + strings.Join(parts, m) + r)
	}
	hr := func() string {
		if t.Boxed {
			return border("├", "┼", "┤")
		}
		return theme.Muted(strings.Repeat("─", total))
	}

	var out []string
	if t.Boxed {
		out = append(out, border("╭", "┬", "╮"))
	}
	line := func(cells []string, style func(string) string) {
		for _, l := range t.line(cells, widths, style) {
			row := left + strings.Join(l, sep) + right
			if !t.Boxed {
				row = strings.TrimRight(row, " ")
			}
			out = append(out, row)
		}
	}
	if len(t.Headers) > 0 {
		line(t.Headers, func(s string) string { return theme.Bold(s) })
		out = append(out, hr())
	}
	if len(rows) == 0 && t.Empty != "" {
		if t.Boxed {
			empty := ansi.Truncate(t.Empty, total, "…")
			out = append(out, left+theme.Muted(empty)+strings.Repeat(" ", max(0, total-Width(empty)))+right)
		} else {
			out = append(out, theme.Muted(t.Empty))
		}
	}
	for i, r := range rows {
		if i > 0 && t.RowLines {
			out = append(out, hr())
		}
		line(r, nil)
	}
	if len(t.Footer) > 0 {
		out = append(out, hr())
		line(t.Footer, func(s string) string { return theme.Bold(s) })
	}
	if t.Boxed {
		out = append(out, border("╰", "┴", "╯"))
	}
	return strings.Join(out, "\n")
}

// cells is the rows with empty cells as a muted "-" and merged runs blanked.
func (t Table) cells() [][]string {
	rows := make([][]string, len(t.Rows))
	for i, r := range t.Rows {
		rows[i] = make([]string, len(r))
		for c, v := range r {
			switch {
			case c < len(t.Merge) && t.Merge[c] && i > 0 && c < len(t.Rows[i-1]) && t.Rows[i-1][c] == v && v != "":
				rows[i][c] = ""
			case strings.TrimSpace(v) == "":
				rows[i][c] = theme.Muted("-")
			default:
				rows[i][c] = v
			}
		}
	}
	return rows
}

// widths fits each column's natural width into width, taking from the
// widest first.
func (t Table) widths(cols int, rows [][]string, width int) []int {
	w := make([]int, cols)
	measure := func(r []string) {
		for c, v := range r {
			w[c] = max(w[c], Width(v))
		}
	}
	measure(t.Headers)
	measure(t.Footer)
	for _, r := range rows {
		measure(r)
	}
	for c := range w {
		if c < len(t.MaxWidth) && t.MaxWidth[c] > 0 {
			w[c] = min(w[c], t.MaxWidth[c])
		}
	}
	over := 2 * (cols - 1)
	if t.Boxed {
		over = 3*(cols-1) + 4
	}
	for {
		sum := over
		widest := 0
		for c, v := range w {
			sum += v
			if v > w[widest] {
				widest = c
			}
		}
		if sum <= width || w[widest] <= 4 {
			return w
		}
		w[widest]--
	}
}

// line lays one row out as physical lines of padded cells.
func (t Table) line(cells []string, widths []int, style func(string) string) [][]string {
	split := make([][]string, len(widths))
	height := 1
	for c, w := range widths {
		v := ""
		if c < len(cells) {
			v = cells[c]
		}
		if style != nil && v != "" {
			v = style(v)
		}
		if c < len(t.Truncate) && t.Truncate[c] {
			split[c] = []string{ansi.Truncate(strings.ReplaceAll(v, "\n", " "), w, "…")}
		} else {
			split[c] = strings.Split(ansi.Hardwrap(Wrap(v, w), w, true), "\n")
		}
		height = max(height, len(split[c]))
	}
	out := make([][]string, height)
	for i := range out {
		out[i] = make([]string, len(widths))
		for c, w := range widths {
			v := ""
			if i < len(split[c]) {
				v = split[c][i]
			}
			al := Left
			if c < len(t.Align) {
				al = t.Align[c]
			}
			out[i][c] = pad(v, w, al)
		}
	}
	return out
}

func pad(s string, w int, al Align) string {
	n := max(0, w-Width(s))
	switch al {
	case Right:
		return strings.Repeat(" ", n) + s
	case Center:
		return strings.Repeat(" ", n/2) + s + strings.Repeat(" ", n-n/2)
	default:
		return s + strings.Repeat(" ", n)
	}
}
