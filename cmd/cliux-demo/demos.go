package main

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/infracost/cliux/out"
	"github.com/infracost/cliux/prompt"
	"github.com/infracost/cliux/prompt/prompttest"
	"github.com/infracost/cliux/spinner"
	"github.com/infracost/cliux/theme"
	"github.com/infracost/cliux/view"
)

var regions = []string{
	"us-east-1", "us-east-2", "us-west-1", "us-west-2", "ca-central-1", "eu-west-1", "eu-west-2", "eu-west-3",
	"eu-central-1", "eu-north-1", "eu-south-1", "ap-south-1", "ap-northeast-1", "ap-northeast-2",
	"ap-southeast-1", "ap-southeast-2", "sa-east-1", "me-south-1", "af-south-1",
}

func demos() []demo {
	return []demo{
		{name: "Confirm", about: "Yes or no", configs: []config{
			{
				title: "Default no",
				code:  `ok, err := prompt.Confirm{Title: "Delete the cache?"}.Run(ctx)`,
				play:  []prompttest.Step{prompttest.Yes()},
				run: func(ctx context.Context) (any, error) {
					return prompt.Confirm{Title: "Delete the cache?"}.Run(ctx)
				},
			},
			{
				title: "Default yes, with detail",
				code: `ok, err := prompt.Confirm{
	Title:   "Deploy to production?",
	Detail:  "This replaces 3 running tasks.",
	Default: true,
}.Run(ctx)`,
				play: []prompttest.Step{prompttest.No()},
				run: func(ctx context.Context) (any, error) {
					return prompt.Confirm{Title: "Deploy to production?", Detail: "This replaces 3 running tasks.", Default: true}.Run(ctx)
				},
			},
			{
				title: "Own labels",
				code:  `ok, err := prompt.Confirm{Title: "Keep your changes?", Yes: "Keep", No: "Discard"}.Run(ctx)`,
				play:  []prompttest.Step{prompttest.Yes()},
				run: func(ctx context.Context) (any, error) {
					return prompt.Confirm{Title: "Keep your changes?", Yes: "Keep", No: "Discard"}.Run(ctx)
				},
			},
		}},
		{name: "Select", about: "Pick one from a list", configs: []config{
			{
				title: "Short list",
				code:  `env, err := prompt.Select[string]{Title: "Which environment?", Options: prompt.Strings("dev", "staging", "prod")}.Run(ctx)`,
				play:  []prompttest.Step{prompttest.Pick("staging")},
				run: func(ctx context.Context) (any, error) {
					return prompt.Select[string]{Title: "Which environment?", Options: prompt.Strings("dev", "staging", "prod")}.Run(ctx)
				},
			},
			{
				title: "Long list: type to filter",
				code:  `region, err := prompt.Select[string]{Title: "Which region?", Options: prompt.Strings(regions...), Height: 8}.Run(ctx)`,
				play:  []prompttest.Step{prompttest.Pick("eu-west-2")},
				run: func(ctx context.Context) (any, error) {
					return prompt.Select[string]{Title: "Which region?", Options: prompt.Strings(regions...), Height: 8}.Run(ctx)
				},
			},
			{
				title: "Details, disabled rows, any type",
				code: `type org struct{ ID int; Name string }
opts := []prompt.Option[org]{
	{Label: "Acme", Detail: "12 repos", Value: org{1, "Acme"}},
	{Label: "Globex", Detail: "3 repos", Value: org{2, "Globex"}},
	{Label: "Initech", Value: org{3, "Initech"}, Disabled: "No access"},
}
o, err := prompt.Select[org]{Title: "Which org?", Options: opts, Selected: 1}.Run(ctx)`,
				play: []prompttest.Step{prompttest.Pick("Acme")},
				run: func(ctx context.Context) (any, error) {
					type org struct {
						ID   int
						Name string
					}
					opts := []prompt.Option[org]{
						{Label: "Acme", Detail: "12 repos", Value: org{1, "Acme"}},
						{Label: "Globex", Detail: "3 repos", Value: org{2, "Globex"}},
						{Label: "Initech", Value: org{3, "Initech"}, Disabled: "No access"},
					}
					return prompt.Select[org]{Title: "Which org?", Options: opts, Selected: 1}.Run(ctx)
				},
			},
			{
				title: "Groups and help",
				code: `action, err := prompt.Select[string]{Title: "Org acme", Options: []prompt.Option[string]{
	{Label: "Repos", Value: "repos", Group: "View", Help: "Lists the org's repos."},
	{Label: "Members", Value: "members", Group: "View", Help: "Lists who can sign in."},
	{Label: "Rename", Value: "rename", Group: "Change", Help: "Changes the name people see."},
	{Label: theme.Fail("Delete org"), Value: "delete", Group: "Change", Help: "Deletes the org and every repo in it."},
}}.Run(ctx)`,
				play: []prompttest.Step{prompttest.Pick("Rename")},
				run: func(ctx context.Context) (any, error) {
					return prompt.Select[string]{Title: "Org acme", Options: []prompt.Option[string]{
						{Label: "Repos", Value: "repos", Group: "View", Help: "Lists the org's repos."},
						{Label: "Members", Value: "members", Group: "View", Help: "Lists who can sign in."},
						{Label: "Rename", Value: "rename", Group: "Change", Help: "Changes the name people see."},
						{Label: theme.Fail("Delete org"), Value: "delete", Group: "Change", Help: "Deletes the org and every repo in it."},
					}}.Run(ctx)
				},
			},
		}},
		{name: "MultiSelect", about: "Tick any number", configs: []config{
			{
				title: "Plain",
				code:  `agents, err := prompt.MultiSelect[string]{Title: "Which agents?", Options: prompt.Strings("Claude Code", "Codex", "Cursor")}.Run(ctx)`,
				play:  []prompttest.Step{prompttest.Check("Claude Code", "Cursor")},
				run: func(ctx context.Context) (any, error) {
					return prompt.MultiSelect[string]{Title: "Which agents?", Options: prompt.Strings("Claude Code", "Codex", "Cursor")}.Run(ctx)
				},
			},
			{
				title: "Some checked, at least 1, at most 2",
				code: `regions, err := prompt.MultiSelect[string]{
	Title:   "Which regions?",
	Options: prompt.Strings("us-east-1", "eu-west-1", "eu-west-2", "ap-south-1"),
	Checked: []int{0},
	Min:     1,
	Max:     2,
}.Run(ctx)`,
				play: []prompttest.Step{prompttest.Check("eu-west-1", "eu-west-2")},
				run: func(ctx context.Context) (any, error) {
					return prompt.MultiSelect[string]{
						Title: "Which regions?", Options: prompt.Strings("us-east-1", "eu-west-1", "eu-west-2", "ap-south-1"),
						Checked: []int{0}, Min: 1, Max: 2,
					}.Run(ctx)
				},
			},
			{
				title: "Disabled rows",
				code: `opts := prompt.Strings("Costs", "Tagging", "FinOps")
opts[2].Disabled = "Needs a paid plan"
checks, err := prompt.MultiSelect[string]{Title: "Which checks?", Options: opts}.Run(ctx)`,
				play: []prompttest.Step{prompttest.Check("Costs", "Tagging")},
				run: func(ctx context.Context) (any, error) {
					opts := prompt.Strings("Costs", "Tagging", "FinOps")
					opts[2].Disabled = "Needs a paid plan"
					return prompt.MultiSelect[string]{Title: "Which checks?", Options: opts}.Run(ctx)
				},
			},
		}},
		{name: "Input", about: "One line of text", configs: []config{
			{
				title: "Placeholder",
				code:  `name, err := prompt.Input{Title: "Project name", Placeholder: "my-project"}.Run(ctx)`,
				play:  []prompttest.Step{prompttest.Type("billing-api")},
				run: func(ctx context.Context) (any, error) {
					return prompt.Input{Title: "Project name", Placeholder: "my-project"}.Run(ctx)
				},
			},
			{
				title: "Change a setting",
				code:  `branch, err := prompt.Input{Title: "Default branch", Value: "main"}.Run(ctx)`,
				play:  []prompttest.Step{prompttest.Type("trunk")},
				run: func(ctx context.Context) (any, error) {
					return prompt.Input{Title: "Default branch", Value: "main"}.Run(ctx)
				},
			},
			{
				title: "Masked",
				code:  `token, err := prompt.Input{Title: "API token", Detail: "From Settings → Tokens.", Masked: true}.Run(ctx)`,
				play:  []prompttest.Step{prompttest.Type("ico-123456")},
				run: func(ctx context.Context) (any, error) {
					return prompt.Input{Title: "API token", Detail: "From Settings → Tokens.", Masked: true}.Run(ctx)
				},
			},
			{
				title: "Validation",
				code: `port, err := prompt.Input{
	Title: "Port",
	Limit: 5,
	Validate: func(s string) error {
		if n, err := strconv.Atoi(s); err != nil || n < 1 || n > 65535 {
			return errors.New("Type a number from 1 to 65535.")
		}
		return nil
	},
}.Run(ctx)`,
				play: []prompttest.Step{prompttest.Type("8080")},
				run: func(ctx context.Context) (any, error) {
					return prompt.Input{Title: "Port", Limit: 5, Validate: func(s string) error {
						if n, err := strconv.Atoi(s); err != nil || n < 1 || n > 65535 {
							return errors.New("Type a number from 1 to 65535.")
						}
						return nil
					}}.Run(ctx)
				},
			},
		}},
		{name: "Date", about: "Pick a day", configs: []config{
			{
				title: "Today",
				code:  `day, err := prompt.Date{Title: "Report date"}.Run(ctx)`,
				play:  []prompttest.Step{prompttest.Type(time.Now().Format("2006-01-02"))},
				run: func(ctx context.Context) (any, error) {
					d, err := prompt.Date{Title: "Report date"}.Run(ctx)
					return d.Format("2006-01-02"), err
				},
			},
			{
				title: "Within the next 30 days",
				code: `now := time.Now()
day, err := prompt.Date{Title: "Start on", Min: now, Max: now.AddDate(0, 0, 30)}.Run(ctx)`,
				play: []prompttest.Step{prompttest.Type(time.Now().AddDate(0, 0, 7).Format("2006-01-02"))},
				run: func(ctx context.Context) (any, error) {
					now := time.Now()
					d, err := prompt.Date{Title: "Start on", Min: now, Max: now.AddDate(0, 0, 30)}.Run(ctx)
					return d.Format("2006-01-02"), err
				},
			},
		}},
		{name: "Spinner", about: "Work in progress", configs: []config{
			{
				title: "Done line",
				code: `err := spinner.Spinner{Title: "Connecting", Done: "Connected"}.Run(ctx, func(ctx context.Context) error {
	time.Sleep(2 * time.Second)
	return nil
})`,
				run: func(ctx context.Context) (any, error) {
					return nil, spinner.Spinner{Title: "Connecting", Done: "Connected"}.Run(ctx, sleep(2*time.Second))
				},
			},
			{
				title: "Title changes, lines above",
				code: `err := spinner.Spinner{Title: "Scanning", Done: "Scanned 3 repos"}.Run(ctx, func(ctx context.Context) error {
	for _, repo := range []string{"ic", "dram", "cli"} {
		spinner.SetTitle(ctx, "Scanning "+repo)
		time.Sleep(time.Second)
		out.Success("%s: no issues", repo)
	}
	return nil
})`,
				run: func(ctx context.Context) (any, error) {
					return nil, spinner.Spinner{Title: "Scanning", Done: "Scanned 3 repos"}.Run(ctx, func(ctx context.Context) error {
						for _, repo := range []string{"ic", "dram", "cli"} {
							spinner.SetTitle(ctx, "Scanning "+repo)
							time.Sleep(time.Second)
							out.Success("%s: no issues", repo)
						}
						return nil
					})
				},
			},
			{
				title: "Failure",
				code: `err := spinner.Spinner{Title: "Uploading", Failed: "Upload failed"}.Run(ctx, func(ctx context.Context) error {
	time.Sleep(time.Second)
	return errors.New("connection reset")
})`,
				run: func(ctx context.Context) (any, error) {
					return nil, spinner.Spinner{Title: "Uploading", Failed: "Upload failed"}.Run(ctx, func(context.Context) error {
						time.Sleep(time.Second)
						return errors.New("connection reset")
					})
				},
			},
			{
				title: "A prompt under a spinner",
				code: `err := spinner.Spinner{Title: "Setting up", Done: "Set up"}.Run(ctx, func(ctx context.Context) error {
	time.Sleep(time.Second)
	ok, err := prompt.Confirm{Title: "Install the plugin too?"}.Run(ctx) // the spinner hides while it asks
	if err != nil || !ok {
		return err
	}
	time.Sleep(time.Second)
	return nil
})`,
				play: []prompttest.Step{prompttest.Yes()},
				run: func(ctx context.Context) (any, error) {
					return nil, spinner.Spinner{Title: "Setting up", Done: "Set up"}.Run(ctx, func(ctx context.Context) error {
						time.Sleep(time.Second)
						ok, err := prompt.Confirm{Title: "Install the plugin too?"}.Run(ctx)
						if err != nil || !ok {
							return err
						}
						time.Sleep(time.Second)
						return nil
					})
				},
			},
		}},
		{name: "Table", about: "Rows under headers", configs: []config{
			{
				title: "Open",
				code: `t := view.Table{
	Headers: []string{"Repo", "Env", "Monthly cost"},
	Align:   []view.Align{view.Left, view.Left, view.Right},
	Merge:   []bool{true},
	Footer:  []string{"Total", "", "$1,284.10"},
}
t.Rows = append(t.Rows, []string{"infracost/ic", "prod", "$904.00"}, …)
out.Println(t)`,
				run: func(context.Context) (any, error) { return show(costTable().Render(width())) },
			},
			{
				title: "Boxed, a rule between rows",
				code: `t.Boxed = true
t.RowLines = true
out.Println(t)`,
				run: func(context.Context) (any, error) {
					t := costTable()
					t.Boxed, t.RowLines = true, true
					return show(t.Render(width()))
				},
			},
			{
				title: "Long cells: wrap or cut",
				code: `view.Table{
	Headers:  []string{"Policy", "Why", "Resource"},
	MaxWidth: []int{0, 30, 0},
	Truncate: []bool{false, false, true},
	Rows:     rows,
}`,
				run: func(context.Context) (any, error) {
					return show(view.Table{
						Headers:  []string{"Policy", "Why", "Resource"},
						MaxWidth: []int{0, 30, 0},
						Truncate: []bool{false, false, true},
						Rows: [][]string{
							{"GP3 volumes", "GP2 costs 20% more than GP3 for the same baseline performance.", "aws_ebs_volume.data_volume_for_the_reporting_cluster"},
							{"Graviton", "Arm instances cost less for most workloads.", "aws_instance.api"},
						},
					}.Render(width()))
				},
			},
			{
				title: "Empty",
				code:  `out.Println(view.Table{Headers: []string{"Repo", "Cost"}, Empty: "No repos yet."})`,
				run: func(context.Context) (any, error) {
					return show(view.Table{Headers: []string{"Repo", "Cost"}, Empty: "No repos yet."}.Render(width()))
				},
			},
		}},
		{name: "Callout", about: "A note set apart", configs: []config{
			{
				title: "Each kind",
				code: `out.Println(view.Callout{Body: "Dram reviews new sessions every 6 hours."})
out.Println(view.Callout{Kind: view.Tip, Title: "Tip", Body: "Run dram setup to change this."})
out.Println(view.Callout{Kind: view.Warn, Body: "Telemetry is on."})
out.Println(view.Callout{Kind: view.Fail, Title: "Could not install the plugin", Body: "Claude Code is not on your PATH."})`,
				run: func(context.Context) (any, error) {
					w := width()
					return show(view.Callout{Body: "Dram reviews new sessions every 6 hours."}.Render(w) + "\n\n" +
						view.Callout{Kind: view.Tip, Title: "Tip", Body: "Run dram setup to change this."}.Render(w) + "\n\n" +
						view.Callout{Kind: view.Warn, Body: "Telemetry is on."}.Render(w) + "\n\n" +
						view.Callout{Kind: view.Fail, Title: "Could not install the plugin", Body: "Claude Code is not on your PATH."}.Render(w))
				},
			},
		}},
		{name: "Error", about: "An error and what to do", configs: []config{
			{
				title: "With hints",
				code:  `out.Error(err, "Check your network.", "Run with --debug for more.")`,
				run: func(context.Context) (any, error) {
					return show(view.Error{Err: errors.New("could not reach api.infracost.io"), Hints: []string{"Check your network.", "Run with --debug for more."}}.Render(width()))
				},
			},
		}},
		{name: "Sections", about: "Titled parts of a screen", configs: []config{
			{
				title: "Two sections",
				code: `out.Println(view.Sections{
	{Title: "Sessions to review", Aside: "Last 30 days", Lines: rows},
	{Title: "Dram will", Lines: strings.Split(view.List{…}.Render(w), "\n")},
})`,
				run: func(context.Context) (any, error) {
					w := width()
					rows := []string{
						view.Pair(view.Mark(view.Done)+"  "+theme.Bold("Claude Code"), "42 sessions", w),
						view.Pair(view.Mark(view.Skipped)+"  "+theme.Muted("Cursor"), theme.Muted("Not installed"), w),
					}
					plan := view.List{"Review new sessions every 6 hours", "Install the Dram plugin in Claude Code"}.Render(w)
					return show(view.Sections{
						{Title: "Sessions to review", Aside: "Last 30 days", Lines: rows},
						{Title: "Dram will", Lines: strings.Split(plan, "\n")},
					}.Render(w))
				},
			},
		}},
		{name: "Keys", about: "Key help", configs: []config{
			{
				title: "One primary key",
				code:  `out.Println(view.Keys{{Key: "Enter", Does: "Set up", Primary: true}, {Key: "c", Does: "Change settings"}, {Key: "q", Does: "Quit"}})`,
				run: func(context.Context) (any, error) {
					return show(view.Keys{{Key: "Enter", Does: "Set up", Primary: true}, {Key: "c", Does: "Change settings"}, {Key: "q", Does: "Quit"}}.Render(width()))
				},
			},
		}},
		{name: "Fields", about: "Label: value rows", configs: []config{
			{
				title: "A record",
				code: `out.Println(view.Fields{
	{Label: "Org", Value: "Acme"},
	{Label: "Plan", Value: "Business"},
	{Label: "Docs", Value: view.Link("infracost.io/docs", "https://www.infracost.io/docs/")},
	{Label: "SSO", Value: ""}, // empty shows a muted "-"
})`,
				run: func(context.Context) (any, error) {
					return show(view.Fields{{Label: "Org", Value: "Acme"}, {Label: "Plan", Value: "Business"}, {Label: "Docs", Value: view.Link("infracost.io/docs", "https://www.infracost.io/docs/")}, {Label: "SSO", Value: ""}}.Render(width()))
				},
			},
		}},
		{name: "List", about: "Bullets", configs: []config{
			{
				title: "Wrapped items",
				code:  `out.Println(view.List{"Review new sessions every 6 hours", "Send telemetry: agent names, review times and token counts. Never prompts or code."})`,
				run: func(context.Context) (any, error) {
					return show(view.List{"Review new sessions every 6 hours", "Send telemetry: agent names, review times and token counts. Never prompts or code."}.Render(width()))
				},
			},
		}},
		{name: "Steps", about: "Progress through steps", configs: []config{
			{
				title: "Every state",
				code: `out.Println(view.Steps{
	{Label: "Clone", State: view.Done},
	{Label: "Parse: 2 files skipped", State: view.Warned},
	{Label: "Price", State: view.Running},
	{Label: "Comment on the PR", State: view.Pending},
	{Label: "Policy check", State: view.Failed},
	{Label: "Tagging", State: view.Skipped},
})`,
				run: func(context.Context) (any, error) {
					return show(view.Steps{
						{Label: "Clone", State: view.Done}, {Label: "Parse: 2 files skipped", State: view.Warned},
						{Label: "Price", State: view.Running}, {Label: "Comment on the PR", State: view.Pending},
						{Label: "Policy check", State: view.Failed}, {Label: "Tagging", State: view.Skipped},
					}.Render(width()))
				},
			},
		}},
		{name: "Marks", about: "Glyphs, rules and keycaps", configs: []config{
			{
				title: "One mark per state",
				code:  `view.Mark(view.Done)  // ✓ · ◐ ! ✗ ○, each with its color`,
				run: func(context.Context) (any, error) {
					var lines []string
					for _, s := range []struct {
						st   view.State
						name string
					}{{view.Pending, "Pending"}, {view.Running, "Running"}, {view.Done, "Done"}, {view.Warned, "Warned"}, {view.Failed, "Failed"}, {view.Skipped, "Skipped"}, {view.Dismissed, "Dismissed"}} {
						lines = append(lines, view.Mark(s.st)+"  view."+s.name)
					}
					lines = append(lines, view.Arrow()+"  view.Arrow()", "", view.Rule(width()), "", view.Keycap("Enter", true)+" "+view.Keycap("Esc", false))
					return show(strings.Join(lines, "\n"))
				},
			},
		}},
		{name: "Status", about: "One-line results", configs: []config{
			{
				title: "To stderr",
				code: `out.Success("Connected to %s", "Acme")
out.Warn("2 files skipped")
out.Fail("Could not price %d resources", 3)
out.Hint("Run %s to fix this", "infracost auth login")
out.Step("Reading config")`,
				run: func(context.Context) (any, error) {
					out.Success("Connected to %s", "Acme")
					out.Warn("2 files skipped")
					out.Fail("Could not price %d resources", 3)
					out.Hint("Run %s to fix this", theme.Info("infracost auth login"))
					out.Step("Reading config")
					return nil, nil
				},
			},
		}},
	}
}

func costTable() view.Table {
	t := view.Table{
		Headers: []string{"Repo", "Env", "Monthly cost"},
		Align:   []view.Align{view.Left, view.Left, view.Right},
		Merge:   []bool{true},
		Footer:  []string{"Total", "", "$1,284.10"},
	}
	t.Rows = [][]string{
		{"infracost/ic", "prod", "$904.00"},
		{"infracost/ic", "dev", "$120.50"},
		{"infracost/dram", "prod", "$259.60"},
		{"infracost/cli", "", ""},
	}
	return t
}

func sleep(d time.Duration) func(context.Context) error {
	return func(ctx context.Context) error {
		select {
		case <-time.After(d):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
