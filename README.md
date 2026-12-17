# cliux

Shared terminal UI for Infracost's command-line apps: one look, one set of prompts.

![A prototype flow built with cliux](docs/media/prototype.gif)

| Component | What | |
| --- | --- | --- |
| Confirm | Ask a yes or no question. | [entry](#confirm) |
| Select | Pick one option from a list. | [entry](#select) |
| MultiSelect | Tick any number of options in a list. | [entry](#multiselect) |
| Input | Read one line of text. | [entry](#input) |
| Date | Pick a day: type it, or move through a calendar. | [entry](#date) |
| Spinner | Show a spinner while work runs. | [entry](#spinner) |
| Table | Rows under headers. | [entry](#table) |
| Callout | A note set apart by a bar down its left edge. | [entry](#callout) |
| Error | An error and what to do about it. | [entry](#error) |
| Sections | Titled parts of a screen, one under another. | [entry](#sections) |
| Keys | One row of key help. | [entry](#keys) |
| Fields | Aligned label and value rows. | [entry](#fields) |
| List | Bullets in the accent color. | [entry](#list) |
| Steps | Things with a mark for their state. | [entry](#steps) |
| Marks | One glyph per state, each in its color. | [entry](#marks) |
| Status | One-line status messages on stderr. | [entry](#status) |

## Getting started

Try the demo:

```sh
GOPRIVATE=github.com/infracost/* go run github.com/infracost/cliux/cmd/cliux-demo@latest
```

Install. The repo is private, so Go needs `GOPRIVATE`:

```sh
export GOPRIVATE=github.com/infracost/*
go get github.com/infracost/cliux
```

Set your app's accent once, in `main`. This is optional. The default is `theme.Pink`.

```go
theme.Configure(theme.Config{Accent: theme.Amber})
```

### Exit codes

cliux never exits. Prompts return errors. Your app picks the exit code:

| Error | Exit |
| --- | --- |
| `prompt.ErrCancelled` | 130 |
| `prompt.ErrNotInteractive` | 2, with a hint that names the flag to pass |
| anything else | 1, printed with `out.Error` |

```go
switch {
case errors.Is(err, prompt.ErrCancelled):
	os.Exit(130)
case errors.Is(err, prompt.ErrNotInteractive):
	out.Error(err, "Pass --org to run without a terminal.")
	os.Exit(2)
default:
	out.Error(err)
	os.Exit(1)
}
```

### Color

- `NO_COLOR` set: no color anywhere.
- `--no-color` flag: your app calls `theme.DisableColor()`. cliux does not read `os.Args`.
- `INFRACOST_TERMINAL_BACKGROUND=light|dark` sets the background when the probe gets it wrong (tmux, screen, SSH).
- Print with `out.Stdout`, `out.Stderr` or `out.Println`. They remove color when piped and use 8 colors when the terminal cannot show 24-bit.

## Components

### Confirm
Ask a yes or no question.

![Confirm](docs/media/confirm.gif)

| Field | Type | Default | What |
| --- | --- | --- | --- |
| Title | string | | the question |
| Detail | string | | muted text under the question |
| Yes | string | "Yes" | label of the yes answer |
| No | string | "No" | label of the no answer |
| Default | bool | false | the answer Enter gives |

[Example](_examples/confirm/main.go)

### Select
Pick one option from a list. Type to filter past 10 options.

![Select](docs/media/select.gif)

| Field | Type | Default | What |
| --- | --- | --- | --- |
| Title | string | | the question |
| Detail | string | | muted text under the question |
| Options | []Option[T] | | the rows |
| Selected | int | 0 | where the cursor starts |
| Height | int | fits terminal | rows before scrolling |

Make options with `prompt.Strings("a", "b")` or `prompt.OptionsOf(items, labelFunc)`. An `Option` has `Label`, `Detail`, `Value`, `Disabled` (a reason; the row shows but cannot be picked), `Group` (a muted heading above each run of options in that group) and `Help` (shown under the list while the option has the cursor). Build an `Option` with named fields (`{Label: "Acme", Value: acme}`): new fields may be added.

[Example](_examples/select/main.go)

### MultiSelect
Tick any number of options in a list. Space ticks, Enter submits.

![MultiSelect](docs/media/multiselect.gif)

| Field | Type | Default | What |
| --- | --- | --- | --- |
| Title | string | | the question |
| Detail | string | | muted text under the question |
| Options | []Option[T] | | the rows |
| Checked | []int | | options ticked at the start |
| Min | int | 0 | fewest ticks allowed; 0 is no limit |
| Max | int | 0 | most ticks allowed; 0 is no limit |
| Height | int | fits terminal | rows before scrolling |

[Example](_examples/multiselect/main.go)

### Input
Read one line of text. Returns it with spaces trimmed.

![Input](docs/media/input.gif)

| Field | Type | Default | What |
| --- | --- | --- | --- |
| Title | string | | the question |
| Detail | string | | muted text under the question |
| Placeholder | string | | muted hint in an empty box |
| Value | string | | starting text; also shown as "now: …" |
| Masked | bool | false | hide what is typed, for secrets |
| Limit | int | 0 | most characters; 0 is no limit |
| Validate | func(string) error | | its error shows under the line |

[Example](_examples/input/main.go)

### Date
Pick a day. Type it as YYYY-MM-DD, or press Tab and move through a calendar.

![Date](docs/media/date.gif)

| Field | Type | Default | What |
| --- | --- | --- | --- |
| Title | string | | the question |
| Detail | string | | muted text under the question |
| Value | time.Time | today | the starting day |
| Min | time.Time | | earliest day; zero is no limit |
| Max | time.Time | | latest day; zero is no limit |

[Example](_examples/date/main.go)

### Spinner
Show a spinner on stderr while work runs. With no terminal, the work runs and nothing prints.

![Spinner](docs/media/spinner.gif)

| Field | Type | Default | What |
| --- | --- | --- | --- |
| Title | string | | text next to the spinner |
| Done | string | | printed as "✓ Done" on success; nothing if empty |
| Failed | string | Title | printed as "✗ Failed" on error |

Call `spinner.SetTitle(ctx, "…")` inside the work to change the title. A prompt run with the work's `ctx` hides the spinner while it asks.

[Example](_examples/spinner/main.go)

### Table
Rows under headers. Long cells wrap unless `Truncate` is set.

![Table](docs/media/table.png)

| Field | Type | Default | What |
| --- | --- | --- | --- |
| Headers | []string | | column titles |
| Rows | [][]string | | the cells |
| Footer | []string | | a last row, under a rule |
| Align | []view.Align | Left | per column: Left, Right or Center |
| MaxWidth | []int | 0 | per column; 0 is no cap |
| Truncate | []bool | false | per column: cut with … instead of wrapping |
| Merge | []bool | false | per column: equal cells in a run show once |
| RowLines | bool | false | a muted rule between rows |
| Boxed | bool | false | a rounded box around the table |
| Empty | string | | shown muted when there are no rows |

[Example](_examples/table/main.go)

### Callout
A note set apart by a bar down its left edge.

![Callout](docs/media/callout.png)

| Field | Type | Default | What |
| --- | --- | --- | --- |
| Kind | view.Kind | Info | Info, Tip, Warn or Fail; sets the bar color |
| Title | string | | bold first line |
| Body | string | | the note |

[Example](_examples/callout/main.go)

### Error
An error and what to do about it. `out.Error(err, hints...)` prints one to stderr.

![Error](docs/media/error.png)

| Field | Type | Default | What |
| --- | --- | --- | --- |
| Err | error | | the error; nil draws nothing |
| Hints | []string | | each shown as "→ hint" |

[Example](_examples/error/main.go)

### Sections
Titled parts of a screen, one under another. A `view.Sections` is a list of `view.Section`.

![Sections](docs/media/sections.png)

| Field | Type | Default | What |
| --- | --- | --- | --- |
| Title | string | | the heading, with a rule under it |
| Aside | string | | muted text at the right edge |
| Lines | []string | | the content |

[Example](_examples/sections/main.go)

### Keys
One row of key help. Wraps when narrow. A `view.Keys` is a list of `view.Key`.

![Keys](docs/media/keys.png)

| Field | Type | Default | What |
| --- | --- | --- | --- |
| Key | string | | the key, drawn as a keycap |
| Does | string | | what pressing it does |
| Primary | bool | false | the key Enter stands for; filled with the accent |

[Example](_examples/keys/main.go)

### Fields
Aligned label and value rows. A `view.Fields` is a list of `view.Field`.

![Fields](docs/media/fields.png)

| Field | Type | Default | What |
| --- | --- | --- | --- |
| Label | string | | the name |
| Value | string | "-" | the value; empty shows a muted "-" |

[Example](_examples/fields/main.go)

### List
Bullets in the accent color. Long items wrap under their first line. A `view.List` is a `[]string`.

![List](docs/media/list.png)

[Example](_examples/list/main.go)

### Steps
Things with a mark for their state. A `view.Steps` is a list of `view.Step`.

![Steps](docs/media/steps.png)

| Field | Type | Default | What |
| --- | --- | --- | --- |
| Label | string | | the thing |
| State | view.State | Pending | Pending, Running, Done, Warned, Failed, Skipped or Dismissed |

[Example](_examples/steps/main.go)

### Marks
One glyph per state, each in its color. Use `view.Mark(view.Done)`, never a raw `✓`. `view.Arrow()` is the "do this next" arrow.

![Marks](docs/media/marks.png)

| State | Mark | Color |
| --- | --- | --- |
| Pending | · | muted |
| Running | ◐ | info |
| Done | ✓ | success |
| Warned | ! | warn |
| Failed | ✗ | fail |
| Skipped | ○ | muted |
| Dismissed | ✗ | muted: a choice, not an error |

[Example](_examples/marks/main.go)

### Status
One-line status messages on stderr: `out.Success`, `out.Warn`, `out.Fail`, `out.Hint`, `out.Step`. Each takes a format, like `fmt.Printf`. While a spinner runs, they print above it.

![Status](docs/media/status.png)

[Example](_examples/status/main.go)

## Prototypes

Product people build mock CLI flows with cliux and Claude Code, in their own repos.

- Point Claude Code at [AGENTS.md](AGENTS.md). It lists the components and the rules.
- Copy [_examples/prototype](_examples/prototype/main.go): pick, confirm, fake work, result.
- Fake work is `spinner.Spinner{…}.Run` with a `time.Sleep`.
- Run it with `--play` and it answers itself, for a demo.

## Testing with prompttest

`prompttest.Script` puts answers on `ctx`. Prompts then run with no terminal, through their real models, so validation still runs.

```go
ctx := prompttest.Script(context.Background(),
	prompttest.Pick("Acme"),                    // Select: by label
	prompttest.Check("us-east-1", "eu-west-2"), // MultiSelect
	prompttest.Type("arn:aws:iam::1:role/x"),   // Input, or Date as YYYY-MM-DD
	prompttest.Yes(),                           // Confirm; also No()
	prompttest.Cancel(),                        // Esc on any prompt
)
err := connect(ctx) // your app's own flow
```

- A prompt with no answer left returns an error that names its title.
- `prompttest.Play` takes the same steps, but draws each prompt and types its keys at a person's pace. Use it for demos and screen recordings.

## Media

Each `_examples/<name>/demo.tape` is a [VHS](https://github.com/charmbracelet/vhs) script. `make media` runs them all and writes `docs/media/`.
