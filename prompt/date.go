package prompt

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/infracost/cliux/internal/paint"
	"github.com/infracost/cliux/internal/script"
	"github.com/infracost/cliux/theme"
	"github.com/infracost/cliux/view"
)

const dateLayout = "2006-01-02"

// Date picks a day: type it, or move through a calendar.
type Date struct {
	Title, Detail string
	Value         time.Time // today if zero
	Min, Max      time.Time // zero is no limit
}

// Run asks and returns the day, at midnight in Value's location.
func (d Date) Run(ctx context.Context) (time.Time, error) {
	m := d.Model()
	if err := run(ctx, m); err != nil {
		return time.Time{}, err
	}
	return m.Value()
}

// Model is the picker as a bubbletea model, to embed in a bigger program.
func (d Date) Model() *DateModel {
	v := d.Value
	if v.IsZero() {
		v = time.Now()
	}
	in := func(t time.Time) time.Time {
		if t.IsZero() {
			return t
		}
		return day(t.In(v.Location()))
	}
	m := &DateModel{frame: newFrame(d.Title, d.Detail), min: in(d.Min), max: in(d.Max)}
	m.cur = m.clamp(day(v))
	m.text = newText("YYYY-MM-DD", m.cur.Format(dateLayout), false, 10)
	return m
}

// DateModel is a running Date.
type DateModel struct {
	frame
	text     textinput.Model
	cur      time.Time
	min, max time.Time
	grid     bool // the calendar has focus, not the text box
	err      string
}

