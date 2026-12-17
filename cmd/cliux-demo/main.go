// Command cliux-demo shows every cliux component in several configs.
//
//	go run github.com/infracost/cliux/cmd/cliux-demo@latest [component]
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/infracost/cliux/out"
	"github.com/infracost/cliux/prompt"
	"github.com/infracost/cliux/prompt/prompttest"
	"github.com/infracost/cliux/term"
	"github.com/infracost/cliux/theme"
	"github.com/infracost/cliux/view"
)

func main() {
	background := flag.String("background", "", "light or dark; probed when unset")
	noColor := flag.Bool("no-color", false, "turn color off")
	accent := flag.String("accent", "brand", "amber, brand or a #RRGGBB hex")
	play := flag.Bool("play", false, "run every demo hands-free, for screen recordings")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: cliux-demo [flags] [component]\n\nComponents: %s\n\nFlags:\n", strings.Join(names(), ", "))
		flag.PrintDefaults()
	}
	flag.Parse()

	if *background != "" {
		_ = os.Setenv("INFRACOST_TERMINAL_BACKGROUND", *background)
	}
	if *noColor {
		theme.DisableColor()
	}
	a, err := parseAccent(*accent)
	if err != nil {
		out.Error(err, "Use amber, brand or a hex like #00B4D8.")
		os.Exit(2)
	}
	theme.Configure(theme.Config{Accent: a})

	os.Exit(exitCode(run(context.Background(), flag.Arg(0), *play)))
}

func parseAccent(s string) (theme.Accent, error) {
	switch strings.ToLower(s) {
	case "amber":
		return theme.Amber, nil
	case "brand", "pink", "":
		return theme.Pink, nil
	}
	if len(s) == 7 && s[0] == '#' {
		return theme.Accent{Dark: s, Light: s}, nil
	}
	return theme.Accent{}, fmt.Errorf("unknown accent %q", s)
}

// exitCode is what cliux suggests each error exits with.
func exitCode(err error) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, prompt.ErrCancelled):
		return 130
	case errors.Is(err, prompt.ErrNotInteractive):
		out.Error(err, "Run cliux-demo in a terminal, or pass --play.")
		return 2
	}
	out.Error(err)
	return 1
}

func run(ctx context.Context, only string, play bool) error {
	if !play && !term.Interactive() {
		return prompt.ErrNotInteractive
	}
	if only != "" {
		d, ok := find(only)
		if !ok {
			return fmt.Errorf("no component %q; pick one of: %s", only, strings.Join(names(), ", "))
		}
		return d.run(ctx, play)
	}
	if play {
		for _, d := range demos() {
			if err := d.run(ctx, true); err != nil {
				return err
			}
		}
		return nil
	}
	for {
		opts := []prompt.Option[string]{}
		for _, d := range demos() {
			opts = append(opts, prompt.Option[string]{Label: d.name, Detail: d.about, Value: d.name})
		}
		opts = append(opts, prompt.Option[string]{Label: "Quit", Value: ""})
		name, err := prompt.Select[string]{
			Title:   "Which component?",
			Detail:  "Each one runs in a few configs, then shows the code that made it.",
			Options: opts,
		}.Run(ctx)
		if errors.Is(err, prompt.ErrCancelled) || (err == nil && name == "") {
			return nil
		}
		if err != nil {
			return err
		}
		d, _ := find(name)
		if err := d.run(ctx, false); err != nil && !errors.Is(err, prompt.ErrCancelled) {
			return err
		}
	}
}

func names() []string {
	var n []string
	for _, d := range demos() {
		n = append(n, strings.ToLower(d.name))
	}
	return n
}

func find(name string) (demo, bool) {
	for _, d := range demos() {
		if strings.EqualFold(d.name, name) {
			return d, true
		}
	}
	return demo{}, false
}

// demo is one component and the configs it runs in.
type demo struct {
	name, about string
	configs     []config
}

// config is one way to use a component.
type config struct {
	title string
	code  string
	// play answers the config's prompts when run hands-free.
	play []prompttest.Step
	// run shows the component and returns what it returned, if anything.
	run func(ctx context.Context) (any, error)
}

func (d demo) run(ctx context.Context, play bool) error {
	for i, c := range d.configs {
		heading(fmt.Sprintf("%s · %d of %d", d.name, i+1, len(d.configs)), c.title)
		cctx := ctx
		if play {
			cctx = prompttest.Play(ctx, c.play...)
		}
		result, err := c.run(cctx)
		switch {
		case errors.Is(err, prompt.ErrCancelled):
			result, err = "prompt.ErrCancelled", nil
		case errors.Is(err, prompt.ErrNotInteractive):
			return err
		}
		if err != nil && result == nil {
			result = fmt.Sprintf("error: %v", err)
		}
		if result != nil {
			block("Returned", []string{fmt.Sprintf("%#v", result)})
		}
		block("Code", codeLines(c.code))
		if i == len(d.configs)-1 {
			break
		}
		if play {
			if term.Interactive() {
				time.Sleep(1500 * time.Millisecond)
			}
			continue
		}
		next, err := prompt.Confirm{Title: "Next: " + d.configs[i+1].title + "?", Default: true}.Run(ctx)
		if err != nil || !next {
			return err
		}
	}
	return nil
}

func width() int { return max(20, min(term.Width()-4, 72)) }

func heading(title, aside string) {
	fmt.Fprintln(out.Stderr)
	fmt.Fprintln(out.Stderr, view.Indent(view.Sections{{Title: title, Aside: aside}}.Render(width()), 2))
	fmt.Fprintln(out.Stderr)
}

func block(title string, lines []string) {
	fmt.Fprintln(out.Stderr)
	fmt.Fprintln(out.Stderr, view.Indent(theme.Bold(title), 2))
	for _, l := range lines {
		fmt.Fprintln(out.Stderr, view.Indent(l, 4))
	}
}

func codeLines(code string) []string {
	lines := strings.Split(strings.Trim(code, "\n"), "\n")
	for i, l := range lines {
		lines[i] = theme.Info(strings.ReplaceAll(l, "\t", "    "))
	}
	return lines
}

// show prints a static view the way the demo sets everything: in the gutter.
func show(s string) (any, error) {
	fmt.Fprintln(out.Stderr, view.Indent(s, 2))
	return nil, nil
}
