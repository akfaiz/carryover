package kit_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/ui/kit"
)

// A dialog taller than the window gives up room from its list or scroll box,
// so the buttons under it stay inside the window, which can be as small as
// 900 x 600.
func TestTallDialogKeepsItsButtonsInTheWindow(t *testing.T) {
	const w, h = 900, 600
	rows := func(c *ui.Context) {
		for i := range 40 {
			ui.Text(c.Key(i), fmt.Sprintf("row %d", i)).Height(40)
		}
	}
	// A box of its own height, and one in a column of the dialog's (the cloud
	// wizard keeps its footer under the box).
	for name, body := range map[string]func(c *ui.Context){
		"scroll box":   func(c *ui.Context) { kit.ScrollBox(c, 480, 8, func() { rows(c) }) },
		"short window": func(c *ui.Context) { kit.ScrollBox(c, 560, 0, func() { rows(c) }) },
	} {
		t.Run(name, func(t *testing.T) {
			nav := kit.NewNavigator(kit.NavigatorOptions{})
			var dialogs kit.Dialogs
			dialogs.Show(&kit.Dialog{Title: "Add from a library", Wide: true, Body: func(c *ui.Context, nav *kit.Navigator) {
				kit.Muted(c, strings.Repeat("An introduction that takes a few lines of the dialog. ", 8))
				body(c)
				kit.Footer(c, func() { kit.Btn(c, nav, "close", kit.BtnSecondary, nil, "Close", func() {}) })
			}})
			tt := ui.NewTester(func(c *ui.Context) {
				nav.Begin(c)
				defer nav.End(c)
				dialogs.View(c, nav)
			}, w, h)
			for range 8 {
				tt.Advance(200 * time.Millisecond)
			}
			tt.Frame()

			b, ok := tt.AccessByRole(ui.RoleButton, "Close")
			require.True(t, ok)
			assert.InDelta(t, kit.ControlHeight, b.Bounds.H, 1, "all of the button shows")
			// The window less the modal's margin and padding, and the content's.
			assert.LessOrEqual(t, b.Bounds.Y+b.Bounds.H, float32(h-40), "inside the dialog")
		})
	}
}
