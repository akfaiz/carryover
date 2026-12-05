package settings_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/services"
	"github.com/akfaiz/carryover/ui/env"
	"github.com/akfaiz/carryover/ui/internal/uitest"
	"github.com/akfaiz/carryover/ui/pages/settings"
	"github.com/akfaiz/carryover/ui/shell"
)

func newHarnessWith(t *testing.T, opts settings.Options) *uitest.Harness {
	t.Helper()
	settings.AutosaveDelay = 20 * time.Millisecond
	h := uitest.New(t, shell.Config{
		Page:         func(e env.Env, _ string) env.Page { return settings.New(e, opts) },
		AddGame:      func(env.Env) {},
		SyncProblems: func(env.Env, int, []services.SyncResult) {},
	})
	h.Tester.SetSize(1000, 2400)
	h.Open("/settings")
	return h
}

func settle(h *uitest.Harness) {
	for range 3 {
		h.Settle()
		time.Sleep(10 * time.Millisecond)
	}
}

// Carryover's own Steam card: nothing without Steam, and with it one button to
// add and one to remove the shortcut.
func TestSteamCardWithoutSteam(t *testing.T) {
	t.Setenv("CARRYOVER_STEAM_ROOT", "")
	t.Setenv("HOME", t.TempDir())
	h := newHarnessWith(t, settings.Options{SteamArt: func() map[string][]byte { return nil }})
	settle(h)
	assert.Contains(t, h.Texts(), "Steam")
}

func TestSteamCardAddsAndRemovesTheShortcut(t *testing.T) {
	root := t.TempDir()
	for _, id := range []string{"1111", "2222"} {
		require.NoError(t, os.MkdirAll(filepath.Join(root, "userdata", id, "config"), 0o755))
	}
	t.Setenv("CARRYOVER_STEAM_ROOT", root)
	h := newHarnessWith(t, settings.Options{SteamArt: func() map[string][]byte {
		return map[string][]byte{"icon": {1, 2, 3}}
	}})
	settle(h)
	for _, want := range []string{"Add Carryover to Steam", "Steam account"} {
		assert.Contains(t, h.Texts(), want)
	}

	h.Click("Add Carryover to Steam")
	settle(h)
	assert.Contains(t, h.Texts(), "In Steam on this device")
	assert.Contains(t, h.Texts(), "Update Steam shortcut")

	h.Click("Remove")
	settle(h)
	assert.NotContains(t, h.Texts(), "In Steam on this device")
	assert.Contains(t, h.Texts(), "Add Carryover to Steam")
}
