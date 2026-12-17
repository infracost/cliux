package prompt_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/infracost/cliux/internal/golden"
	"github.com/infracost/cliux/prompt"
	"github.com/infracost/cliux/prompt/prompttest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func press(m tea.Model, keys ...string) {
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	for _, k := range keys {
		var msg tea.KeyMsg
		switch k {
		case "up":
			msg = tea.KeyMsg{Type: tea.KeyUp}
		case "down":
			msg = tea.KeyMsg{Type: tea.KeyDown}
		case "left":
			msg = tea.KeyMsg{Type: tea.KeyLeft}
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		case "space":
			msg = tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}
		case "tab":
			msg = tea.KeyMsg{Type: tea.KeyTab}
		case "backspace":
			msg = tea.KeyMsg{Type: tea.KeyBackspace}
		default:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		}
		m.Update(msg)
	}
}

// With no terminal and no script, every prompt says so and draws nothing.
func TestNoTerminal(t *testing.T) {
	ctx := context.Background()
	_, err := prompt.Confirm{Title: "Sure?"}.Run(ctx)
	assert.ErrorIs(t, err, prompt.ErrNotInteractive)
	_, err = prompt.Select[string]{Title: "Pick", Options: prompt.Strings("a")}.Run(ctx)
	assert.ErrorIs(t, err, prompt.ErrNotInteractive)
	_, err = prompt.MultiSelect[string]{Title: "Pick", Options: prompt.Strings("a")}.Run(ctx)
	assert.ErrorIs(t, err, prompt.ErrNotInteractive)
	_, err = prompt.Input{Title: "Name"}.Run(ctx)
	assert.ErrorIs(t, err, prompt.ErrNotInteractive)
	_, err = prompt.Date{Title: "When"}.Run(ctx)
	assert.ErrorIs(t, err, prompt.ErrNotInteractive)
}

