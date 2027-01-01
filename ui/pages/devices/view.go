package devices

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/akfaiz/carryover/services"
	"github.com/akfaiz/carryover/ui/components"
	"github.com/akfaiz/carryover/ui/env"
	"github.com/akfaiz/carryover/ui/i18n"
	"github.com/akfaiz/carryover/ui/kit"
	"github.com/akfaiz/carryover/ui/store"
)

// AutosaveDelay is how long after the last keystroke the name is saved. Tests
// shorten it.
var AutosaveDelay = 600 * time.Millisecond

// Page is the Devices page. The name saves by itself after a pause in typing.
type Page struct {
	u      env.Env
	vm     *ViewModel
	scroll ui.ScrollState
	reflow kit.Reflow // devices forgotten

	name    string // what the name field shows
	stored  string // the name the field was last given from the ViewModel
	seen    string // the field as of the last frame
	later   func()
	savedAt time.Time
}

// New returns the Devices page.
func New(u env.Env) *Page {
	p := &Page{u: u}
	sync := u.Sync()
	p.vm = NewViewModel(Deps{
		Devices:  sync.Devices,
		Settings: sync.GetSettings,
		Save:     sync.SaveSettings,
		Forget:   sync.ForgetDevice,
		Reuse:    sync.ReuseDevice,
		Run:      func(work func() error, done func(error)) { kit.Async0(work, done) },
		Changed:  kit.Redraw,
		Refresh:  u.Store().Refresh,
		Saved: func() {
			p.savedAt = time.Now()
			time.AfterFunc(2500*time.Millisecond, func() { kit.OnUI(func() {}) }) // draw again to hide the note
		},
		Error: u.ToastErr,
	})
	p.later = kit.Debounce(AutosaveDelay, func() { p.vm.SaveName(func() string { return p.name }) })
	p.vm.Reload()
	return p
}

// Scroll is the page's scroll container, which the pad's right stick scrolls.
func (p *Page) Scroll() *ui.ScrollState { return &p.scroll }

// StateChanged reads the devices again when the library changed under the
// page (another device synced it).
func (p *Page) StateChanged(what store.Topic) {
	if what == store.Library {
		p.vm.Reload()
	}
}

// follow gives the field the stored name when it changed (loaded, or taken
// over from another device), unless something else was typed meanwhile; and
// saves a change typed since the last frame, after a pause.
func (p *Page) follow() {
	if n := p.vm.This().Name; n != p.stored {
		if p.name == p.stored {
			p.name = n
		}
		p.stored = n
		p.seen = p.name
	}
	if p.name != p.seen {
		p.seen = p.name
		p.later()
	}
}

// View draws the page.
func (p *Page) View(c *ui.Context) {
	nav := p.u.Navigator()
	kit.Page(c, kit.PageForm, &p.scroll, func() {
		kit.PageHead(c, nav, nil, "", i18n.L("Devices"), func() {
			if !p.savedAt.IsZero() && time.Since(p.savedAt) < 2500*time.Millisecond {
				kit.IconLine(c, kit.IconCheck, i18n.L("Saved"), c.Theme().Success)
			}
		})
		if !p.vm.Loaded() {
			kit.Muted(c, i18n.L("Loading…"))
			return
		}
		p.follow()
		kit.Card(c, i18n.L("This device"), func() {
			kit.Labeled(c, i18n.L("Device name (shown on other devices and in backups)"), func() {
				kit.Field(c, nav, [2]any{"devices", "name"}, &p.name, "")
			})
			kit.Labeled(c, i18n.L("Device ID"), func() { kit.Mono(c, p.vm.This().ID) })
		})
		p.others(c)
	})
}

// others lists the other devices the library holds settings of: forget one
// that is gone, or make this device an earlier install of itself again
// (reinstalling Carryover or clearing its data gives a device a new ID).
func (p *Page) others(c *ui.Context) {
	others := p.vm.Others()
	var ids strings.Builder
	for _, d := range others {
		fmt.Fprintln(&ids, d.ID)
	}
	p.reflow.Watch(c, ids.String())
	p.reflow.Box(kit.Card(c.Key("devices-others"), i18n.L("Other devices"), func() {
		kit.Muted(c, i18n.L("Devices with games or emulators set up in your library. Reinstalling Carryover or clearing its data makes a device start over as a new one: choose \"Take over settings\" on its earlier entry to get its settings back, and forget devices you no longer use."))
		for i, d := range others {
			p.row(c, i == 0, d)
		}
		if len(others) == 0 {
			kit.Muted(c, i18n.L("No other devices."))
		}
	}))
}

// deviceName is a device's name, or a stand-in when it has none.
func deviceName(d services.DeviceView) string {
	if d.Name == "" {
		return i18n.L("Unnamed device")
	}
	return d.Name
}

func (p *Page) row(c *ui.Context, first bool, d services.DeviceView) {
	nav := p.u.Navigator()
	name := deviceName(d)
	button := func(key string, kind kit.BtnKind, label string, action func()) {
		kit.Btn(c, nav, [3]any{"device", d.ID, key}, kind, nil, label, action, kit.BtnDisabled(p.vm.Busy()))
	}
	p.reflow.Row(kit.ListRow(c, d.ID, first, name, func() {
		if d.SameName {
			kit.Badge(c, i18n.L("Same name as this device"), kit.BadgeInfo)
		}
		kit.Small(c, i18n.L("Last change {{.When}} · games: {{.Games}} · emulators: {{.Emulators}}",
			map[string]any{"When": components.FmtDate(d.LastSeen), "Games": d.Games, "Emulators": d.Emulators}))
	}, func() {
		// Only a device on this platform can be this one: save folders differ
		// from one platform to another.
		if d.CanReuse {
			button("reuse", kit.BtnSecondary, i18n.L("Take over settings…"), func() {
				components.ConfirmDanger(p.u, components.ConfirmOpts{
					Title: i18n.L("Use the settings of {{.Name}} here", map[string]any{"Name": name}),
					Message: i18n.L("This device takes over the game and emulator settings of {{.Name}} (where both have settings for a game, the newer ones stay), and {{.Name}} is removed from the list on every device. Saves are not touched.",
						map[string]any{"Name": name}),
					Action: i18n.L("Take over settings"),
					OnConfirm: func(bool) {
						p.vm.Reuse(d.ID, func() {
							p.u.Toast(i18n.L("This device now has the settings of {{.Name}}.", map[string]any{"Name": name}), kit.ToastOK)
						})
					},
				})
			})
		}
		button("forget", kit.BtnDanger, i18n.L("Forget…"), func() {
			var warning string
			if d.Recent {
				warning = i18n.L("{{.Name}} last changed its settings on {{.When}}, so it may still be in use. If you forget it, its games have to be set up on it again.",
					map[string]any{"Name": name, "When": components.FmtDate(d.LastSeen)})
			}
			components.ConfirmDanger(p.u, components.ConfirmOpts{
				Title:   i18n.L("Forget device"),
				Warning: warning,
				Message: i18n.L("Remove {{.Name}} and its game and emulator settings from the library on every device? Its cloud saves and backups are kept. Only forget a device you no longer use: one still in use loses its setup too.",
					map[string]any{"Name": name}),
				Action: i18n.L("Forget"),
				OnConfirm: func(bool) {
					p.vm.Forget(d.ID, func() { p.u.Toast(i18n.L("Device forgotten"), kit.ToastOK) })
				},
			})
		})
	}))
}
