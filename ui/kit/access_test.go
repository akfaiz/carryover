package kit_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/ui/kit"
)

func TestTextZoom(t *testing.T) {
	for _, tc := range []struct {
		name        string
		scale, w, h float32
		want        float32
	}{
		{"usual size", 1, 1280, 800, 1},
		{"smaller than usual is left alone", 0.8, 1280, 800, 1},
		{"fits", 1.25, 1280, 800, 1.25},
		{"as far as the width takes it", 2, 1280, 1200, 1.6},
		{"as far as the height takes it", 2, 1920, 600, 1.2},
		{"a window below the layout is never shrunk", 2, 700, 400, 1},
		{"a large window takes all of it", 2, 1920, 1080, 2},
	} {
		assert.InDelta(t, tc.want, kit.TextZoom(tc.scale, tc.w, tc.h, 800, 500), 0.001, tc.name)
	}
}

// The shell finds the window's width from the zoomed one, so the rounding of
// that must not give another zoom the next frame, which would never settle.
func TestTextZoomSettles(t *testing.T) {
	for w := float32(800); w < 2000; w += 7 {
		z := kit.TextZoom(2.25, w, 2000, 800, 500)
		again := kit.TextZoom(2.25, (w/z)*z, (2000/z)*z, 800, 500)
		require.InDelta(t, z, again, 0, "width %v", w)
	}
}

// High contrast strengthens borders and secondary text; the accent stays
// Carryover's, whatever the desktop's is.
func TestWithContrast(t *testing.T) {
	base := kit.AppTheme()
	accent := ui.RGB(0xe8, 0x11, 0x23)

	plain := kit.WithContrast(kit.AppTheme(), ui.Preferences{Accent: accent, TextScale: 2})
	assert.Equal(t, base.Accent, plain.Accent)
	assert.Equal(t, base.Border, plain.Border)
	assert.InDelta(t, base.FontSize, plain.FontSize, 0, "text size is the window's zoom")

	high := kit.WithContrast(kit.AppTheme(), ui.Preferences{Accent: accent, HighContrast: true})
	assert.Equal(t, base.Accent, high.Accent)
	assert.NotEqual(t, base.Border, high.Border)
	assert.NotEqual(t, base.TextMuted, high.TextMuted)
}

// A text field inside Labeled is named by that label, not by its placeholder,
// which is only an example of what to type.
func TestLabeledNamesItsField(t *testing.T) {
	nav := kit.NewNavigator(kit.NavigatorOptions{})
	var a, b string
	tt := ui.NewTester(func(c *ui.Context) {
		nav.Begin(c)
		defer nav.End(c)
		ui.Column(c).Children(func() {
			kit.Labeled(c, "Arguments", func() { kit.Field(c, nav, "a", &a, "-windowed") })
			kit.Field(c, nav, "b", &b, "Search")
		})
	}, 400, 300)

	_, ok := tt.AccessByRole(ui.RoleTextField, "Arguments")
	assert.True(t, ok, "named by the label")
	_, ok = tt.AccessByRole(ui.RoleTextField, "Search")
	assert.True(t, ok, "named by the placeholder without a label")
}
