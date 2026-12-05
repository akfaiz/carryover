package services

import (
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/internal/library"
)

// withDevice adds another device's settings to the game.
func withDevice(t *testing.T, e syncEnv, id, name string) {
	t.Helper()
	_, err := e.c.Library.UpdateDevice(e.id, id, func(d *library.DeviceConfig) {
		d.DeviceName = name
		d.Paths["saves"] = "/elsewhere"
	})
	require.NoError(t, err)
}

func TestDevicesMarksEarlierInstalls(t *testing.T) {
	e := newSyncEnv(t)
	st := e.c.Settings.Get()
	st.DeviceName = "Phone"
	_, err := e.svc.SaveSettings(st)
	require.NoError(t, err)
	assert.Equal(t, "Phone", e.c.Library.DeviceName(e.c.DeviceID(), ""), "a rename updates this device's record")
	withDevice(t, e, "deck", "steamdeck")
	withDevice(t, e, "old", "phone")

	devs := e.svc.Devices()
	require.Len(t, devs, 3)
	assert.True(t, devs[0].This)
	assert.Equal(t, e.c.DeviceID(), devs[0].ID)
	assert.Equal(t, 1, devs[0].Games)
	assert.Equal(t, "old", devs[1].ID, "a device of the same name comes first")
	assert.True(t, devs[1].SameName)
	assert.False(t, devs[2].SameName)
}

func TestForgetAndReuseDevice(t *testing.T) {
	e := newSyncEnv(t)
	withDevice(t, e, "deck", "steamdeck")
	withDevice(t, e, "old", "Phone")
	own := e.c.DeviceID()

	require.ErrorIs(t, e.svc.ForgetDevice(own), ErrThisDevice)
	require.NoError(t, e.svc.ForgetDevice("deck"))
	require.ErrorIs(t, e.svc.ForgetDevice("deck"), ErrUnknownDevice)

	require.NoError(t, e.svc.ReuseDevice("old"))
	assert.Equal(t, own, e.c.DeviceID(), "this device keeps its own id")
	devs := e.svc.Devices()
	require.Len(t, devs, 1, "the earlier install is gone")
	assert.Equal(t, own, devs[0].ID)
	assert.Equal(t, 1, devs[0].Games)
	g, err := e.c.Library.Get(e.id)
	require.NoError(t, err)
	assert.Equal(t, "/elsewhere", g.Devices[own].Paths["saves"], "the old install's settings were changed last")
}

// otherPlatform is a platform this device doesn't run on.
func otherPlatform() string {
	if runtime.GOOS == "android" {
		return "windows"
	}
	return "android"
}

// Save folders differ from one platform to another: only a device on this
// device's platform, or of unknown platform, can be taken over, and only it is
// marked as an earlier install.
func TestOnlyADeviceOfThisPlatformCanBeTakenOver(t *testing.T) {
	e := newSyncEnv(t)
	st := e.c.Settings.Get()
	st.DeviceName = "Phone"
	_, err := e.svc.SaveSettings(st)
	require.NoError(t, err)
	withDevice(t, e, "other", "Phone")
	withDevice(t, e, "same", "Phone")
	withDevice(t, e, "unknown", "Phone")
	now := time.Now().UTC()
	_, err = e.c.Library.RegisterDevice("other", "Phone", otherPlatform(), now)
	require.NoError(t, err)
	_, err = e.c.Library.RegisterDevice("same", "Phone", runtime.GOOS, now)
	require.NoError(t, err)

	byID := map[string]DeviceView{}
	for _, d := range e.svc.Devices() {
		byID[d.ID] = d
	}
	assert.False(t, byID["other"].CanReuse)
	assert.False(t, byID["other"].SameName, "a device on another platform can't be this one")
	assert.True(t, byID["same"].CanReuse)
	assert.True(t, byID["same"].SameName)
	assert.True(t, byID["unknown"].CanReuse, "an unknown platform may be this one")

	require.ErrorIs(t, e.svc.ReuseDevice("other"), ErrOtherPlatform)
	assert.True(t, e.c.Library.HasDevice("other"), "refused: nothing moved")
	require.NoError(t, e.svc.ReuseDevice("same"))
}

// A device that changed its settings lately may still be in use: forgetting
// it would take its setup away there too, so the apps warn first.
func TestDevicesMarksRecentlyActiveOnes(t *testing.T) {
	e := newSyncEnv(t)
	withDevice(t, e, "deck", "Steam Deck")
	_, err := e.c.Library.RegisterDevice("gone", "Old PC", runtime.GOOS, time.Now().AddDate(0, 0, -RecentDays-1))
	require.NoError(t, err)

	byID := map[string]DeviceView{}
	for _, d := range e.svc.Devices() {
		byID[d.ID] = d
	}
	assert.True(t, byID["deck"].Recent, "changed just now")
	assert.False(t, byID["gone"].Recent, "nothing changed for longer than RecentDays")
}
