package gamemode

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var runDefault = run

func TestActive(t *testing.T) {
	t.Setenv("XDG_CURRENT_DESKTOP", "KDE")
	t.Setenv("GAMESCOPE_WAYLAND_DISPLAY", "")
	assert.False(t, Active(), "desktop mode")

	t.Setenv("XDG_CURRENT_DESKTOP", "gamescope")
	assert.True(t, Active())

	t.Setenv("XDG_CURRENT_DESKTOP", "")
	t.Setenv("GAMESCOPE_WAYLAND_DISPLAY", "gamescope-0")
	assert.True(t, Active())
}

// A shortcut's app id is the top half of its game id (as in the AppId= that
// Steam passes to its reaper); a Steam game's game id is its app id.
func TestSteamAppID(t *testing.T) {
	t.Setenv("SteamAppId", "")
	t.Setenv("SteamGameId", "12671135507376242688")
	assert.Equal(t, uint32(2950228636), SteamAppID(), "non-Steam shortcut")
	t.Setenv("SteamGameId", "1245620")
	assert.Equal(t, uint32(1245620), SteamAppID(), "Steam game")
	t.Setenv("SteamGameId", "")
	t.Setenv("SteamAppId", "1245620")
	assert.Equal(t, uint32(1245620), SteamAppID(), "only SteamAppId")
	t.Setenv("SteamAppId", "")
	assert.Zero(t, SteamAppID(), "not started by Steam")
}

// Steam starting Carryover (Big Picture on Windows, a Deck shortcut in
// Desktop Mode) wants Steam's keyboard as much as Game Mode does.
func TestKeyboardWanted(t *testing.T) {
	t.Setenv("XDG_CURRENT_DESKTOP", "KDE")
	t.Setenv("GAMESCOPE_WAYLAND_DISPLAY", "")
	t.Setenv("SteamGameId", "")
	t.Setenv("SteamClientLaunch", "")
	assert.False(t, KeyboardWanted(), "started by hand on a desktop")
	t.Setenv("SteamGameId", "11203204647261044736")
	assert.True(t, KeyboardWanted(), "started by Steam")
	t.Setenv("SteamGameId", "")
	t.Setenv("XDG_CURRENT_DESKTOP", "gamescope")
	assert.True(t, KeyboardWanted(), "Game Mode")
}
