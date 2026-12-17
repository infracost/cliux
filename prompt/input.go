package prompt

import (
	"context"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/infracost/cliux/internal/script"
	"github.com/infracost/cliux/theme"
	"github.com/infracost/cliux/view"
)

// Input reads one line of text.
type Input struct {
	Title, Detail string
	Placeholder   string
	Value         string             // starts in the box; shown as "now: …" too
	Masked        bool               // for secrets
	Limit         int                // characters; 0 is no limit
	Validate      func(string) error // its error shows under the line
}

// Run asks and returns the text, trimmed of spaces at either end.
func (i Input) Run(ctx context.Context) (string, error) {
	m := i.Model()
	if err := run(ctx, m); err != nil {
		return "", err
	}
	return m.Value()
}

// Model is the line as a bubbletea model, to embed in a bigger program.
func (i Input) Model() *InputModel {
	return &InputModel{
		frame:    newFrame(i.Title, i.Detail),
		text:     newText(i.Placeholder, i.Value, i.Masked, i.Limit),
		now:      i.Value,
		masked:   i.Masked,
		validate: i.Validate,
	}
}

// InputModel is a running Input.
type InputModel struct {
	frame
	text     textinput.Model
	now      string
	masked   bool
	validate func(string) error
	err      string
}

// Init starts the cursor blinking.
func (m *InputModel) Init() tea.Cmd { return textinput.Blink }

// Update handles a key or a resize.
func (m *InputModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.done {
		return m, nil
	}
	if ok, cmd := m.common(msg); ok {
		return m, cmd
	}
	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.Type {
		case tea.KeyEnter:
			if m.validate != nil {
				if err := m.validate(m.value()); err != nil {
					m.err = err.Error()
					return m, nil
				}
			}
			m.done = true
			return m, tea.Quit
		case tea.KeyEsc:
			m.cancel()
			return m, tea.Quit
		}
		m.err = ""
	}
	var cmd tea.Cmd
	m.text, cmd = m.text.Update(msg)
	return m, cmd
}

func (m *InputModel) value() string { return strings.TrimSpace(m.text.Value()) }

// View draws the line, or its one-line answer once done.
func (m *InputModel) View() string {
	if m.done {
		return m.summary(m.answer())
	}
	w := m.cw()
	m.text.Width = max(1, w-5)
	body := row([]string{m.text.View()}, true, w-2)
	if m.now != "" {
		now := m.now
		if m.masked {
			now = "set"
		}
		body = append(body, "  "+theme.Muted("now: "+now))
	}
	if m.err != "" {
		body = append(body, view.Indent(view.Wrap(view.Mark(view.Failed)+"  "+theme.Fail(m.err), w-2), 2))
	}
	keys := view.Keys{{Key: "Enter", Does: "Submit", Primary: true}, {Key: "Esc", Does: "Cancel"}}
	return m.screen(body, keys)
}

func (m *InputModel) answer() string {
	switch {
	case m.cancelled:
		return ""
	case m.value() == "":
		return theme.Muted("empty")
	case m.masked:
		return "••••••"
	}
	return m.value()
}

// Done reports whether the line is submitted or cancelled.
func (m *InputModel) Done() bool { return m.done }

// Value is the text, trimmed, or ErrCancelled.
func (m *InputModel) Value() (string, error) {
	if err := m.result(); err != nil {
		return "", err
	}
	return m.value(), nil
}

func (m *InputModel) question() string { return m.title }

func (m *InputModel) unfinished() string {
	if m.err != "" {
		return m.err
	}
	return "not submitted"
}

func (m *InputModel) keys(step script.Step) ([]tea.Msg, error) {
	switch step.Kind {
	case script.Cancel:
		return []tea.Msg{key(tea.KeyEsc)}, nil
	case script.Type:
	default:
		return nil, wrongStep("Type()")
	}
	keys := []tea.Msg{key(tea.KeyCtrlE), key(tea.KeyCtrlU)}
	keys = append(keys, runes(strings.Join(step.Args, ""))...)
	return append(keys, key(tea.KeyEnter)), nil
}
