package prompt

import (
	"context"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/infracost/cliux/internal/script"
	"github.com/infracost/cliux/theme"
	"github.com/infracost/cliux/view"
)

// Select picks one option from a list. Past 10 options, typing filters it.
type Select[T any] struct {
	Title, Detail string
	Options       []Option[T]
	Selected      int // the option the cursor starts on
	Height        int // rows before scrolling; fits the terminal if 0
}

// Run asks and returns the picked option's value.
func (s Select[T]) Run(ctx context.Context) (T, error) {
	m := s.Model()
	if err := run(ctx, m); err != nil {
		var zero T
		return zero, err
	}
	return m.Value()
}

// Model is the list as a bubbletea model, to embed in a bigger program.
func (s Select[T]) Model() *SelectModel[T] {
	m := &SelectModel[T]{frame: newFrame(s.Title, s.Detail), opts: s.Options}
	m.list = newList(len(s.Options), s.Height, len(s.Options) > filterAfter)
	m.list.focus(s.Selected)
	return m
}

// SelectModel is a running Select.
type SelectModel[T any] struct {
	frame
	list
	opts   []Option[T]
	picked int
	note   string
}

// Init starts the model.
func (m *SelectModel[T]) Init() tea.Cmd { return nil }

func (m *SelectModel[T]) label(i int) string { return m.opts[i].Label }

// Update handles a key or a resize.
func (m *SelectModel[T]) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
	switch k.Type {
	case tea.KeyUp, tea.KeyCtrlP:
		m.move(-1)
	case tea.KeyDown, tea.KeyCtrlN, tea.KeyTab:
		m.move(1)
	case tea.KeyHome:
		m.jump(0)
	case tea.KeyEnd:
		m.jump(len(m.shown) - 1)
	case tea.KeyPgUp:
		m.jump(m.cursor - m.rows(&m.frame, m.chrome()))
	case tea.KeyPgDown:
		m.jump(m.cursor + m.rows(&m.frame, m.chrome()))
	case tea.KeyEnter:
		i := m.current()
		if i < 0 {
			break
		}
		if r := m.opts[i].Disabled; r != "" {
			m.note = r
			break
		}
		m.picked, m.done = i, true
		return m, tea.Quit
	case tea.KeyEsc:
		if m.filter != "" {
			m.filter = ""
			m.refilter(m.label)
			break
		}
		m.cancel()
		return m, tea.Quit
	case tea.KeyBackspace:
		if m.filtering && m.filter != "" {
			r := []rune(m.filter)
			m.filter = string(r[:len(r)-1])
			m.refilter(m.label)
		}
	case tea.KeyRunes, tea.KeySpace:
		if m.filtering {
			m.filter += string(k.Runes)
			m.refilter(m.label)
		} else {
			switch k.String() {
			case "k":
				m.move(-1)
			case "j":
				m.move(1)
			}
		}
	}
	return m, nil
}

// chrome is the lines around the rows.
func (m *SelectModel[T]) chrome() int {
	n := len(m.header()) + 6 + extra(m.opts, m.cw()-2)
	if m.filtering {
		n += 2
	}
	return n
}

// View draws the list, or its one-line answer once done.
func (m *SelectModel[T]) View() string {
	if m.done {
		if m.cancelled {
			return m.summary("")
		}
		return m.summary(m.opts[m.picked].Label)
	}
	w := m.cw()
	var body []string
	if m.filtering {
		body = append(body, "  "+m.filterLine(), "")
	}
	from, to := m.window(m.rows(&m.frame, m.chrome()))
	var prev *Option[T]
	for n := from; n < to; n++ {
		i := m.shown[n]
		o := m.opts[i]
		focused := n == m.cursor
		body = append(body, heading(o, prev, n == from)...)
		body = append(body, row(optionLine(o.Label, o.Detail, o.Disabled, focused, w-2), focused, w-2)...)
		prev = &m.opts[i]
	}
	if len(m.shown) == 0 {
		body = append(body, "  "+theme.Muted("No matches"))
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
	keys := view.Keys{{Key: "↑↓", Does: "Move"}, {Key: "Enter", Does: "Select", Primary: true}, {Key: "Esc", Does: "Cancel"}}
	return m.screen(body, keys)
}

// Done reports whether an option is picked or the list cancelled.
func (m *SelectModel[T]) Done() bool { return m.done }

// Value is the picked option's value, or ErrCancelled.
func (m *SelectModel[T]) Value() (T, error) {
	var zero T
	if err := m.result(); err != nil {
		return zero, err
	}
	return m.opts[m.picked].Value, nil
}

func (m *SelectModel[T]) question() string { return m.title }

func (m *SelectModel[T]) unfinished() string {
	if m.note != "" {
		return m.note
	}
	return "nothing picked"
}

func (m *SelectModel[T]) keys(step script.Step) ([]tea.Msg, error) {
	switch step.Kind {
	case script.Cancel:
		return []tea.Msg{key(tea.KeyEsc)}, nil
	case script.Pick:
	default:
		return nil, wrongStep("Pick()")
	}
	if len(step.Args) != 1 {
		return nil, wrongStep("one label")
	}
	i, err := findLabel(m.opts, step.Args[0])
	if err != nil {
		return nil, err
	}
	var keys []tea.Msg
	if m.filtering {
		plain := ansi.Strip(m.opts[i].Label)
		keys = append(keys, runes(plain)...)
		// Labels that hold this one stay in the list: step down past them.
		f := strings.ToLower(plain)
		for j := range i {
			if strings.Contains(strings.ToLower(ansi.Strip(m.opts[j].Label)), f) {
				keys = append(keys, key(tea.KeyDown))
			}
		}
		return append(keys, key(tea.KeyEnter)), nil
	}
	n := (i - m.cursor + len(m.shown)) % len(m.shown)
	keys = append(keys, repeat(tea.KeyDown, n)...)
	return append(keys, key(tea.KeyEnter)), nil
}
