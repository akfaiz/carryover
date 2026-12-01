package kit_test

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/ui/kit"
)

// luminance is a color's relative luminance, as contrast ratios use it.
func luminance(r, g, b uint8) float64 {
	ch := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*ch(r) + 0.7152*ch(g) + 0.0722*ch(b)
}

func contrast(a, b color.RGBA) float64 {
	x, y := luminance(a.R, a.G, a.B), luminance(b.R, b.G, b.B)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

// The gamepad's ring has to be seen on a primary button too: it is what says
// which choice A will make, and some choices overwrite saves. 3:1 against the
// button's fill, in both themes.
func TestPadRingStandsOutOnAPrimaryButton(t *testing.T) {
	t.Cleanup(func() { kit.SetPalette(kit.ThemeDark) })
	for _, theme := range []string{kit.ThemeDark, kit.ThemeLight} {
		kit.SetPalette(theme)
		nav := kit.NewNavigator(kit.NavigatorOptions{})
		var bounds ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(kit.AppTheme())
			c.Root().Background(c.Theme().Background)
			nav.Begin(c)
			defer nav.End(c)
			ui.Column(c).Padding(40).AlignItems(ui.Start).Children(func() {
				kit.Btn(c, nav, "keep", kit.BtnPrimary, nil, "Keep", func() {}, kit.BtnItem(kit.FocusSafe))
			})
		}, 300, 150)
		nav.Press(kit.PadDown) // the pad is in use: the focus is ringed
		for range 6 {
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
		}
		tt.Frame()
		a, ok := tt.AccessByRole(ui.RoleButton, "Keep")
		require.True(t, ok)
		bounds = a.Bounds

		img := tt.Image()
		y := int(bounds.Y + bounds.H/2)
		ring := img.RGBAAt(int(bounds.X)-1, y)
		fill := img.RGBAAt(int(bounds.X)+4, y)
		assert.GreaterOrEqual(t, contrast(ring, fill), 3.0, "%s: ring %v on fill %v", theme, ring, fill)
	}
}