func TestConfirm(t *testing.T) {
	for _, tc := range []struct {
		name string
		def  bool
		keys []string
		want bool
	}{
		{"enter takes the default no", false, []string{"enter"}, false},
		{"enter takes the default yes", true, []string{"enter"}, true},
		{"y answers yes", false, []string{"y"}, true},
		{"n answers no", true, []string{"n"}, false},
		{"arrow flips", false, []string{"left", "enter"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := prompt.Confirm{Title: "Deploy?", Default: tc.def}.Model()
			press(m, tc.keys...)
			require.True(t, m.Done())
			got, err := m.Value()
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
	m := prompt.Confirm{Title: "Deploy?"}.Model()
	press(m, "esc")
	_, err := m.Value()
	assert.ErrorIs(t, err, prompt.ErrCancelled)
}

func TestSelect(t *testing.T) {
	opts := prompt.Strings("us-east-1", "eu-west-1", "eu-west-2")
	opts[1].Disabled = "No access"
	m := prompt.Select[string]{Title: "Region", Options: opts}.Model()
	press(m, "down", "enter")
	assert.False(t, m.Done(), "a disabled option cannot be picked")
	press(m, "down", "enter")
	got, err := m.Value()
	require.NoError(t, err)
	assert.Equal(t, "eu-west-2", got)

	m = prompt.Select[string]{Options: opts, Selected: 2}.Model()
	press(m, "enter")
	got, _ = m.Value()
	assert.Equal(t, "eu-west-2", got)
}

func TestSelectFiltersPastTen(t *testing.T) {
	var labels []string
	for i := range 20 {
		labels = append(labels, fmt.Sprintf("item %02d", i))
	}
	m := prompt.Select[string]{Title: "Item", Options: prompt.Strings(labels...)}.Model()
	press(m, "1", "7", "enter")
	got, err := m.Value()
	require.NoError(t, err)
	assert.Equal(t, "item 17", got)

	m = prompt.Select[string]{Title: "Item", Options: prompt.Strings(labels...)}.Model()
	press(m, "z", "z", "esc", "down", "enter")
	got, _ = m.Value()
	assert.Equal(t, "item 01", got, "Esc clears the filter before it cancels")
}

func TestMultiSelect(t *testing.T) {
	m := prompt.MultiSelect[string]{Title: "Which", Options: prompt.Strings("a", "b", "c"), Checked: []int{0}, Min: 1, Max: 2}.Model()
	press(m, "space", "enter")
	assert.False(t, m.Done(), "Min holds Enter back")
	assert.Contains(t, m.View(), "Pick at least 1.")
	press(m, "space", "down", "space", "down", "space")
	assert.Contains(t, m.View(), "Pick at most 2.")
	press(m, "enter")
	got, err := m.Value()
	require.NoError(t, err)
	assert.Equal(t, []string{"a", "b"}, got)

	m = prompt.MultiSelect[string]{Options: prompt.Strings("a", "b")}.Model()
	press(m, "a", "enter")
	got, _ = m.Value()
	assert.Equal(t, []string{"a", "b"}, got)
}

func TestInputValidates(t *testing.T) {
	m := prompt.Input{Title: "Port", Validate: func(s string) error {
		if s != "8080" {
			return errors.New("Use 8080.")
		}
		return nil
	}}.Model()
	press(m, "80", "enter")
	assert.False(t, m.Done())
	assert.Contains(t, m.View(), "Use 8080.")
	press(m, "80", "enter")
	got, err := m.Value()
	require.NoError(t, err)
	assert.Equal(t, "8080", got)
}

func TestDate(t *testing.T) {
	start := time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	m := prompt.Date{Title: "When", Value: start, Max: start.AddDate(0, 0, 3)}.Model()
	press(m, "tab", "right", "down", "enter")
	got, err := m.Value()
	require.NoError(t, err)
	assert.Equal(t, start.AddDate(0, 0, 3), got, "moves stop at Max")
}

func TestScript(t *testing.T) {
	ctx := prompttest.Script(context.Background(),
		prompttest.Yes(),
		prompttest.Pick("eu-west-2"),
		prompttest.Check("b", "c"),
		prompttest.Type("arn:aws:iam::1:role/x"),
		prompttest.Type("2026-12-25"),
	)
	ok, err := prompt.Confirm{Title: "Sure?"}.Run(ctx)
	require.NoError(t, err)
	assert.True(t, ok)
	region, err := prompt.Select[string]{Title: "Region", Options: prompt.Strings("us-east-1", "eu-west-2")}.Run(ctx)
	require.NoError(t, err)
	assert.Equal(t, "eu-west-2", region)
	picked, err := prompt.MultiSelect[string]{Title: "Which", Options: prompt.Strings("a", "b", "c"), Checked: []int{0}}.Run(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"b", "c"}, picked)
	role, err := prompt.Input{Title: "Role", Value: "old"}.Run(ctx)
	require.NoError(t, err)
	assert.Equal(t, "arn:aws:iam::1:role/x", role)
	day, err := prompt.Date{Title: "When"}.Run(ctx)
	require.NoError(t, err)
	assert.Equal(t, "2026-12-25", day.Format("2006-01-02"))

	_, err = prompt.Confirm{Title: "Again?"}.Run(ctx)
	assert.ErrorContains(t, err, `no answer left for "Again?"`)
}

func TestScriptRunsValidation(t *testing.T) {
	ctx := prompttest.Script(context.Background(), prompttest.Type("nope"))
	_, err := prompt.Input{Title: "Port", Validate: func(string) error { return errors.New("Use a number.") }}.Run(ctx)
	assert.ErrorContains(t, err, "Use a number.")

	ctx = prompttest.Script(context.Background(), prompttest.Pick("missing"))
	_, err = prompt.Select[string]{Title: "Region", Options: prompt.Strings("a")}.Run(ctx)
	assert.ErrorContains(t, err, `no option labelled "missing"`)

	ctx = prompttest.Script(context.Background(), prompttest.Cancel())
	_, err = prompt.Input{Title: "Port"}.Run(ctx)
	assert.ErrorIs(t, err, prompt.ErrCancelled)
}

func TestScriptPicksThroughTheFilter(t *testing.T) {
	var labels []string
	for i := range 15 {
		labels = append(labels, fmt.Sprintf("item %d", i))
	}
	ctx := prompttest.Script(context.Background(), prompttest.Pick("item 1"), prompttest.Pick("item 12"))
	got, err := prompt.Select[string]{Title: "Item", Options: prompt.Strings(labels...)}.Run(ctx)
	require.NoError(t, err)
	assert.Equal(t, "item 1", got)
	got, err = prompt.Select[string]{Title: "Item", Options: prompt.Strings(labels...)}.Run(ctx)
	require.NoError(t, err)
	assert.Equal(t, "item 12", got)
}

func TestGolden(t *testing.T) {
	day := time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	views := map[string]func() tea.Model{
		"confirm": func() tea.Model {
			return prompt.Confirm{Title: "Deploy to production?", Detail: "This replaces 3 running tasks."}.Model()
		},
		"select": func() tea.Model {
			opts := prompt.Strings("us-east-1", "eu-west-1", "eu-west-2")
			opts[0].Detail = "N. Virginia"
			opts[2].Disabled = "No access"
			return prompt.Select[string]{Title: "Which region?", Options: opts}.Model()
		},
		"multiselect": func() tea.Model {
			return prompt.MultiSelect[string]{Title: "Which agents?", Options: prompt.Strings("Claude Code", "Codex", "Cursor"), Checked: []int{0, 2}}.Model()
		},
		"input": func() tea.Model {
			return prompt.Input{Title: "Role ARN", Placeholder: "arn:aws:iam::…", Value: "arn:aws:iam::1:role/x"}.Model()
		},
		"date": func() tea.Model {
			m := prompt.Date{Title: "Start date", Value: day}.Model()
			press(m, "tab")
			return m
		},
		"select-groups": func() tea.Model {
			return prompt.Select[string]{Title: "Org acme", Options: []prompt.Option[string]{
				{Label: "Repos", Value: "repos", Group: "View", Help: "Lists the org's repos."},
				{Label: "Members", Value: "members", Group: "View"},
				{Label: "Delete org", Value: "delete", Group: "Danger", Help: "Deletes the org and every repo in it."},
				{Label: "Exit", Value: "exit"},
			}}.Model()
		},
		"summary": func() tea.Model {
			m := prompt.Select[string]{Title: "Which region?", Options: prompt.Strings("us-east-1")}.Model()
			press(m, "enter")
			return m
		},
	}
	golden.Each(t, func(t *testing.T, mode golden.Mode) {
		for name, mk := range views {
			m := mk()
			m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
			golden.Assert(t, name+"."+mode.Name, m.View())
		}
	})
}

// Bubble Tea sends Space as KeySpace with the rune set.
func TestSelectFilterTakesSpaces(t *testing.T) {
	var labels []string
	for i := range 12 {
		labels = append(labels, fmt.Sprintf("us east %d", i))
	}
	labels = append(labels, "eu west")
	m := prompt.Select[string]{Options: prompt.Strings(labels...)}.Model()
	press(m, "e", "u")
	m.Update(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
	press(m, "w", "enter")
	got, err := m.Value()
	require.NoError(t, err)
	assert.Equal(t, "eu west", got)
}

func TestMultiSelectCheckedRespectsDisabledAndMax(t *testing.T) {
	opts := prompt.Strings("a", "b", "c")
	opts[1].Disabled = "No access"
	m := prompt.MultiSelect[string]{Options: opts, Checked: []int{0, 1}}.Model()
	press(m, "enter")
	got, _ := m.Value()
	assert.Equal(t, []string{"a"}, got, "a disabled option does not start checked")

	m = prompt.MultiSelect[string]{Options: prompt.Strings("a", "b", "c"), Checked: []int{0, 1, 2}, Max: 2}.Model()
	press(m, "enter")
	assert.False(t, m.Done(), "Enter holds back past Max")
	assert.Contains(t, m.View(), "Pick at most 2.")
}

func TestScriptCheckIsExact(t *testing.T) {
	ctx := prompttest.Script(context.Background(), prompttest.Check("c", "a"))
	got, err := prompt.MultiSelect[string]{Title: "Which", Options: prompt.Strings("a", "b", "c"), Checked: []int{0, 1}, Max: 2}.Run(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"a", "c"}, got, "unticks come first, so Max does not refuse c")

	opts := prompt.Strings("a", "b")
	opts[1].Disabled = "No access"
	ctx = prompttest.Script(context.Background(), prompttest.Check("b"))
	_, err = prompt.MultiSelect[string]{Title: "Which", Options: opts}.Run(ctx)
	assert.ErrorContains(t, err, `"b" is disabled`)

	ctx = prompttest.Script(context.Background(), prompttest.Check("a", "b", "c"))
	_, err = prompt.MultiSelect[string]{Title: "Which", Options: prompt.Strings("a", "b", "c"), Max: 2}.Run(ctx)
	assert.ErrorContains(t, err, "Max is 2")
}

func TestDateKeepsValuesLocation(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no tzdata")
	}
	start := time.Date(2026, 3, 10, 0, 0, 0, 0, ny)
	m := prompt.Date{Value: start, Max: time.Date(2026, 3, 12, 12, 0, 0, 0, time.UTC)}.Model()
	press(m, "tab", "down", "enter")
	got, err := m.Value()
	require.NoError(t, err)
	assert.Equal(t, ny, got.Location())
	assert.Equal(t, "2026-03-12", got.Format("2006-01-02"))
}

func TestSelectGroupsAndHelp(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := prompt.Select[string]{Options: []prompt.Option[string]{
		{Label: "Repos", Value: "repos", Group: "View", Help: "Lists the repos."},
		{Label: "\x1b[31mDelete\x1b[39m", Value: "delete", Group: "Danger", Help: "Deletes it."},
	}}.Model()
	press(m)
	v := m.View()
	assert.Contains(t, v, "View")
	assert.Contains(t, v, "Danger")
	assert.Contains(t, v, "Lists the repos.")
	assert.NotContains(t, v, "Deletes it.")
	press(m, "down")
	assert.Contains(t, m.View(), "Deletes it.")

	ctx := prompttest.Script(context.Background(), prompttest.Pick("Delete"))
	got, err := prompt.Select[string]{Title: "Org", Options: []prompt.Option[string]{
		{Label: "Repos", Value: "repos"}, {Label: "\x1b[31mDelete\x1b[39m", Value: "delete"},
	}}.Run(ctx)
	require.NoError(t, err)
	assert.Equal(t, "delete", got, "labels match without their colors")
}

func TestScriptPicksColouredLabelsThroughTheFilter(t *testing.T) {
	opts := prompt.Strings("a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n")
	opts = append(opts, prompt.Option[string]{Label: "\x1b[31mDelete\x1b[39m", Value: "delete"})
	for _, label := range []string{"Delete", "\x1b[31mDelete\x1b[39m"} {
		ctx := prompttest.Script(context.Background(), prompttest.Pick(label))
		got, err := prompt.Select[string]{Title: "Item", Options: opts}.Run(ctx)
		require.NoError(t, err, label)
		assert.Equal(t, "delete", got)
	}
}

// The view must fit the terminal, whatever the groups and help.
func TestSelectFitsTheTerminal(t *testing.T) {
	long := strings.Repeat("This help text runs on for a while. ", 12)
	var alternating []prompt.Option[string]
	for i := range 10 {
		alternating = append(alternating, prompt.Option[string]{Label: fmt.Sprint(i), Value: fmt.Sprint(i), Group: []string{"A", "B"}[i%2]})
	}
	for name, opts := range map[string][]prompt.Option[string]{
		"long help":  {{Label: "a", Value: "a", Help: long}, {Label: "b", Value: "b"}, {Label: "c", Value: "c"}, {Label: "d", Value: "d"}},
		"group runs": alternating,
	} {
		for _, h := range []int{20, 24, 40} {
			m := prompt.Select[string]{Title: "Pick", Options: opts}.Model()
			m.Update(tea.WindowSizeMsg{Width: 80, Height: h})
			lines := strings.Count(m.View(), "\n")
			assert.LessOrEqual(t, lines, h, "%s at height %d", name, h)
		}
	}
}
