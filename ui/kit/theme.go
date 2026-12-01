package kit

import (
	"image/color"

	"github.com/egoist/mygo/ui"
)

func col(c color.NRGBA) ui.Color { return ui.Color{R: c.R, G: c.G, B: c.B, A: c.A} }

// accentInk is the accent for small text on the page, a card or its own tint (a
// badge, a selected chip). The light theme's accent reaches only 3.7:1 there,
// so its text is a shade darker; fills keep the accent.
func accentInk() color.NRGBA {
	if LightOn {
		return color.NRGBA{0x28, 0x54, 0xc1, 0xff}
	}
	return ColAccent
}

// AppTheme is the active palette (SetPalette) as a MyGo theme. Apply it with Context.SetTheme when the
// palette changes.
func AppTheme() *ui.Theme {
	var t *ui.Theme
	accentText := ui.RGB(0xff, 0xff, 0xff)
	if LightOn {
		t = ui.LightTheme()
	} else {
		t = ui.DarkTheme()
		// On the dark theme's lighter blue, white is too faint (3.2:1). As on
		// Android.
		accentText = ui.RGB(0x04, 0x1a, 0x4d)
	}
	t.Background = col(ColBg)
	t.Surface = col(ColBg2)
	t.SurfaceHover = col(ColBg3)
	t.SurfacePressed = col(ColBg4)
	t.Border = col(ColLine)
	t.Text = col(ColText)
	t.TextMuted = col(ColMuted)
	t.Accent = col(ColAccent)
	t.AccentText = accentText
	t.Danger = col(ColErr)
	t.Warning = col(ColWarn)
	t.Success = col(ColOK)
	t.Focus = col(ColAccent)
	t.Selection = ui.RGBA(ColAccent.R, ColAccent.G, ColAccent.B, 0.33)
	t.Radius = Radius
	t.FontSize = TextBase
	return t
}
