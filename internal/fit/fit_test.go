package fit

import (
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/stretchr/testify/assert"
)

func TestTo(t *testing.T) {
	s := "\x1b[38;2;16;217;160mok\x1b[0m"
	assert.Equal(t, s, To(colorprofile.TrueColor, s))
	assert.Equal(t, "ok", To(colorprofile.NoTTY, s))
	assert.Regexp(t, `^\x1b\[(3|9)[0-7]mok\x1b\[m$`, To(colorprofile.ANSI, s))
	assert.NotContains(t, To(colorprofile.Ascii, s), "38;")
}
