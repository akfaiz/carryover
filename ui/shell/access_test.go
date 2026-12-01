package shell_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/services"
	"github.com/akfaiz/carryover/ui/env"
	"github.com/akfaiz/carryover/ui/internal/uitest"
	"github.com/akfaiz/carryover/ui/kit"
	"github.com/akfaiz/carryover/ui/shell"
)

// The window follows the desktop's text size and high contrast, and keeps
// Carryover's accent.
func TestShellFollowsTextSizeAndContrast(t *testing.T) {
	var zoom float32
	var theme ui.Theme
	h := uitest.New(t, shell.Config{
		Page: func(env.Env, string) env.Page {
			return &lookPage{func(c *ui.Context) {
				zoom, theme = c.Zoom(), *c.Theme()
				ui.Text(c, "Sample text")
			}}
		},
		AddGame:      func(env.Env) {},
		SyncProblems: func(env.Env, int, []services.SyncResult) {},
	})
	h.Tester.SetSize(1280, 800)
	h.Settle()
	usual, ok := h.Tester.Find("Sample text")
	require.True(t, ok)
	plain := theme
	assert.InDelta(t, 1, zoom, 0.001)

	accent := ui.RGB(0xe8, 0x11, 0x23)
	h.Tester.SetPreferences(ui.Preferences{TextScale: 1.25, Accent: accent})
	h.Settle()
	assert.InDelta(t, 1.25, zoom, 0.001)
	bigger, ok := h.Tester.Find("Sample text")
	require.True(t, ok)
	assert.InDelta(t, usual.H*1.25, bigger.H, 0.5)
	assert.Equal(t, plain.Accent, theme.Accent)

	// More than the window takes: as far as leaves the main window's minimum
	// size, 900 x 600.
	h.Tester.SetPreferences(ui.Preferences{TextScale: 2.25})
	h.Settle()
	assert.InDelta(t, 1.33, zoom, 0.001)
	assert.False(t, h.Tester.FramePending(), "the zoom settles")

	h.Tester.SetPreferences(ui.Preferences{TextScale: 1, HighContrast: true})
	h.Settle()
	assert.InDelta(t, 1, zoom, 0.001)
	assert.NotEqual(t, plain.Border, theme.Border)
	assert.Equal(t, kit.AppTheme().Accent, theme.Accent)

	h.Tester.SetPreferences(ui.Preferences{})
	h.Settle()
	assert.Equal(t, plain.Border, theme.Border)
}

// lookPage is a page that only draws.
type lookPage struct{ view func(c *ui.Context) }

func (p *lookPage) View(c *ui.Context) { p.view(c) }
