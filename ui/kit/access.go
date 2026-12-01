package kit

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// WithContrast is t following the desktop's high contrast setting in p:
// stronger borders and secondary text and an opaque focus ring. The rest of p
// is left out: the accent stays Carryover's, and the text size is the window's
// zoom (TextZoom).
func WithContrast(t *ui.Theme, p ui.Preferences) *ui.Theme {
	return t.WithPreferences(ui.Preferences{HighContrast: p.HighContrast})
}

// TextZoom is the zoom (ui.Context.SetZoom) that follows the desktop's text
// size in a window of width x height DIPs (unzoomed) whose layout needs at
// least minW x minH. It zooms the whole content, as a browser does, so that the
// fixed text sizes and the controls around them grow together; a window too
// small for all of textScale gets as much as it can take. It is never below 1.
func TextZoom(textScale, width, height, minW, minH float32) float32 {
	z := min(textScale, width/minW, height/minH)
	if z <= 1 {
		return 1
	}
	// Rounded down to a hundredth, with room for the error of a width worked
	// out from the zoomed one: another zoom each frame would never settle.
	return float32(math.Floor(float64(z)*100+0.01) / 100)
}
