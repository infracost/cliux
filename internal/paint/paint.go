// Package paint holds the palette hexes, the background and the escape codes
// that theme, view, prompt and spinner share.
package paint

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

// Palette entries, copied byte for byte from dram's internal/ui/colors.go.
const (
	BrandDark   = "#FC5B9B" // pink.400
	InfoDark    = "#60A5FA" // blue.400
	SuccessDark = "#10D9A0" // green.300
	WarnDark    = "#FFBA08" // amber.200
	FailDark    = "#F66C69" // red.400
	MutedDark   = "#8896B4" // fg.subtle
	TextDark    = "#DCDCDC" // fg

	BrandLight   = "#4F46E5" // iris.600
	InfoLight    = "#1357A1" // blue.700
	SuccessLight = "#06684D" // green.700
	WarnLight    = "#774F04" // amber.700
	FailLight    = "#A01F1E" // red.700
	MutedLight   = "#4A4845" // fg.muted
	TextLight    = "#171512" // fg

	// Marks and rules, never text.
	AmberDark    = "#FFB433"
	AmberLight   = "#C47710"
	OnAccent     = "#14150D"
	BandDark     = "#33323B"
	BandLight    = "#DCDFE8"
	RuleDark     = "#A9A8A4"
	RuleLight    = "#67687A"
	RuleMidDark  = "#4C4C53"
	RuleMidLight = "#C6C5CA"
)

// Reset ends every style.
const Reset = "\x1b[0m"

// Accent is an app's mark color. On is the text drawn on it.
type Accent struct{ Dark, Light, On string }

var accent atomic.Pointer[Accent]

// SetAccent sets the app's accent.
func SetAccent(a Accent) { accent.Store(&a) }

// CurrentAccent is the app's accent; the brand pink when unset.
func CurrentAccent() Accent {
	if a := accent.Load(); a != nil {
		return *a
	}
	return Accent{Dark: BrandDark, Light: BrandLight, On: OnAccent}
}

var disabled atomic.Bool

// Disable turns color off everywhere.
func Disable() { disabled.Store(true) }

// Enabled is false after Disable or under NO_COLOR.
func Enabled() bool { return !disabled.Load() && os.Getenv("NO_COLOR") == "" }

var (
	bgOnce sync.Once
	dark   atomic.Bool
)

// Dark reports whether the terminal background is dark. The first call
// probes, and only when stderr is a terminal.
func Dark() bool {
	bgOnce.Do(probe)
	return dark.Load()
}

// SetDark fixes the background, for tests.
func SetDark(d bool) {
	bgOnce.Do(func() {})
	dark.Store(d)
}

func probe() {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("INFRACOST_TERMINAL_BACKGROUND"))) {
	case "light":
		dark.Store(false)
	case "dark":
		dark.Store(true)
	default:
		d := true
		if term.IsTerminal(int(os.Stderr.Fd())) {
			d = lipgloss.NewRenderer(os.Stderr).HasDarkBackground()
		}
		dark.Store(d)
	}
	lipgloss.SetHasDarkBackground(dark.Load())
}

// Pick returns the entry for the current background.
func Pick(darkHex, lightHex string) string {
	if Dark() {
		return darkHex
	}
	return lightHex
}

// RGB reads a "#RRGGBB" entry.
func RGB(hex string) [3]int {
	n, _ := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	return [3]int{int(n >> 16), int(n >> 8 & 0xff), int(n & 0xff)}
}

// FgCode is the 24-bit foreground escape for rgb.
func FgCode(c [3]int) string { return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", c[0], c[1], c[2]) }

// BgCode is the 24-bit background escape for rgb.
func BgCode(c [3]int) string { return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", c[0], c[1], c[2]) }

// Wrap paints s with code. Inner resets re-apply code, so an outer style
// (a band behind a row) runs unbroken over inner colors.
func Wrap(code, s string) string {
	if !Enabled() || s == "" {
		return s
	}
	for strings.HasSuffix(s, Reset) {
		s = strings.TrimSuffix(s, Reset)
	}
	return code + strings.ReplaceAll(s, Reset, Reset+code) + Reset
}

// Fg paints s in hex.
func Fg(hex, s string) string { return Wrap(FgCode(RGB(hex)), s) }

// Bg sets s on a hex background.
func Bg(hex, s string) string { return Wrap(BgCode(RGB(hex)), s) }

// Bold sets s in bold.
func Bold(s string) string { return Wrap("\x1b[1m", s) }

// Dim sets s faint.
func Dim(s string) string { return Wrap("\x1b[2m", s) }