func day(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func (m *DateModel) clamp(t time.Time) time.Time {
	if !m.min.IsZero() && t.Before(m.min) {
		return m.min
	}
	if !m.max.IsZero() && t.After(m.max) {
		return m.max
	}
	return t
}

func (m *DateModel) inRange(t time.Time) bool { return m.clamp(t).Equal(t) }

// Init starts the cursor blinking.
func (m *DateModel) Init() tea.Cmd { return textinput.Blink }

func (m *DateModel) moveTo(t time.Time) {
	m.cur = m.clamp(t)
	m.text.SetValue(m.cur.Format(dateLayout))
}

// Update handles a key or a resize.
func (m *DateModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.done {
		return m, nil
	}
	if ok, cmd := m.common(msg); ok {
		return m, cmd
	}
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		var cmd tea.Cmd
		m.text, cmd = m.text.Update(msg)
		return m, cmd
	}
	m.err = ""
	switch k.Type {
	case tea.KeyEsc:
		m.cancel()
		return m, tea.Quit
	case tea.KeyTab, tea.KeyShiftTab:
		if !m.grid {
			if t, err := m.parse(); err == nil {
				m.moveTo(t)
			} else {
				m.moveTo(m.cur)
			}
		}
		m.grid = !m.grid
		return m, nil
	case tea.KeyEnter:
		if m.grid {
			m.done = true
			return m, tea.Quit
		}
		t, err := m.parse()
		if err != nil {
			m.err = err.Error()
			return m, nil
		}
		m.cur, m.done = t, true
		return m, tea.Quit
	}
	if m.grid {
		switch k.String() {
		case "left", "h":
			m.moveTo(m.cur.AddDate(0, 0, -1))
		case "right", "l":
			m.moveTo(m.cur.AddDate(0, 0, 1))
		case "up", "k":
			m.moveTo(m.cur.AddDate(0, 0, -7))
		case "down", "j":
			m.moveTo(m.cur.AddDate(0, 0, 7))
		case "pgup":
			m.moveTo(m.cur.AddDate(0, -1, 0))
		case "pgdown":
			m.moveTo(m.cur.AddDate(0, 1, 0))
		case "t":
			m.moveTo(day(time.Now().In(m.cur.Location())))
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.text, cmd = m.text.Update(msg)
	if t, err := m.parse(); err == nil {
		m.cur = t
	}
	return m, cmd
}

func (m *DateModel) parse() (time.Time, error) {
	s := strings.TrimSpace(m.text.Value())
	t, err := time.ParseInLocation(dateLayout, s, m.cur.Location())
	if err != nil {
		return time.Time{}, errors.New("Type a date as YYYY-MM-DD.")
	}
	if !m.inRange(t) {
		return time.Time{}, m.rangeErr()
	}
	return t, nil
}

func (m *DateModel) rangeErr() error {
	switch {
	case !m.min.IsZero() && !m.max.IsZero():
		return fmt.Errorf("Pick a day from %s to %s.", m.min.Format(dateLayout), m.max.Format(dateLayout))
	case !m.min.IsZero():
		return fmt.Errorf("Pick a day on or after %s.", m.min.Format(dateLayout))
	}
	return fmt.Errorf("Pick a day on or before %s.", m.max.Format(dateLayout))
}

// calendar is the month around cur, Monday first.
func (m *DateModel) calendar() []string {
	first := time.Date(m.cur.Year(), m.cur.Month(), 1, 0, 0, 0, 0, m.cur.Location())
	today := day(time.Now().In(m.cur.Location()))
	lines := []string{" " + theme.Bold(first.Format("January 2006")), " " + theme.Muted("Mo Tu We Th Fr Sa Su")}
	lead := (int(first.Weekday()) + 6) % 7
	cells := make([]string, lead)
	for i := range cells {
		cells[i] = "  "
	}
	for d := first; d.Month() == first.Month(); d = d.AddDate(0, 0, 1) {
		label := fmt.Sprintf("%2d", d.Day())
		switch {
		case d.Equal(m.cur) && m.grid:
			if paint.Enabled() {
				c := theme.Colors()
				label = paint.Bg(string(c.Accent), paint.Fg(string(c.OnAccent), paint.Bold(label)))
			} else {
				label = "\x00" + label
			}
		case d.Equal(m.cur):
			label = theme.Bold(theme.Accented(label))
		case !m.inRange(d):
			label = theme.Dim(theme.Muted(label))
		case d.Equal(today):
			label = theme.Info(label)
		}
		cells = append(cells, label)
	}
	for i := 0; i < len(cells); i += 7 {
		line := " " + strings.Join(cells[i:min(i+7, len(cells))], " ") + " "
		// With no color, brackets in the gaps either side mark the day.
		if at := strings.Index(line, " \x00"); at >= 0 {
			line = line[:at] + "[" + line[at+2:at+4] + "]" + line[at+5:]
		}
		lines = append(lines, strings.TrimRight(line, " "))
	}
	return lines
}

// View draws the picker, or its one-line answer once done.
func (m *DateModel) View() string {
	if m.done {
		if m.cancelled {
			return m.summary("")
		}
		return m.summary(m.cur.Format("Mon 2 Jan 2006"))
	}
	w := m.cw()
	body := row([]string{m.text.View()}, !m.grid, w-2)
	if m.err != "" {
		body = append(body, view.Indent(view.Wrap(view.Mark(view.Failed)+"  "+theme.Fail(m.err), w-2), 2))
	}
	body = append(body, "")
	body = append(body, row(m.calendar(), m.grid, 20)...)
	keys := view.Keys{{Key: "Tab", Does: "Calendar"}, {Key: "Enter", Does: "Pick", Primary: true}, {Key: "Esc", Does: "Cancel"}}
	if m.grid {
		keys = view.Keys{
			{Key: "←→", Does: "Day"}, {Key: "↑↓", Does: "Week"}, {Key: "PgUp/PgDn", Does: "Month"},
			{Key: "t", Does: "Today"}, {Key: "Tab", Does: "Type"},
			{Key: "Enter", Does: "Pick", Primary: true}, {Key: "Esc", Does: "Cancel"},
		}
	}
	return m.screen(body, keys)
}

// Done reports whether a day is picked or the picker cancelled.
func (m *DateModel) Done() bool { return m.done }

// Value is the picked day, or ErrCancelled.
func (m *DateModel) Value() (time.Time, error) {
	if err := m.result(); err != nil {
		return time.Time{}, err
	}
	return m.cur, nil
}

func (m *DateModel) question() string { return m.title }

func (m *DateModel) unfinished() string {
	if m.err != "" {
		return m.err
	}
	return "not picked"
}

func (m *DateModel) keys(step script.Step) ([]tea.Msg, error) {
	switch step.Kind {
	case script.Cancel:
		return []tea.Msg{key(tea.KeyEsc)}, nil
	case script.Type:
	default:
		return nil, wrongStep("Type() with YYYY-MM-DD")
	}
	keys := []tea.Msg{key(tea.KeyCtrlE), key(tea.KeyCtrlU)}
	keys = append(keys, runes(strings.Join(step.Args, ""))...)
	return append(keys, key(tea.KeyEnter)), nil
}
