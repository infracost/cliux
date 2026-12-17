package prompt

import (
	"io"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/infracost/cliux/internal/paint"
	"github.com/infracost/cliux/theme"
	"github.com/muesli/termenv"
)

// newText is a one-line text box in the cliux palette. It paints in 24-bit;
// fitted steps the colors down for stderr.
func newText(placeholder, value string, masked bool, limit int) textinput.Model {
	r := lipgloss.NewRenderer(io.Discard)
	r.SetColorProfile(termenv.TrueColor)
	if !paint.Enabled() {
		r.SetColorProfile(termenv.Ascii)
	}
	ti := textinput.New()
	ti.Prompt = ""
	ti.Placeholder = placeholder
	ti.CharLimit = limit
	if masked {
		ti.EchoMode = textinput.EchoPassword
		ti.EchoCharacter = '•'
	}
	c := theme.Colors()
	ti.PromptStyle = r.NewStyle()
	ti.TextStyle = r.NewStyle()
	ti.PlaceholderStyle = r.NewStyle().Foreground(c.Muted)
	ti.CompletionStyle = r.NewStyle().Foreground(c.Muted)
	ti.Cursor.Style = r.NewStyle()
	ti.Cursor.TextStyle = r.NewStyle()
	ti.SetValue(value)
	ti.Focus()
	return ti
}
