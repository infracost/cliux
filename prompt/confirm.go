package prompt

import (
	"context"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/infracost/cliux/internal/script"
	"github.com/infracost/cliux/view"
)

// Confirm asks a yes or no question.
type Confirm struct {
	Title, Detail string
	Yes, No       string // labels; "Yes" and "No" if empty
	Default       bool   // the answer Enter gives; false is No
}

// Run asks the question and returns the answer.
func (c Confirm) Run(ctx context.Context) (bool, error) {
	m := c.Model()
	if err := run(ctx, m); err != nil {
		return false, err
	}
	return m.Value()
}

// Model is the question as a bubbletea model, to embed in a bigger program.
func (c Confirm) Model() *ConfirmModel {
	m := &ConfirmModel{frame: newFrame(c.Title, c.Detail), yes: c.Yes, no: c.No, choice: c.Default}
	if m.yes == "" {
		m.yes = "Yes"
	}
	if m.no == "" {
		m.no = "No"
	}
	// JetBrains terminals drop side-by-side buttons' redraws, so the
	// answers go one per row there.
	m.rows = strings.Contains(os.Getenv("TERMINAL_EMULATOR"), "JetBrains")
	return m
}

// ConfirmModel is a running Confirm.
type ConfirmModel struct {
	frame
	yes, no string
	choice  bool
	rows    bool
}

// Init starts the model.
func (m *ConfirmModel) Init() tea.Cmd { return nil }

// Update handles a key or a resize.
func (m *ConfirmModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
	switch k.String() {
	case "y", "Y":
		m.choice, m.done = true, true
	case "n", "N":
		m.choice, m.done = false, true
	case "left", "right", "up", "down", "tab", "shift+tab", "h", "l", "j", "k":
		m.choice = !m.choice
	case "enter":
		m.done = true
	case "esc":
		m.cancel()
	}
	if m.done {
		return m, tea.Quit
	}
	return m, nil
}

// View draws the question, or its one-line answer once done.
func (m *ConfirmModel) View() string {
	if m.done {
		answer := m.no
		if m.choice {
			answer = m.yes
		}
		return m.summary(answer)
	}
	var body []string
	if m.rows {
		body = append(body, row([]string{m.yes}, m.choice, m.cw())...)
		body = append(body, row([]string{m.no}, !m.choice, m.cw())...)
	} else {
		button := func(label string, on bool) string {
			if on {
				return view.Keycap(label, true)
			}
			return " " + label + " "
		}
		body = append(body, button(m.yes, m.choice)+"  "+button(m.no, !m.choice))
	}
	keys := view.Keys{
		{Key: "y", Does: m.yes}, {Key: "n", Does: m.no},
		{Key: "Enter", Does: "Confirm", Primary: true}, {Key: "Esc", Does: "Cancel"},
	}
	return m.screen(body, keys)
}

// Done reports whether the question is answered or cancelled.
func (m *ConfirmModel) Done() bool { return m.done }

// Value is the answer, or ErrCancelled.
func (m *ConfirmModel) Value() (bool, error) {
	if err := m.result(); err != nil {
		return false, err
	}
	return m.choice, nil
}

func (m *ConfirmModel) question() string   { return m.title }
func (m *ConfirmModel) unfinished() string { return "" }

func (m *ConfirmModel) keys(step script.Step) ([]tea.Msg, error) {
	switch step.Kind {
	case script.Yes:
		return runes("y"), nil
	case script.No:
		return runes("n"), nil
	case script.Cancel:
		return []tea.Msg{key(tea.KeyEsc)}, nil
	}
	return nil, wrongStep("Yes() or No()")
}
