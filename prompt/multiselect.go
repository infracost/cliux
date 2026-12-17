package prompt

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/infracost/cliux/internal/script"
	"github.com/infracost/cliux/theme"
	"github.com/infracost/cliux/view"
)

// MultiSelect ticks any number of options in a list.
type MultiSelect[T any] struct {
	Title, Detail string
	Options       []Option[T]
	Checked       []int // options checked at the start
	Min, Max      int   // 0 is no limit
	Height        int   // rows before scrolling; fits the terminal if 0
}

// Run asks and returns the checked options' values, in option order.
func (s MultiSelect[T]) Run(ctx context.Context) ([]T, error) {
	m := s.Model()
	if err := run(ctx, m); err != nil {
		return nil, err
	}
	return m.Value()
}

// Model is the list as a bubbletea model, to embed in a bigger program.
func (s MultiSelect[T]) Model() *MultiSelectModel[T] {
	m := &MultiSelectModel[T]{
		frame: newFrame(s.Title, s.Detail), opts: s.Options,
		on: make([]bool, len(s.Options)), min: s.Min, max: s.Max,
	}
	m.list = newList(len(s.Options), s.Height, false)
	for _, i := range s.Checked {
		if i >= 0 && i < len(m.on) && s.Options[i].Disabled == "" {
			m.on[i] = true
		}
	}
	return m
}

// MultiSelectModel is a running MultiSelect.
type MultiSelectModel[T any] struct {
	frame
	list
	opts     []Option[T]
	on       []bool
	min, max int
	note     string
}

// Init starts the model.
func (m *MultiSelectModel[T]) Init() tea.Cmd { return nil }

func (m *MultiSelectModel[T]) count() int {
	n := 0
	for _, on := range m.on {
		if on {
			n++
		}
	}
	return n
}

// Update handles a key or a resize.
func (m *MultiSelectModel[T]) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.done {
		return m, nil
	}
	if ok, cmd := m.common(msg); ok {
		return m, cmd
	}
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	m.note = ""
	switch k.String() {
	case "up", "k", "ctrl+p":
		m.move(-1)
	case "down", "j", "ctrl+n", "tab":
		m.move(1)
	case "home":
		m.jump(0)
	case "end":
		m.jump(len(m.shown) - 1)
	case " ", "x":
		m.toggle(m.current())
	case "a":
		m.all()
	case "enter":
		if m.min > 0 && m.count() < m.min {
			m.note = fmt.Sprintf("Pick at least %d.", m.min)
			break
		}
		if m.max > 0 && m.count() > m.max {
			m.note = fmt.Sprintf("Pick at most %d.", m.max)
			break
		}
		m.done = true
		return m, tea.Quit
	case "esc":
		m.cancel()
		return m, tea.Quit
	}
	return m, nil
}

func (m *MultiSelectModel[T]) toggle(i int) {
	if i < 0 {
		return
	}
	if r := m.opts[i].Disabled; r != "" {
		m.note = r
		return
	}
	if !m.on[i] && m.max > 0 && m.count() >= m.max {
		m.note = fmt.Sprintf("Pick at most %d.", m.max)
		return
	}
	m.on[i] = !m.on[i]
}

// all checks every option, or none when all are checked already.
func (m *MultiSelectModel[T]) all() {
	enabled := 0
	every := true
	for i, o := range m.opts {
		if o.Disabled == "" {
			enabled++
			every = every && m.on[i]
		}
	}
	if !every && m.max > 0 && enabled > m.max {
		m.note = fmt.Sprintf("Pick at most %d.", m.max)
		return
	}
	for i, o := range m.opts {
		if o.Disabled == "" {
			m.on[i] = !every
		}
	}
}

func (m *MultiSelectModel[T]) chrome() int { return len(m.header()) + 6 + extra(m.opts, m.cw()-2) }

