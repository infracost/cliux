// Package prompt asks questions in the terminal: Confirm, Select,
// MultiSelect, Input and Date. With no terminal, every prompt returns
// ErrNotInteractive and draws nothing.
package prompt

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/infracost/cliux/internal/fit"
	"github.com/infracost/cliux/internal/live"
	"github.com/infracost/cliux/internal/paint"
	"github.com/infracost/cliux/internal/script"
	"github.com/infracost/cliux/internal/tty"
	"github.com/infracost/cliux/term"
	"github.com/infracost/cliux/theme"
	"github.com/infracost/cliux/view"
)

// The errors a prompt returns instead of an answer.
var (
	ErrNotInteractive = errors.New("cliux: no terminal")
	ErrCancelled      = errors.New("cliux: cancelled") // Esc or Ctrl+C
)

var errUnanswered = errors.New("cliux: not answered yet")

// Option is one row of a Select or MultiSelect.
type Option[T any] struct {
	Label, Detail string
	Value         T
	Disabled      string // non-empty: muted, cannot be picked, shows this reason
	Group         string // a muted heading above each run of options in this group; ungrouped options after a group get a blank line
	Help          string // shown under the list while this option has the cursor
}

// Strings is an option for each string, its label and value the same.
func Strings(s ...string) []Option[string] {
	opts := make([]Option[string], len(s))
	for i, v := range s {
		opts[i] = Option[string]{Label: v, Value: v}
	}
	return opts
}

// OptionsOf is an option for each item, labelled by label.
func OptionsOf[T any](items []T, label func(T) string) []Option[T] {
	opts := make([]Option[T], len(items))
	for i, v := range items {
		opts[i] = Option[T]{Label: label(v), Value: v}
	}
	return opts
}

// frame is what every prompt shares: its question, the screen size, and
// how it ended.
type frame struct {
	title, detail string
	width, height int
	done          bool
	cancelled     bool
}

func newFrame(title, detail string) frame {
	w, h := tty.Size()
	return frame{title: title, detail: detail, width: w, height: h}
}

// cw is the width content is set at, inside a two-column gutter.
func (f *frame) cw() int { return max(16, min(f.width-4, 72)) }

// common handles the keys and messages every prompt treats the same. It
// reports true when it used msg.
func (f *frame) common(msg tea.Msg) (bool, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		f.width, f.height = msg.Width, msg.Height
		return true, nil
	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			f.cancel()
			return true, tea.Quit
		}
	}
	return false, nil
}

func (f *frame) cancel() { f.done, f.cancelled = true, true }

func (f *frame) result() error {
	switch {
	case f.cancelled:
		return ErrCancelled
	case !f.done:
		return errUnanswered
	}
	return nil
}

// header is the title and detail, wrapped.
func (f *frame) header() []string {
	var lines []string
	if f.title != "" {
		lines = append(lines, strings.Split(view.Wrap(theme.Bold(f.title), f.cw()), "\n")...)
	}
	if f.detail != "" {
		lines = append(lines, strings.Split(view.Wrap(theme.Muted(f.detail), f.cw()), "\n")...)
	}
	return lines
}

// screen sets the body and the key help in the gutter, under the header.
func (f *frame) screen(body []string, keys view.Keys) string {
	lines := f.header()
	if len(lines) > 0 {
		lines = append(lines, "")
	}
	lines = append(lines, body...)
	lines = append(lines, "", view.Rule(f.cw()), keys.Render(f.cw()))
	return view.Indent(strings.Join(lines, "\n"), 2) + "\n"
}

// summary is the one line a prompt leaves once answered.
func (f *frame) summary(answer string) string {
	if f.cancelled {
		return "  " + view.Mark(view.Dismissed) + "  " + theme.Muted(f.title) + "\n"
	}
	line := "  " + view.Mark(view.Done) + "  " + f.title
	if answer != "" {
		line += "  " + theme.Accented(answer)
	}
	return line + "\n"
}

