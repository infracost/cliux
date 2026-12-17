// Package spinner shows a spinner on stderr while work runs.
package spinner

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/infracost/cliux/internal/fit"
	"github.com/infracost/cliux/internal/live"
	"github.com/infracost/cliux/theme"
	"github.com/infracost/cliux/view"
)

// Spinner is a title shown with a spinner while work runs.
type Spinner struct {
	Title  string
	Done   string // printed as "✓ Done" on success; nothing if empty
	Failed string // printed as "✗ Failed" on error; Title if empty
}

// Run runs work with the spinner on stderr and returns its error. work gets
// a ctx that carries the spinner. Without a terminal, work runs and nothing
// prints.
func (s Spinner) Run(ctx context.Context, work func(ctx context.Context) error) error {
	if parent := live.From(ctx); parent != nil {
		return s.nested(ctx, parent, work)
	}
	if parent := live.Active(); parent != nil {
		return s.nested(live.With(ctx, parent), parent, work)
	}
	if !fit.Stderr.Terminal() {
		return work(ctx)
	}

	m := &model{title: s.Title}
	m.spin = spinner.New(spinner.WithSpinner(spinner.Dot))
	p := tea.NewProgram(m,
		tea.WithOutput(os.Stderr),
		tea.WithInput(&bytes.Buffer{}),
		tea.WithoutSignalHandler(),
	)
	sp := live.NewSpinner(p, s.Title)
	m.sp = sp
	stop := live.Start(sp)
	defer stop()

	var (
		werr error
		wg   sync.WaitGroup
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer p.Send(doneMsg{})
		werr = work(live.With(ctx, sp))
	}()
	if _, err := p.Run(); err != nil {
		wg.Wait()
		return fmt.Errorf("spinner: %w", err)
	}
	wg.Wait()
	stop()
	if line := s.result(werr); line != "" {
		_, _ = fit.Stderr.Write([]byte(line + "\n"))
	}
	return werr
}

// nested runs work under a spinner that is already on screen: its title
// shows for the length of work, then the parent's comes back.
func (s Spinner) nested(ctx context.Context, parent *live.Spinner, work func(context.Context) error) error {
	prev := parent.Title()
	if s.Title != "" {
		parent.SetTitle(s.Title)
	}
	err := work(ctx)
	parent.SetTitle(prev)
	if line := s.result(err); line != "" {
		parent.Println(fit.Stderr.String(line))
	}
	return err
}

func (s Spinner) result(err error) string {
	if err != nil {
		msg := s.Failed
		if msg == "" {
			msg = s.Title
		}
		if msg == "" {
			return ""
		}
		return "  " + view.Mark(view.Failed) + "  " + msg
	}
	if s.Done == "" {
		return ""
	}
	return "  " + view.Mark(view.Done) + "  " + s.Done
}

// SetTitle changes the title of the spinner on ctx. It does nothing outside
// a spinner.
func SetTitle(ctx context.Context, title string) {
	if sp := live.From(ctx); sp != nil {
		sp.SetTitle(title)
	}
}

type doneMsg struct{}

type model struct {
	spin  spinner.Model
	title string
	sp    *live.Spinner
	done  bool
}

func (m *model) Init() tea.Cmd { return m.spin.Tick }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case doneMsg:
		m.done = true
		return m, tea.Quit
	case live.TitleMsg:
		m.title = string(msg)
		return m, nil
	}
	var cmd tea.Cmd
	m.spin, cmd = m.spin.Update(msg)
	return m, cmd
}

func (m *model) View() string {
	if m.done {
		return ""
	}
	return fit.Stderr.String("  " + theme.Brand(m.spin.View()) + " " + m.title)
}
