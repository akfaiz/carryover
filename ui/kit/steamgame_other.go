//go:build !windows && !darwin

package kit

import (
	"errors"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo"
)

// gdk holds the GTK/GDK functions MarkSteamGame calls; MyGo has loaded the
// libraries already, so opening them again only finds them.
var gdk struct {
	once sync.Once
	err  error

	realize    func(widget uintptr)
	getWindow  func(widget uintptr) uintptr
	atomIntern func(name string, onlyIfExists int32) uintptr
	propChange func(window, property, typ uintptr, format, mode int32, data *uint64, n int32)
}

func loadGDK() error {
	gdk.once.Do(func() {
		const flags = purego.RTLD_NOW | purego.RTLD_GLOBAL
		gtk, err := purego.Dlopen("libgtk-3.so.0", flags)
		if err != nil {
			gdk.err = err
			return
		}
		lib, err := purego.Dlopen("libgdk-3.so.0", flags)
		if err != nil {
			gdk.err = err
			return
		}
		defer func() {
			if r := recover(); r != nil { // RegisterLibFunc panics on a missing symbol
				gdk.err = errors.New("GDK has no window properties")
			}
		}()
		purego.RegisterLibFunc(&gdk.realize, gtk, "gtk_widget_realize")
		purego.RegisterLibFunc(&gdk.getWindow, gtk, "gtk_widget_get_window")
		purego.RegisterLibFunc(&gdk.atomIntern, lib, "gdk_atom_intern")
		purego.RegisterLibFunc(&gdk.propChange, lib, "gdk_property_change")
	})
	return gdk.err
}

// MarkSteamGame marks w as a window of the Steam app appID (the X11 property
// STEAM_GAME, which Steam's overlay sets on a game's windows). gamescope, in
// Game Mode, shows only the windows of the app Steam has in front, and finds
// the app of a window without the property through Steam's reaper among the
// parents of its process: a program that starts the game through Steam's
// command (`-- %command%`) is the reaper's parent, not its child, so without
// the mark its window never shows and the screen stays black. Call it on the
// UI goroutine. It changes nothing outside X11 (GDK sets no property on
// Wayland).
func MarkSteamGame(w *mygo.Window, appID uint32) error {
	if appID == 0 {
		return nil
	}
	if err := loadGDK(); err != nil {
		return err
	}
	widget := w.NativeHandle()
	if widget == 0 {
		return errors.New("no native window")
	}
	gdk.realize(widget) // the GdkWindow exists once the widget is realized
	win := gdk.getWindow(widget)
	if win == 0 {
		return errors.New("no GDK window")
	}
	const format32, propModeReplace = 32, 0
	data := uint64(appID) // format 32 is an array of C longs
	gdk.propChange(win, gdk.atomIntern("STEAM_GAME", 0), gdk.atomIntern("CARDINAL", 0), format32, propModeReplace, &data, 1)
	return nil
}