// row sets lines in a gutter. The focused row sits on the band from the
// gutter to the right edge, the accent bar marking its start.
func row(lines []string, focused bool, width int) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		if !focused {
			out[i] = "  " + l
			continue
		}
		if !paint.Enabled() {
			out[i] = "▌ " + l
			continue
		}
		c := theme.Colors()
		l += strings.Repeat(" ", max(0, width-view.Width(l)))
		out[i] = paint.Bg(string(c.Band), theme.Accented("▌")+" "+l)
	}
	return out
}

// model is what run drives.
type model interface {
	tea.Model
	Done() bool
	// keys turns a scripted step into the keys a person would press.
	keys(step script.Step) ([]tea.Msg, error)
	question() string
	// unfinished says why a scripted answer did not end the prompt.
	unfinished() string
}

// run asks m: by script, on the terminal, or not at all.
func run(ctx context.Context, m model) error {
	if s := script.From(ctx); s != nil {
		return play(ctx, s, m)
	}
	if !term.Interactive() {
		return ErrNotInteractive
	}
	return show(ctx, m, nil)
}

// show runs m on the terminal. feed, if set, sends it keys.
func show(ctx context.Context, m model, feed func(*tea.Program)) error {
	sp := live.From(ctx)
	if sp == nil {
		sp = live.Active()
	}
	if sp != nil {
		sp.Pause()
		defer sp.Resume()
	}
	p := tea.NewProgram(fitted{m}, tea.WithOutput(os.Stderr), tea.WithContext(ctx))
	if feed != nil {
		go feed(p)
	}
	if _, err := p.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("cliux: %w", err)
	}
	return nil
}

// play answers m with the script's next step: through the model with no
// terminal, or typed out on screen when the script has a pace and there is
// a terminal to show it on.
func play(ctx context.Context, s *script.Script, m model) error {
	step, ok := s.Next()
	if !ok {
		return fmt.Errorf("prompttest: no answer left for %q", m.question())
	}
	keys, err := m.keys(step)
	if err != nil {
		return fmt.Errorf("prompttest: %q: %w", m.question(), err)
	}
	if s.Delay > 0 && term.Interactive() {
		err := show(ctx, m, func(p *tea.Program) {
			for _, k := range keys {
				time.Sleep(s.Delay)
				p.Send(k)
			}
			time.Sleep(2 * s.Delay)
			p.Send(stopMsg{})
		})
		if err == nil && !m.Done() {
			return fmt.Errorf("prompttest: %q: answer not accepted: %s", m.question(), m.unfinished())
		}
		return err
	}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	for _, k := range keys {
		m.Update(k)
	}
	if !m.Done() {
		return fmt.Errorf("prompttest: %q: answer not accepted: %s", m.question(), m.unfinished())
	}
	return nil
}

// fitted fits a model's view to stderr's colors.
type fitted struct{ m tea.Model }

func (f fitted) Init() tea.Cmd { return f.m.Init() }

// stopMsg ends a played prompt whose answer was not accepted.
type stopMsg struct{}

func (f fitted) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(stopMsg); ok {
		return f, tea.Quit
	}
	m, cmd := f.m.Update(msg)
	return fitted{m}, cmd
}

func (f fitted) View() string { return fit.Stderr.String(f.m.View()) }

func key(t tea.KeyType) tea.Msg { return tea.KeyMsg{Type: t} }

func runes(s string) []tea.Msg {
	var out []tea.Msg
	for _, r := range s {
		out = append(out, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	return out
}

func repeat(t tea.KeyType, n int) []tea.Msg {
	out := make([]tea.Msg, 0, n)
	for range n {
		out = append(out, key(t))
	}
	return out
}

// findLabel is the index of the option labelled label.
func findLabel[T any](opts []Option[T], label string) (int, error) {
	label = ansi.Strip(label)
	for i, o := range opts {
		if ansi.Strip(o.Label) == label {
			return i, nil
		}
	}
	for i, o := range opts {
		if strings.EqualFold(ansi.Strip(o.Label), label) {
			return i, nil
		}
	}
	return 0, fmt.Errorf("no option labelled %q", label)
}

func wrongStep(want string) error { return fmt.Errorf("this prompt takes %s", want) }
