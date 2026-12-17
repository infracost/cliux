// Package theme is the cliux palette: semantic colors shared by every app,
// plus one accent each app picks.
package theme

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/infracost/cliux/internal/paint"
)

// Config is what an app may change.
type Config struct {
	Accent Accent // focus bar, bullets, the Enter keycap, the far end of a rule
}

// Accent is an app's mark color. On is the text drawn on the accent.
type Accent struct{ Dark, Light, On string }

var (
	// Amber is dram's accent.
	Amber = Accent{Dark: paint.AmberDark, Light: paint.AmberLight, On: paint.OnAccent}
	// Pink is the design-system brand, and the default.
	Pink = Accent{Dark: paint.BrandDark, Light: paint.BrandLight, On: paint.OnAccent}
)

// Configure sets the app's accent. Call it once in main. Optional.
func Configure(c Config) {
	a := c.Accent
	if a == (Accent{}) {
		a = Pink
	}
	if a.On == "" {
		a.On = paint.OnAccent
	}
	paint.SetAccent(paint.Accent(a))
}

// Palette is the palette resolved for the terminal's background.
type Palette struct {
	Brand, Info, Success, Warn, Fail, Muted, Text lipgloss.Color
	Accent, OnAccent                              lipgloss.Color
	Band, Rule                                    lipgloss.Color
}

// Colors is the palette resolved for the terminal's background, for lipgloss.
func Colors() Palette {
	a := paint.CurrentAccent()
	c := func(d, l string) lipgloss.Color { return lipgloss.Color(paint.Pick(d, l)) }
	return Palette{
		Brand:    c(paint.BrandDark, paint.BrandLight),
		Info:     c(paint.InfoDark, paint.InfoLight),
		Success:  c(paint.SuccessDark, paint.SuccessLight),
		Warn:     c(paint.WarnDark, paint.WarnLight),
		Fail:     c(paint.FailDark, paint.FailLight),
		Muted:    c(paint.MutedDark, paint.MutedLight),
		Text:     c(paint.TextDark, paint.TextLight),
		Accent:   c(a.Dark, a.Light),
		OnAccent: lipgloss.Color(a.On),
		Band:     c(paint.BandDark, paint.BandLight),
		Rule:     c(paint.RuleDark, paint.RuleLight),
	}
}

func fg(c lipgloss.Color, s string) string { return paint.Fg(string(c), s) }

// Brand returns s in the brand color.
func Brand(s string) string { return fg(Colors().Brand, s) }

// Info returns s in the info color.
func Info(s string) string { return fg(Colors().Info, s) }

// Success returns s in the success color.
func Success(s string) string { return fg(Colors().Success, s) }

// Warn returns s in the warning color.
func Warn(s string) string { return fg(Colors().Warn, s) }

// Fail returns s in the failure color.
func Fail(s string) string { return fg(Colors().Fail, s) }

// Muted returns s in the muted color.
func Muted(s string) string { return fg(Colors().Muted, s) }

// Accented returns s in the app's accent.
func Accented(s string) string { return fg(Colors().Accent, s) }

// Bold returns s in bold.
func Bold(s string) string { return paint.Bold(s) }

// Dim returns s faint, in the terminal's own text color.
func Dim(s string) string { return paint.Dim(s) }

// DisableColor turns color off everywhere, for an app's --no-color flag.
func DisableColor() { paint.Disable() }
