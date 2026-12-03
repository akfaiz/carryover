package shell_test

import (
	"errors"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/services"
	"github.com/akfaiz/carryover/ui/store"
)

func TestShellSaysHowTheUpdateWent(t *testing.T) {
	h := newHarness(t)
	h.Shell.UpdateOutcome(services.UpdateOutcome{UpdatedTo: "2.0.0"})
	h.Settle()
	assert.Contains(t, h.Texts(), "Updated to version 2.0.0")

	h.Shell.UpdateOutcome(services.UpdateOutcome{Failed: "3.0.0"})
	h.Settle()
	assert.Contains(t, h.Texts(), "Version 3.0.0 wasn't installed. Try updating again.")
}

func TestShellSidebarFollowsTheUpdate(t *testing.T) {
	h := newHarness(t)
	for _, tc := range []struct {
		status services.UpdateStatus
		entry  string
	}{
		{services.UpdateAvailable, "Update available: 2.0.0"},
		{services.UpdateDownloading, "Downloading update…"},
		{services.UpdateReady, "Update ready to install"},
		{services.UpdateInstalled, "Restart to finish updating"}, // last: clicked below
	} {
		h.Shell.Store().Update = services.UpdateState{Status: tc.status, Latest: "2.0.0"}
		h.Shell.StoreChanged(store.Updates)
		h.Settle()
		assert.Contains(t, h.Texts(), tc.entry)
	}
	assert.Contains(t, h.Texts(), "Carryover 2.0.0 is available", "told once")

	h.Click("Restart to finish updating")
	assert.True(t, h.Shell.Dialogs().Open())
}

func TestShellRestartForUpdate(t *testing.T) {
	h := newHarness(t)
	h.Shell.RestartForUpdate(func(bool) error { return errors.New("no new program") })
	h.Settle()
	assert.Contains(t, h.Texts(), "Carryover couldn't restart: no new program")
	assert.False(t, h.Shell.Closing())

	h.Shell.RestartForUpdate(func(restart bool) error {
		assert.True(t, restart)
		return nil
	})
	assert.True(t, h.Shell.Closing())
}

func TestShellAsksBeforeClosingWhileBusy(t *testing.T) {
	h := newHarness(t)
	assert.False(t, h.Shell.Busy())
	h.Shell.CloseRequested(&mygo.CloseEvent{}) // idle: closes without a word
	h.Settle()
	assert.NotContains(t, h.Texts(), "Close Carryover?")

	h.Shell.Store().BeginSyncAll()
	require.True(t, h.Shell.Busy())
	h.Shell.CloseRequested(&mygo.CloseEvent{})
	h.Settle()
	assert.Contains(t, h.Texts(), "Close Carryover?")
	h.Click("Keep open")
	assert.False(t, h.Shell.Closing())
}

// The wrapper window is the page alone, without the sidebar.
func TestShellWrapperView(t *testing.T) {
	h := newHarness(t)
	tester := ui.NewTester(h.Shell.WrapperViewFunc(stand{"/run"}), 600, 380)
	tester.Frame()
	assert.Contains(t, tester.Texts(), "page /run")
	assert.NotContains(t, tester.Texts(), "Library")
}
