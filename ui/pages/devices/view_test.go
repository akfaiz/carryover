package devices_test

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/internal/library"
	"github.com/akfaiz/carryover/services"
	"github.com/akfaiz/carryover/ui/env"
	"github.com/akfaiz/carryover/ui/internal/uitest"
	"github.com/akfaiz/carryover/ui/pages/devices"
	"github.com/akfaiz/carryover/ui/shell"
)

func newHarness(t *testing.T) *uitest.Harness {
	t.Helper()
	devices.AutosaveDelay = 20 * time.Millisecond
	h := uitest.New(t, shell.Config{
		Page:         func(e env.Env, _ string) env.Page { return devices.New(e) },
		AddGame:      func(env.Env) {},
		SyncProblems: func(env.Env, int, []services.SyncResult) {},
	})
	h.Tester.SetSize(1000, 2400)
	h.Open("/devices")
	settle(h)
	return h
}

// withDevice makes the library hold another device's settings for a game.
func withDevice(t *testing.T, h *uitest.Harness, gameID, id, name string) {
	t.Helper()
	_, err := h.Core.Library.UpdateDevice(gameID, id, func(d *library.DeviceConfig) {
		d.DeviceName = name
		d.Paths["saves"] = "/elsewhere"
	})
	require.NoError(t, err)
}

func settle(h *uitest.Harness) {
	for range 3 {
		h.Settle()
		time.Sleep(10 * time.Millisecond)
	}
}

func TestDevicesShowsThisDeviceAndNoOthers(t *testing.T) {
	h := newHarness(t)
	for _, want := range []string{"Devices", "This device", "Device ID", "Other devices", "No other devices."} {
		assert.Contains(t, h.Texts(), want)
	}
	assert.Contains(t, h.Texts(), h.Shell.Sync().GetSettings().DeviceID)
}

func TestOtherDevicesCanBeForgotten(t *testing.T) {
	h := newHarness(t)
	g := h.AddGame("Game A", t.TempDir())
	withDevice(t, h, g.ID, "deck", "Steam Deck")
	withDevice(t, h, g.ID, "nameless", "")
	h.Open("/devices")
	settle(h)
	assert.Contains(t, h.Texts(), "Steam Deck")
	assert.Contains(t, h.Texts(), "Unnamed device")
	assert.NotContains(t, h.Texts(), "No other devices.")

	require.NoError(t, h.Tester.Click("Forget…"))
	settle(h)
	assert.Contains(t, h.Texts(), "Forget device")
	warned := false
	for _, text := range h.Texts() {
		warned = warned || strings.Contains(text, "so it may still be in use")
	}
	assert.True(t, warned, "set up just now: it may be in use")
	h.Click("Forget")
	settle(h)
	assert.Contains(t, h.Texts(), "Device forgotten")
}

func TestAnEarlierInstallCanBeTakenOver(t *testing.T) {
	h := newHarness(t)
	g := h.AddGame("Game A", t.TempDir())
	withDevice(t, h, g.ID, "old", "Phone")
	h.Open("/devices")
	settle(h)

	require.NoError(t, h.Tester.Click("Take over settings…"))
	settle(h)
	assert.Contains(t, h.Texts(), "Use the settings of Phone here")
	h.Click("Take over settings")
	settle(h)
	assert.Contains(t, h.Texts(), "This device now has the settings of Phone.")
}

// The name saves after a pause in typing, and the sidebar shows it.
func TestTheDeviceNameSavesByItself(t *testing.T) {
	h := newHarness(t)
	h.Shell.Navigator().Handle([2]any{"devices", "name"}).Focus()
	h.Settle()
	h.Tester.Key(ui.Cmd, ui.KeyA)
	h.Tester.Type("Living room PC")
	h.Settle()
	time.Sleep(100 * time.Millisecond)
	settle(h)
	require.Equal(t, "Living room PC", h.Shell.Sync().GetSettings().DeviceName)
	assert.Contains(t, h.Texts(), "Saved")
	assert.Contains(t, h.Texts(), "Living room PC", "in the sidebar")
}

// A device on another platform keeps its saves elsewhere: it can only be
// forgotten, not taken over.
func TestADeviceOnAnotherPlatformCanOnlyBeForgotten(t *testing.T) {
	h := newHarness(t)
	g := h.AddGame("Game A", t.TempDir())
	withDevice(t, h, g.ID, "pc", "Gaming PC")
	other := "android"
	if runtime.GOOS == "android" {
		other = "windows"
	}
	_, err := h.Core.Library.RegisterDevice("pc", "Gaming PC", other, time.Now().UTC())
	require.NoError(t, err)
	h.Open("/devices")
	settle(h)
	assert.Contains(t, h.Texts(), "Gaming PC")
	assert.Contains(t, h.Texts(), "Forget…")
	assert.NotContains(t, h.Texts(), "Take over settings…")
}
