# Building with cliux

Read this before you write terminal UI with `github.com/infracost/cliux`.
People often use it for product prototypes: mock CLI flows that look real but fake the work.

Start from [_examples/prototype/main.go](_examples/prototype/main.go). It picks, confirms, fakes work with a spinner, shows a result, and plays itself with `--play`.
Each component has a smaller example in `_examples/<name>/main.go`. Field tables are in [README.md](README.md).

## Setup

The repo is private. Go needs this, plus GitHub access to the repo:

```sh
export GOPRIVATE=github.com/infracost/*
go get github.com/infracost/cliux
```

## Components

Every component is a struct of settings. No constructors, no option funcs.

| Need | Use | Package |
| --- | --- | --- |
| yes or no | `prompt.Confirm{…}.Run(ctx)` | prompt |
| pick one | `prompt.Select[T]{…}.Run(ctx)` | prompt |
| pick many | `prompt.MultiSelect[T]{…}.Run(ctx)` | prompt |
| a line of text, a secret (`Masked`) | `prompt.Input{…}.Run(ctx)` | prompt |
| a day | `prompt.Date{…}.Run(ctx)` | prompt |
| wait on work | `spinner.Spinner{…}.Run(ctx, work)` | spinner |
| rows and columns | `view.Table{…}` | view |
| a tip, warning or note | `view.Callout{…}` | view |
| an error with fixes | `out.Error(err, hints...)` or `view.Error{…}` | out, view |
| a screen in titled parts | `view.Sections{…}` | view |
| key help | `view.Keys{…}` | view |
| label: value rows | `view.Fields{…}` | view |
| bullets | `view.List{…}` | view |
| progress of several things | `view.Steps{…}` | view |
| a status glyph | `view.Mark(view.Done)`, `view.Arrow()` | view |
| a one-line status | `out.Success`, `out.Warn`, `out.Fail`, `out.Hint`, `out.Step` | out |
| colored words | `theme.Muted`, `theme.Bold`, `theme.Accented`, … | theme |
| a clickable link | `view.Link(text, url)` | view |

Options for Select and MultiSelect: `prompt.Strings("a", "b")` or `prompt.OptionsOf(items, func(x T) string { … })`. Set `Group` to put options under headings, and `Help` to explain the highlighted one.

Print views with `out.Println(v)`. It fits colors to the stream.

## Rules

1. **No raw colors.** Never write ANSI escapes, hex codes or lipgloss colors. Use `theme` functions (`theme.Success`, `theme.Muted`, …).
2. **No raw glyphs.** Never type `✓`, `✗`, `!`, `→`, `•`. Use `view.Mark(state)`, `view.Arrow()`, `view.List` or the `out` status lines.
3. **Status goes to stderr.** Use `out.Success`, `out.Warn`, `out.Fail`, `out.Hint`, `out.Step`. Results go to stdout with `out.Println`.
4. **Prompts return errors. Never exit inside them.** Return the error up to `main`, then exit there:

   | Error | Exit |
   | --- | --- |
   | `prompt.ErrCancelled` | 130 |
   | `prompt.ErrNotInteractive` | 2, with `out.Error(err, "<hint naming a flag>")` |
   | anything else | 1, with `out.Error(err)` |

5. **Pass `ctx` everywhere.** A prompt run inside spinner work must get the work's `ctx`, so the spinner hides while it asks.
6. **Fake work with a sleep.** `spinner.Spinner{Title: "…", Done: "…"}.Run(ctx, func(ctx context.Context) error { time.Sleep(2 * time.Second); return nil })`. No mock package.
7. **Use prompttest for tests and play mode.** `prompttest.Script(ctx, steps...)` for tests; `prompttest.Play(ctx, steps...)` for a hands-free demo. Steps: `Pick`, `Check`, `Type`, `Yes`, `No`, `Cancel`.
8. **Set the accent only.** `theme.Configure(theme.Config{Accent: theme.Amber})` once in `main`, if at all. Do not change other colors.
9. **Color off:** `NO_COLOR` works by itself. A `--no-color` flag calls `theme.DisableColor()`.

## Check your work

```sh
go vet ./...
go run . --play   # if you added a play mode
go run . </dev/null; echo $?   # prompts must exit 2, not hang
```
