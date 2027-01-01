package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A game whose only gap is the save folder (a Proton prefix that doesn't exist
// before the first run) can still be played; one without a program can't.
func TestGameViewSavesUnset(t *testing.T) {
	e := newSyncEnv(t)
	lib := NewLibraryService(e.c, NewBus(), nil)
	slots := []SaveSlot{{Key: "saves", Label: "Saves"}}
	save := func(name string, dev DeviceInput, emus ...GameEmulatorInput) GameView {
		v, err := lib.Save(GameInput{Name: name, Slots: slots, Device: dev, Emulators: emus})
		require.NoError(t, err)
		return v
	}

	v := save("Program only", DeviceInput{Exe: "/x/game", LaunchMode: LaunchDirect})
	assert.False(t, v.Ready)
	assert.True(t, v.SavesUnset)
	assert.True(t, v.CanPlay())

	v = save("Started by Steam", DeviceInput{LaunchMode: LaunchSteamWrap})
	assert.True(t, v.CanPlay())

	v = save("Nothing", DeviceInput{LaunchMode: LaunchDirect})
	assert.False(t, v.SavesUnset)
	assert.False(t, v.CanPlay())

	em, err := NewEmulatorService(e.c, NewBus()).Save(EmulatorSetup{Name: "Eden", Exe: "eden"})
	require.NoError(t, err)
	v, err = lib.Save(GameInput{Name: "Emulated", Emulators: []GameEmulatorInput{{EmulatorID: em.ID, Slots: slots, Rom: "a.nsp"}}})
	require.NoError(t, err)
	require.Len(t, v.Emulators, 1)
	assert.False(t, v.Ready)
	assert.True(t, v.Emulators[0].SavesUnset)
	assert.True(t, v.CanPlay())
}
