package syncer

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// conflicted returns a PC and its job in conflict with a deck, with cloud
// backups off: the cloud holds deckSave and the PC's saves hold something else.
func conflicted(t *testing.T) (cloudDir string, pc, deck *Engine, pcJob, deckJob Job) {
	t.Helper()
	cloudDir = setupCloud(t)
	pc, pcJob = newDevice(t, cloudDir, "pc")
	deck, deckJob = newDevice(t, cloudDir, "deck")
	pc.Retention, deck.Retention = 0, 0
	write(t, pcJob.Slots[0].LocalPath, "a.sav", "base")
	mustSync(t, pc, pcJob, ResolveAuto, ActionPush)
	mustSync(t, deck, deckJob, ResolveAuto, ActionPull)
	write(t, deckJob.Slots[0].LocalPath, "a.sav", "deck-progress")
	mustSync(t, deck, deckJob, ResolveAuto, ActionPush)
	write(t, pcJob.Slots[0].LocalPath, "a.sav", "pc")
	mustSync(t, pc, pcJob, ResolveAuto, ActionConflict)
	return cloudDir, pc, deck, pcJob, deckJob
}

func backupContent(t *testing.T, cloudDir, name, entry string) string {
	t.Helper()
	return readZipEntry(t, filepath.Join(cloudDir, "games", "game1", "backups", name+".zip"), entry)
}

// Keeping this device's saves in a conflict backs up the cloud's, even with
// cloud backups off: no other copy of them is certain to exist.
func TestKeepLocalBacksUpTheCloudWithBackupsOff(t *testing.T) {
	cloudDir, pc, _, pcJob, _ := conflicted(t)
	mustSync(t, pc, pcJob, ResolveLocal, ActionPush)

	backups, err := pc.ListBackups(context.Background(), "game1")
	require.NoError(t, err)
	require.Len(t, backups, 1)
	assert.Equal(t, kindConflict, backups[0].Kind)
	assert.False(t, backups[0].Local, "in the cloud, so every device can restore it")
	assert.Equal(t, "deck-progress", backupContent(t, cloudDir, backups[0].Name, "saves/a.sav"))
}

// So does forcing this device's saves over cloud saves it never downloaded.
func TestForcedPushOverANewerCloudBacksItUp(t *testing.T) {
	cloudDir := setupCloud(t)
	pc, pcJob := newDevice(t, cloudDir, "pc")
	deck, deckJob := newDevice(t, cloudDir, "deck")
	pc.Retention, deck.Retention = 0, 0
	write(t, pcJob.Slots[0].LocalPath, "a.sav", "base")
	mustSync(t, pc, pcJob, ResolveAuto, ActionPush)
	mustSync(t, deck, deckJob, ResolveAuto, ActionPull)
	write(t, deckJob.Slots[0].LocalPath, "a.sav", "deck-progress")
	mustSync(t, deck, deckJob, ResolveAuto, ActionPush)

	mustSync(t, pc, pcJob, ResolveLocal, ActionPush) // would have pulled

	backups, err := pc.ListBackups(context.Background(), "game1")
	require.NoError(t, err)
	require.Len(t, backups, 1)
	assert.Equal(t, "deck-progress", backupContent(t, cloudDir, backups[0].Name, "saves/a.sav"))
}

// An ordinary upload, forced or not, still makes no backup with backups off.
func TestOrdinaryPushMakesNoBackupWithBackupsOff(t *testing.T) {
	cloudDir := setupCloud(t)
	pc, job := newDevice(t, cloudDir, "pc")
	pc.Retention = 0
	write(t, job.Slots[0].LocalPath, "a.sav", "1")
	mustSync(t, pc, job, ResolveAuto, ActionPush)
	write(t, job.Slots[0].LocalPath, "a.sav", "22")
	mustSync(t, pc, job, ResolveAuto, ActionPush)
	write(t, job.Slots[0].LocalPath, "a.sav", "333")
	mustSync(t, pc, job, ResolveLocal, ActionPush)

	backups, err := pc.ListBackups(context.Background(), "game1")
	require.NoError(t, err)
	assert.Empty(t, backups)
}

// With backups on, a conflict's backup is an ordinary cloud one: one, counted
// towards the retention.
func TestKeepLocalWithBackupsOnMakesOneCloudBackup(t *testing.T) {
	_, pc, _, pcJob, _ := conflicted(t)
	pc.Retention = 3
	mustSync(t, pc, pcJob, ResolveLocal, ActionPush)

	backups, err := pc.ListBackups(context.Background(), "game1")
	require.NoError(t, err)
	require.Len(t, backups, 1)
	assert.Equal(t, "cloud", backups[0].Kind)
}

// Only the newest ConflictKeep conflict backups stay while backups are off.
// Pinned ones and backups of another kind are never touched.
func TestConflictBackupsArePrunedOnTheirOwn(t *testing.T) {
	_, pc, deck, pcJob, deckJob := conflicted(t)
	ctx := context.Background()
	manual, err := pc.BackupNow(ctx, pcJob)
	require.NoError(t, err)
	require.NoError(t, pc.SetBackupPinned(ctx, "game1", manual, false))

	var first string
	for i := range ConflictKeep + 2 {
		mustSync(t, pc, pcJob, ResolveLocal, ActionPush)
		if i == 0 {
			first = newestOfKind(t, pc, kindConflict)
			require.NoError(t, pc.SetBackupPinned(ctx, "game1", first, true))
		}
		mustSync(t, deck, deckJob, ResolveCloud, ActionPull)
		// Both change again.
		write(t, deckJob.Slots[0].LocalPath, "a.sav", fmt.Sprintf("deck-%d", i))
		mustSync(t, deck, deckJob, ResolveAuto, ActionPush)
		write(t, pcJob.Slots[0].LocalPath, "a.sav", fmt.Sprintf("pc-again-%d", i))
		mustSync(t, pc, pcJob, ResolveAuto, ActionConflict)
	}

	backups, err := pc.ListBackups(ctx, "game1")
	require.NoError(t, err)
	var unpinned int
	names := map[string]bool{}
	for _, b := range backups {
		names[b.Name] = true
		if b.Kind == kindConflict && !b.Pinned {
			unpinned++
		}
	}
	assert.Equal(t, ConflictKeep, unpinned)
	assert.True(t, names[first], "pinned")
	assert.True(t, names[manual], "another kind")
}

func newestOfKind(t *testing.T, e *Engine, kind string) string {
	t.Helper()
	backups, err := e.ListBackups(context.Background(), "game1")
	require.NoError(t, err)
	for _, b := range backups {
		if b.Kind == kind {
			return b.Name
		}
	}
	t.Fatalf("no %s backup", kind)
	return ""
}
