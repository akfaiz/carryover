package game

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/internal/cloudsync/syncer"
	"github.com/akfaiz/carryover/internal/stores/steam"
	"github.com/akfaiz/carryover/services"
	"github.com/akfaiz/carryover/ui/env"
	"github.com/akfaiz/carryover/ui/internal/uitest"
	"github.com/akfaiz/carryover/ui/shell"
)

// steamBackend keeps the Steam shortcut calls away from the Steam installed on
// this machine; everything else is the real services'.
type steamBackend struct {
	Backend

	running bool
	removed int
	err     error
	added   []string
}

func (b *steamBackend) AddToSteam(key, userID, mode string) (services.AddToSteamResult, error) {
	b.added = append(b.added, key+" "+userID+" "+mode)
	return services.AddToSteamResult{SteamRunning: b.running}, b.err
}

func (b *steamBackend) RemoveFromSteam(string, string) (int, error) { return b.removed, b.err }

// openPage shows the page of a new game with saves in dir.
func openPage(t *testing.T, dir string) (*uitest.Harness, *Page, services.GameView) {
	t.Helper()
	var page *Page
	var id string
	h := uitest.New(t, shell.Config{
		Page: func(e env.Env, route string) env.Page {
			if route != "/game/"+id {
				return nil
			}
			page = New(e, id)
			return page
		},
		AddGame:      func(env.Env) {},
		SyncProblems: func(env.Env, int, []services.SyncResult) {},
	})
	h.Tester.SetSize(1200, 2000)
	g := h.AddGame("Game A", dir)
	id = g.ID
	h.Open("/game/" + id)
	require.NotNil(t, page)
	return h, page, g
}

// animate lets rows and toasts finish coming and going.
func animate(h *uitest.Harness) {
	h.Tester.Advance(10 * time.Second)
	h.Settle()
}

func TestSteamCard(t *testing.T) {
	h, p, g := openPage(t, t.TempDir())
	b := &steamBackend{Backend: p.vm.be}
	p.vm.be = b

	p.vm.steam = nil
	h.Settle()
	assert.Contains(t, h.Texts(), "Detecting Steam…")

	p.vm.steam = &services.SteamInfo{}
	h.Settle()
	assert.Contains(t, h.Texts(), "Steam was not found on this device.")

	info := services.SteamInfo{Found: true, Running: true}
	info.Users = append(info.Users, steam.User{ID: "1", Name: "first"}, steam.User{ID: "2", Name: "second"})
	p.vm.steam, p.vm.steamUser = &info, "1"
	p.vm.wrapOpts, p.vm.wrapOpen = "carryover run x -- %command%", true
	h.Settle()
	assert.Contains(t, h.Texts(), "Steam account")
	assert.Contains(t, h.Texts(), "Steam is running — restart it after adding so it picks up the change.")
	assert.Contains(t, h.Texts(), "Paste this into the game's Steam launch options so Carryover syncs before and after Steam runs it:")

	h.Click("Add to Steam")
	assert.Equal(t, []string{g.ID + " 1 direct"}, b.added)
	assert.Contains(t, h.Texts(), "Added to Steam")

	b.running = true
	h.Click("Add to Steam")
	assert.Contains(t, h.Texts(), "Added to Steam. Restart Steam to see it.")

	b.err = errors.New("shortcuts are locked")
	h.Click("Add to Steam")
	assert.Contains(t, h.Texts(), "shortcuts are locked")
}

func TestSteamCardOfAnAddedShortcut(t *testing.T) {
	h, p, g := openPage(t, t.TempDir())
	b := &steamBackend{Backend: p.vm.be}
	p.vm.be = b
	info := services.SteamInfo{Found: true}
	info.Users = append(info.Users, steam.User{ID: "1", Name: "first"})
	p.vm.steam, p.vm.steamUser = &info, "1"
	stored, ok := h.Shell.Store().Game(g.ID)
	require.True(t, ok)
	for i := range h.Shell.Store().Games {
		h.Shell.Store().Games[i].Device.SteamAppID = "12345"
	}
	h.Settle()
	assert.Contains(t, h.Texts(), "In Steam on this device", "%s", stored.Name)

	h.Click("Remove")
	assert.Contains(t, h.Texts(), "No shortcut found")
	b.removed = 1
	h.Click("Remove")
	assert.Contains(t, h.Texts(), "Removed from Steam")

	h.Click("Change…")
	assert.True(t, p.vm.steamExpanded)
	assert.Contains(t, h.Texts(), "Update Steam shortcut")

	p.vm.steamMode = "steamwrap"
	h.Settle()
	for _, mode := range []services.LaunchMode{services.LaunchHeroic, services.LaunchLutris, services.LaunchBottles} {
		for i := range h.Shell.Store().Games {
			h.Shell.Store().Games[i].Device.LaunchMode = mode
		}
		h.Settle()
		assert.NotContains(t, h.Texts(), "Shortcut type", "%s", mode)
	}
}

