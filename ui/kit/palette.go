package kit

import (
	"image/color"
	"sync/atomic"
)

// Palette (kept from the previous web UI). The variables hold the active
// palette; setPalette swaps them, so widgets built afterwards pick it up.
var (
	ColBg     color.NRGBA
	ColBg2    color.NRGBA
	ColBg3    color.NRGBA
	ColBg4    color.NRGBA
	ColLine   color.NRGBA
	ColText   color.NRGBA
	ColMuted  color.NRGBA
	ColAccent color.NRGBA
	ColOK     color.NRGBA
	ColWarn   color.NRGBA
	ColErr    color.NRGBA

	ColHover color.NRGBA
	LightOn  bool
)

// Theme names stored in settings; themeSystem follows the system's light/dark
// preference (light when the system states none).
const (
	ThemeSystem = ""
	ThemeDark   = "dark"
	ThemeLight  = "light"
)

// SystemDark is the system's light/dark preference, kept up to date by
// watchSystemTheme.
var SystemDark atomic.Bool

func init() { SetPalette(ThemeDark) }

// PaletteFor returns the palette ("dark" or "light") for a stored theme setting.
func PaletteFor(setting string) string {
	switch setting {
	case ThemeDark, ThemeLight:
		return setting
	}
	if SystemDark.Load() {
		return ThemeDark
	}
	return ThemeLight
}

// SetPalette activates the "dark" or "light" palette.
func SetPalette(name string) {
	LightOn = name == ThemeLight
	if LightOn {
		ColBg = color.NRGBA{0xf5, 0xf6, 0xf9, 0xff}
		ColBg2 = color.NRGBA{0xe9, 0xeb, 0xf1, 0xff}
		ColBg3 = color.NRGBA{0xe0, 0xe3, 0xec, 0xff}
		ColBg4 = color.NRGBA{0xd2, 0xd6, 0xe2, 0xff}
		ColLine = color.NRGBA{0xc9, 0xcd, 0xd9, 0xff}
		ColText = color.NRGBA{0x1b, 0x1e, 0x28, 0xff}
		ColMuted = color.NRGBA{0x57, 0x5d, 0x6e, 0xff}
		ColAccent = color.NRGBA{0x2f, 0x62, 0xe0, 0xff}
		// Dark enough for 4.5:1 as small text on a card, also on a badge's tint.
		ColOK = color.NRGBA{0x0d, 0x69, 0x44, 0xff}
		ColWarn = color.NRGBA{0x85, 0x50, 0x00, 0xff}
		ColErr = color.NRGBA{0xac, 0x28, 0x28, 0xff}
		ColHover = color.NRGBA{0x00, 0x00, 0x00, 0x12}
		return
	}
	ColBg = color.NRGBA{0x0e, 0x0f, 0x14, 0xff}
	ColBg2 = color.NRGBA{0x15, 0x17, 0x1f, 0xff}
	ColBg3 = color.NRGBA{0x20, 0x23, 0x2d, 0xff}
	ColBg4 = color.NRGBA{0x2a, 0x2e, 0x3a, 0xff}
	ColLine = color.NRGBA{0x2a, 0x2e, 0x3a, 0xff}
	ColText = color.NRGBA{0xe7, 0xe9, 0xee, 0xff}
	ColMuted = color.NRGBA{0x8b, 0x90, 0xa0, 0xff}
	ColAccent = color.NRGBA{0x5b, 0x8c, 0xff, 0xff}
	ColOK = color.NRGBA{0x3c, 0xcf, 0x91, 0xff}
	ColWarn = color.NRGBA{0xf5, 0xb8, 0x4b, 0xff}
	ColErr = color.NRGBA{0xff, 0x6b, 0x6b, 0xff}
	ColHover = color.NRGBA{0xff, 0xff, 0xff, 0x12}
}