// View draws the list, or its one-line answer once done.
func (m *MultiSelectModel[T]) View() string {
	if m.done {
		return m.summary(m.answer())
	}
	w := m.cw()
	var body []string
	from, to := m.window(m.rows(&m.frame, m.chrome()))
	var prev *Option[T]
	for n := from; n < to; n++ {
		i := m.shown[n]
		o := m.opts[i]
		focused := n == m.cursor
		body = append(body, heading(o, prev, n == from)...)
		prev = &m.opts[i]
		box := "[ ]  "
		if m.on[i] {
			box = "[✓]  "
		}
		if o.Disabled != "" {
			box = theme.Muted(box)
		}
		lines := optionLine(o.Label, o.Detail, o.Disabled, focused, w-7)
		for j := range lines {
			if j == 0 {
				lines[j] = box + lines[j]
			} else {
				lines[j] = "     " + lines[j]
			}
		}
		body = append(body, row(lines, focused, w-2)...)
	}
	if pos := m.position(from, to); pos != "" {
		body = append(body, "  "+pos)
	}
	if i := m.current(); i >= 0 {
		body = append(body, helpLines(m.opts[i].Help, w-2)...)
	}
	if m.note != "" {
		body = append(body, "  "+theme.Warn(m.note))
	}
	keys := view.Keys{
		{Key: "↑↓", Does: "Move"}, {Key: "Space", Does: "Toggle"}, {Key: "a", Does: "All"},
		{Key: "Enter", Does: "Done", Primary: true}, {Key: "Esc", Does: "Cancel"},
	}
	return m.screen(body, keys)
}

// answer is the checked labels, or a count when they would not fit.
func (m *MultiSelectModel[T]) answer() string {
	if m.cancelled {
		return ""
	}
	var labels []string
	for i, on := range m.on {
		if on {
			labels = append(labels, m.opts[i].Label)
		}
	}
	s := strings.Join(labels, ", ")
	switch {
	case len(labels) == 0:
		return "none"
	case view.Width(s) > max(20, m.cw()-view.Width(m.title)-5):
		return fmt.Sprintf("%d selected", len(labels))
	}
	return s
}

// Done reports whether the list is finished or cancelled.
func (m *MultiSelectModel[T]) Done() bool { return m.done }

// Value is the checked options' values in option order, or ErrCancelled.
func (m *MultiSelectModel[T]) Value() ([]T, error) {
	if err := m.result(); err != nil {
		return nil, err
	}
	var out []T
	for i, on := range m.on {
		if on {
			out = append(out, m.opts[i].Value)
		}
	}
	return out, nil
}

func (m *MultiSelectModel[T]) question() string { return m.title }

func (m *MultiSelectModel[T]) unfinished() string {
	if m.note != "" {
		return m.note
	}
	return "not finished"
}

func (m *MultiSelectModel[T]) keys(step script.Step) ([]tea.Msg, error) {
	switch step.Kind {
	case script.Cancel:
		return []tea.Msg{key(tea.KeyEsc)}, nil
	case script.Check:
	default:
		return nil, wrongStep("Check()")
	}
	want := make([]bool, len(m.opts))
	for _, label := range step.Args {
		i, err := findLabel(m.opts, label)
		if err != nil {
			return nil, err
		}
		if r := m.opts[i].Disabled; r != "" {
			return nil, fmt.Errorf("%q is disabled: %s", label, r)
		}
		want[i] = true
	}
	n := 0
	for _, w := range want {
		if w {
			n++
		}
	}
	if m.max > 0 && n > m.max {
		return nil, fmt.Errorf("%d options asked for; Max is %d", n, m.max)
	}
	// Untick first, so Max never refuses a tick on the way.
	var keys []tea.Msg
	at := m.cursor
	for _, untick := range []bool{true, false} {
		for i := range m.opts {
			if want[i] == m.on[i] || m.on[i] != untick {
				continue
			}
			keys = append(keys, moves(at, i, len(m.opts))...)
			keys = append(keys, key(tea.KeySpace))
			at = i
		}
	}
	return append(keys, key(tea.KeyEnter)), nil
}

// moves are the Down presses from row at to row to, wrapping at the end.
func moves(at, to, n int) []tea.Msg {
	return repeat(tea.KeyDown, (to-at+n)%n)
}
