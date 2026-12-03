package flows_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/akfaiz/carryover/services"
	"github.com/akfaiz/carryover/ui/env"
	"github.com/akfaiz/carryover/ui/flows"
)

// browser records the addresses a flow opens instead of opening them.
type browser struct {
	env.Env

	err    error
	opened []string
}

func (b *browser) OpenURL(url string) error {
	b.opened = append(b.opened, url)
	return b.err
}

func TestOpenSteamStartsTheGame(t *testing.T) {
	h := newHarness(t)
	b := &browser{Env: h.Shell}
	flows.OpenSteam(b, services.GameView{Name: "Celeste", StoreAppID: "504230"})
	h.Settle()
	assert.Equal(t, []string{"steam://rungameid/504230"}, b.opened)
	assert.Contains(t, h.Texts(), "Starting Celeste in Steam…")

	b.err = errors.New("no handler for steam links")
	flows.OpenSteam(b, services.GameView{Name: "Celeste", StoreAppID: "504230"})
	h.Settle()
	assert.Contains(t, h.Texts(), "no handler for steam links")
}

func TestOtherLauncherImportsWithNothingInstalled(t *testing.T) {
	// An empty home: whatever launchers this machine has are not seen.
	home := t.TempDir()
	for _, name := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "XDG_CONFIG_HOME", "XDG_DATA_HOME"} {
		t.Setenv(name, home)
	}
	for _, tc := range []struct {
		show        func(env.Env)
		title, none string
	}{
		{flows.ShowHeroicImport, "Add from Heroic library", "No installed Heroic games found on this device."},
		{flows.ShowLutrisImport, "Add from Lutris library", "No installed Lutris games found on this device."},
		{flows.ShowBottlesImport, "Add from Bottles", "No programs found in your bottles on this device."},
	} {
		h := newHarness(t)
		tc.show(h.Shell)
		h.Settle()
		assert.Contains(t, h.Texts(), tc.title)
		assert.Contains(t, h.Texts(), tc.none)
		h.Click("Close")
		assert.False(t, h.Shell.Dialogs().Open())
	}
}