func TestBackupsPinRestoreAndDelete(t *testing.T) {
	saves := t.TempDir()
	file := filepath.Join(saves, "a.sav")
	require.NoError(t, os.WriteFile(file, []byte("first"), 0o644))
	h, p, g := openPage(t, saves)
	h.UseLocalCloud()
	h.Settle()

	h.Click("Sync now")
	assert.Contains(t, h.Texts(), "Uploaded saves")
	h.Click("Sync now")
	assert.Contains(t, h.Texts(), "Already up to date")
	h.Click("Compare with cloud")
	assert.Contains(t, h.Texts(), "Local and cloud saves are identical.")
	h.Click("Back up now")
	animate(h)

	backups := func() []syncer.Backup {
		list, err := h.Shell.Sync().Backups(g.ID)
		require.NoError(t, err)
		return list
	}
	require.Len(t, backups(), 1)

	h.Click("Unpin")
	animate(h)
	assert.False(t, backups()[0].Pinned)
	h.Click("Pin")
	animate(h)
	assert.True(t, backups()[0].Pinned)

	require.NoError(t, os.WriteFile(file, []byte("second"), 0o644))
	p.restore("", backups()[0])
	h.Settle()
	require.Contains(t, h.Texts(), "Restore backup", "restoring asks first")
	h.Click("Restore")
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "first", string(data))

	for _, b := range backups() {
		p.deleteBackup("", b)
		h.Settle()
		h.Click("Delete")
		animate(h)
	}
	assert.Empty(t, backups())
}

func TestSyncResolvesAConflict(t *testing.T) {
	saves := t.TempDir()
	file := filepath.Join(saves, "a.sav")
	require.NoError(t, os.WriteFile(file, []byte("one"), 0o644))
	h, p, g := openPage(t, saves)
	h.UseLocalCloud()
	h.Settle()
	p.doSync("", "")
	h.Settle()

	require.NoError(t, os.WriteFile(file, []byte("changed here"), 0o644))
	p.compare("")
	h.Settle()
	assert.Contains(t, h.Texts(), planText("push"))
	p.doSync("", "")
	h.Settle()
	plan, err := h.Shell.Sync().Plan(g.ID)
	require.NoError(t, err)
	assert.Equal(t, "none", plan.Action)
}

func TestPlanText(t *testing.T) {
	seen := map[string]bool{}
	for _, a := range []string{"none", "push", "pull", "conflict"} {
		assert.NotEmpty(t, planText(a), a)
		seen[planText(a)] = true
	}
	assert.Len(t, seen, 4)
	assert.Empty(t, planText("other"))
}

func TestSyncedToasts(t *testing.T) {
	for toast, actions := range map[string][]string{
		"Downloaded saves":   {"pull"},
		"Uploaded saves":     {"push"},
		"Already up to date": {"none"},
		"Synced saves":       {"push", "pull"},
	} {
		t.Run(toast, func(t *testing.T) { // a harness each: earlier toasts stay up
			h, p, _ := openPage(t, t.TempDir())
			p.synced([]string{"", "x"}[:len(actions)], actions)
			h.Settle()
			assert.Contains(t, h.Texts(), toast)
		})
	}
}

func TestRunReportsCancelAndErrors(t *testing.T) {
	h, p, _ := openPage(t, t.TempDir())
	p.vm.state("").plan = &services.PlanView{}
	var got error
	p.run("sync", func() error { return services.ErrSyncCancelled }, func(err error) { got = err })
	h.Settle()
	require.NoError(t, got, "cancelling is not an error")
	assert.Nil(t, p.vm.state("").plan)
	assert.Empty(t, p.vm.busy)

	p.run("sync", func() error { return errors.New("cloud is full") }, nil)
	h.Settle()
	assert.Contains(t, h.Texts(), "cloud is full")
}

func TestProgressTextPerAction(t *testing.T) {
	_, p, _ := openPage(t, t.TempDir())
	p.u.Store().ClearProgress(p.vm.key())
	for busy, want := range map[string]string{"restore": "Restoring backup…", "backup": "Backing up…", "sync": "fallback"} {
		p.vm.busy = busy
		assert.Equal(t, want, p.updateProgressText("fallback"))
	}
	p.vm.busy = ""
	assert.Equal(t, p.vm.id, p.GameID())
	assert.Equal(t, p.vm.id, p.sessionKey())
	assert.NotNil(t, p.Scroll())
	assert.NotNil(t, p.DefaultFocus())
}
