package theme

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/infracost/cliux/internal/paint"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// aa is the WCAG AA ratio for body text.
const aa = 4.5

// The lightest mainstream dark theme (One Dark), and pure white.
const (
	refDark  = "#282C34"
	refLight = "#FFFFFF"
)

func TestPaletteMeetsAA(t *testing.T) {
	dark := map[string]string{
		"brand": paint.BrandDark, "info": paint.InfoDark, "success": paint.SuccessDark,
		"warn": paint.WarnDark, "fail": paint.FailDark, "muted": paint.MutedDark, "text": paint.TextDark,
	}
	light := map[string]string{
		"brand": paint.BrandLight, "info": paint.InfoLight, "success": paint.SuccessLight,
		"warn": paint.WarnLight, "fail": paint.FailLight, "muted": paint.MutedLight, "text": paint.TextLight,
	}
	for _, tc := range []struct {
		mode, bg string
		palette  map[string]string
	}{{"dark", refDark, dark}, {"light", refLight, light}} {
		for role, hex := range tc.palette {
			t.Run(tc.mode+"/"+role, func(t *testing.T) {
				got := contrast(t, hex, tc.bg)
				assert.GreaterOrEqual(t, got, aa, "%s on %s is %.2f, below AA", hex, tc.bg, got)
			})
		}
	}
}

// Dram's render golden files and its plugin's palette.ts hold these hexes.
// They must not move.
func TestPaletteMatchesDram(t *testing.T) {
	assert.Equal(t, []string{"#FC5B9B", "#60A5FA", "#10D9A0", "#FFBA08", "#F66C69", "#8896B4", "#DCDCDC"},
		[]string{paint.BrandDark, paint.InfoDark, paint.SuccessDark, paint.WarnDark, paint.FailDark, paint.MutedDark, paint.TextDark})
	assert.Equal(t, []string{"#4F46E5", "#1357A1", "#06684D", "#774F04", "#A01F1E", "#4A4845", "#171512"},
		[]string{paint.BrandLight, paint.InfoLight, paint.SuccessLight, paint.WarnLight, paint.FailLight, paint.MutedLight, paint.TextLight})
	assert.Equal(t, Accent{Dark: "#FFB433", Light: "#C47710", On: "#14150D"}, Amber)
}

func TestColorFunctions(t *testing.T) {
	paint.SetDark(true)
	t.Setenv("NO_COLOR", "")
	assert.Equal(t, "\x1b[38;2;16;217;160mok\x1b[0m", Success("ok"))
	paint.SetDark(false)
	assert.Equal(t, "\x1b[38;2;6;104;77mok\x1b[0m", Success("ok"))
	t.Setenv("NO_COLOR", "1")
	assert.Equal(t, "ok", Success("ok"))
	assert.Equal(t, "ok", Bold("ok"))
}

func TestConfigureSetsTheAccent(t *testing.T) {
	t.Cleanup(func() { Configure(Config{}) })
	paint.SetDark(true)
	assert.Equal(t, paint.BrandDark, string(Colors().Accent))
	Configure(Config{Accent: Amber})
	assert.Equal(t, "#FFB433", string(Colors().Accent))
	paint.SetDark(false)
	assert.Equal(t, "#C47710", string(Colors().Accent))
	Configure(Config{Accent: Accent{Dark: "#00FF00", Light: "#008800"}})
	assert.Equal(t, paint.OnAccent, string(Colors().OnAccent))
}

func contrast(t *testing.T, a, b string) float64 {
	t.Helper()
	x, y := luminance(t, a), luminance(t, b)
	if x < y {
		x, y = y, x
	}
	return math.Round((x+0.05)/(y+0.05)*100) / 100
}

func luminance(t *testing.T, hex string) float64 {
	t.Helper()
	n, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	require.NoError(t, err)
	linear := func(v float64) float64 {
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	r, g, b := linear(float64(n>>16)/255), linear(float64(n>>8&0xff)/255), linear(float64(n&0xff)/255)
	return 0.2126*r + 0.7152*g + 0.0722*b
}
