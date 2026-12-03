package components_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/services"
)

func TestUpdateDialogPerState(t *testing.T) {
	cases := []struct {
		name  string
		state services.UpdateState
		want  []string
	}{
		{"current", services.UpdateState{}, []string{"Carryover is up to date.", "Close"}},
		{"available", services.UpdateState{Status: services.UpdateAvailable, Latest: "2.0.0", Current: "1.0.0",
			Installable: true, Prerelease: true, Notes: "What is new", Error: "last try failed"},
			[]string{"Version 2.0.0 is available. You have 1.0.0.", "Pre-release", "What is new", "last try failed", "Download and restart"}},
		{"ready", services.UpdateState{Status: services.UpdateReady, Latest: "2.0.0", Installable: true}, []string{"Install and restart"}},
		{"downloading", services.UpdateState{Status: services.UpdateDownloading, Latest: "2.0.0", Done: 1, Total: 2}, []string{"Cancel"}},
		{"installed", services.UpdateState{Status: services.UpdateInstalled, Latest: "2.0.0"}, []string{"Restart Carryover to finish updating."}},
		{"not installable", services.UpdateState{Status: services.UpdateAvailable, Latest: "2.0.0"},
			[]string{"This install can't update itself. Download the new version from the release page."}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, _ := harness(t)
			h.Shell.Store().Update = tc.state
			h.Shell.ShowUpdate()
			h.Settle()
			require.True(t, h.Shell.Dialogs().Open())
			for _, w := range tc.want {
				assert.Contains(t, h.Texts(), w)
			}
		})
	}
}

func TestUpdateDialogDownloadFailureAndClose(t *testing.T) {
	h, _ := harness(t)
	// Nothing was found by a check, so the download itself fails at once.
	h.Shell.Store().Update = services.UpdateState{Status: services.UpdateAvailable, Latest: "2.0.0", Installable: true}
	h.Shell.ShowUpdate()
	h.Settle()
	h.Click("Download and restart")
	assert.True(t, h.Shell.Dialogs().Open(), "the dialog stays for another try")
	h.Click("Later")
	assert.False(t, h.Shell.Dialogs().Open())
}
