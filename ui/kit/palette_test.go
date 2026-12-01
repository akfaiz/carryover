package kit

import (
	"image/color"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func relLuminance(c color.NRGBA) float64 {
	ch := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*ch(c.R) + 0.7152*ch(c.G) + 0.0722*ch(c.B)
}

func ratio(a, b color.NRGBA) float64 {
	x, y := relLuminance(a), relLuminance(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

// tinted is fg at alpha a over bg, as a badge's or a selected chip's
// background is.
func tinted(fg, bg color.NRGBA, a float64) color.NRGBA {
	mix := func(f, b uint8) uint8 { return uint8(math.Round(float64(f)*a + float64(b)*(1-a))) }
	return color.NRGBA{mix(fg.R, bg.R), mix(fg.G, bg.G), mix(fg.B, bg.B), 0xff}
}

// Small colored text keeps 4.5:1 in the light theme: on the page, on a card
// and on its own tint, as in a badge or a selected chip.
func TestLightTextContrast(t *testing.T) {
	t.Cleanup(func() { SetPalette(ThemeDark) })
	SetPalette(ThemeLight)
	surfaces := map[string]color.NRGBA{"page": ColBg, "card": ColBg2}

	for name, fg := range map[string]color.NRGBA{"ok": ColOK, "warn": ColWarn, "error": ColErr, "secondary": ColMuted, "accent": accentInk()} {
		for where, bg := range surfaces {
			assert.GreaterOrEqual(t, ratio(fg, bg), 4.5, "%s on the %s", name, where)
		}
		badge := fg
		if name == "accent" {
			badge = ColAccent // an accent badge is tinted in the accent itself
		}
		assert.GreaterOrEqual(t, ratio(fg, tinted(badge, ColBg2, 0.15)), 4.5, "%s badge on a card", name)
	}
	assert.GreaterOrEqual(t, ratio(accentInk(), tinted(ColAccent, ColBg, 0.18)), 4.5, "selected chip on the page")
}
