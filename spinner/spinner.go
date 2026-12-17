// Package spinner shows a spinner on stderr while work runs.
package spinner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"sync"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/infracost/cliux/internal/fit"
	"github.com/infracost/cliux/internal/live"
	"github.com/infracost/cliux/prompt"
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
// prints. Ctrl+C cancels work's ctx and returns prompt.ErrCancelled at once.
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
	// Only SIGINT is caught, so the program can restore the cursor. SIGTERM
	// keeps its default and ends the process.
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt)
	defer signal.Stop(sigs)
	quit := make(chan struct{})
	defer close(quit)
	go func() {
		select {
		case <-sigs:
			p.Send(tea.InterruptMsg{})
		case <-quit:
		}
	}()
	sp := live.NewSpinner(p, s.Title)
	m.sp = sp
	stop := live.Start(sp)
	defer stop()

	wctx, cancel := context.WithCancel(live.With(ctx, sp))
	defer cancel()
	var (
		werr error
		wg   sync.WaitGroup
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer p.Send(doneMsg{})
		werr = work(wctx)
	}()
	if _, err := p.Run(); err != nil {
		// work gets a cancelled ctx; it is not waited for.
		cancel()
		if errors.Is(err, tea.ErrInterrupted) {
			// Bubble Tea leaves the last frame on screen.
			_, _ = os.Stderr.WriteString("\r\x1b[2K")
			return prompt.ErrCancelled
		}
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

// printedMsg says the line in flight has printed.
type printedMsg struct{}

type model struct {
	spin  spinner.Model
	title string
	sp    *live.Spinner
	done  bool
	// finishing: work has returned; quit once every line has printed.
	finishing bool
	// queue holds lines to print above the spinner. Commands run
	// concurrently, so lines go one at a time to keep their order.
	queue    []string
	printing bool
}

func (m *model) printNext() tea.Cmd {
	if m.printing || len(m.queue) == 0 {
		return nil
	}
	line := m.queue[0]
	m.queue = m.queue[1:]
	m.printing = true
	return tea.Sequence(tea.Println(line), func() tea.Msg { return printedMsg{} })
}

func (m *model) quitWhenDrained() tea.Cmd {
	if !m.finishing || m.printing || len(m.queue) > 0 {
		return nil
	}
	m.done = true
	return tea.Quit
}

func (m *model) Init() tea.Cmd { return m.spin.Tick }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case doneMsg:
		m.finishing = true
		return m, m.quitWhenDrained()
	case live.TitleMsg:
		m.title = string(msg)
		return m, nil
	case live.PrintMsg:
		m.queue = append(m.queue, string(msg))
		return m, m.printNext()
	case printedMsg:
		m.printing = false
		if cmd := m.printNext(); cmd != nil {
			return m, cmd
		}
		return m, m.quitWhenDrained()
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
