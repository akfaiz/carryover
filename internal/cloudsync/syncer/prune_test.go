package syncer

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/internal/cloudsync/localfs"
)

// backupNames lists a game's backups and safety copies, newest first.
func backupNames(t *testing.T, e *Engine) []string {
	t.Helper()
	list, err := e.ListBackups(context.Background(), "game1")
	require.NoError(t, err)
	names := make([]string, len(list))
	for i, b := range list {
		names[i] = b.Name
	}
	return names
}

// fullDeck is a PC and a Deck that have synced often enough for the Deck to
// hold as many old copies of its saves as are kept: cloud backups, or with
// cloudBackups off, safety copies. The PC then pushes one more change, which
// the Deck still has to download.
func fullDeck(t *testing.T, cloudBackups bool) (cloudSaves string, deck *Engine, deckJob Job) {
	t.Helper()
	cloudDir := setupCloud(t)
	pc, pcJob := newDevice(t, cloudDir, "pc")
	deck, deckJob = newDevice(t, cloudDir, "deck")
	pc.Retention = 0 // only the Deck's copies count here
	keep := deck.Retention
	if !cloudBackups {
		deck.Retention, keep = 0, DefaultSafetyKeep
		deck.SafetyDir = filepath.Join(t.TempDir(), "safety")
	}
	pcSaves := pcJob.Slots[0].LocalPath
	for i := range keep + 2 {
		write(t, pcSaves, "a.sav", "pc-"+string(rune('a'+i)))
		write(t, pcSaves, "b.sav", "world")
		mustSync(t, pc, pcJob, ResolveAuto, ActionPush)
		mustSync(t, deck, deckJob, ResolveAuto, ActionPull)
		time.Sleep(2 * time.Millisecond) // backup names have ms precision
	}
	require.Len(t, backupNames(t, deck), keep)
	write(t, pcSaves, "a.sav", "pc-newest")
	mustSync(t, pc, pcJob, ResolveAuto, ActionPush)
	return filepath.Join(cloudDir, "games", "game1", "current", "saves"), deck, deckJob
}

var backupModes = []struct {
	name         string
	cloudBackups bool
}{{"cloud backups", true}, {"safety copies", false}}

// A download that keeps failing before it changes anything must not use up the
// copies kept of this device's saves.
func TestFailedPullKeepsOlderCopies(t *testing.T) {
	for _, mode := range backupModes {
		t.Run(mode.name, func(t *testing.T) {
			cloudSaves, deck, job := fullDeck(t, mode.cloudBackups)
			before := backupNames(t, deck)
			saved := read(t, job.Slots[0].LocalPath, "a.sav")
			// The manifest lists a file the cloud doesn't have.
			require.NoError(t, os.Remove(filepath.Join(cloudSaves, "a.sav")))

			for range DefaultSafetyKeep + 1 {
				_, _, err := deck.Sync(context.Background(), job, ResolveAuto)
				require.Error(t, err)
				time.Sleep(2 * time.Millisecond)
			}

			assert.Equal(t, before, backupNames(t, deck))
			assert.Equal(t, saved, read(t, job.Slots[0].LocalPath, "a.sav"))
		})
	}
}

type failSaveClose struct{ localfs.FS }

func (f failSaveClose) Create(path string) (io.WriteCloser, error) {
	w, err := f.FS.Create(path)
	if err != nil {
		return nil, err
	}
	return failSaveCloseWriter{w}, nil
}

type failSaveCloseWriter struct{ io.WriteCloser }

func (w failSaveCloseWriter) Close() error {
	if err := w.WriteCloser.Close(); err != nil {
		return err
	}
	return os.ErrPermission
}

// A destination write can still fail after changing a save (SAF has no
// guaranteed rename). Keep its prior copy and every older backup. Corrupt
// incoming objects are now rejected before any save is changed instead.
func TestFailedPullThatChangedSavesKeepsItsCopy(t *testing.T) {
	for _, mode := range backupModes {
		t.Run(mode.name, func(t *testing.T) {
			cloudSaves, deck, job := fullDeck(t, mode.cloudBackups)
			before := backupNames(t, deck)
			saved := read(t, job.Slots[0].LocalPath, "a.sav")
			mem := localfs.NewMem()
			localfs.Register(localfs.SAF, mem)
			t.Cleanup(func() { localfs.Register(localfs.SAF, nil) })
			folder := localfs.SAF + "synthetic/primary%3AFailedDestination/saves"
			for _, name := range []string{"a.sav", "b.sav"} {
				writeFS(t, folder+"/"+name, read(t, job.Slots[0].LocalPath, name))
			}
			job.Slots[0].LocalPath = folder
			localfs.Register(localfs.SAF, failSaveClose{FS: mem})

			_, _, err := deck.Sync(context.Background(), job, ResolveAuto)
			require.Error(t, err)
			require.Equal(t, "pc-newest", readFS(t, folder+"/a.sav"))

			after := backupNames(t, deck)
			require.Len(t, after, len(before)+1)
			assert.Equal(t, before, after[1:], "older copies")

			// The new copy holds the save as it was before the download.
			require.NoError(t, os.Remove(filepath.Join(cloudSaves, "a.sav")))
			path := deck.safetyPath("game1", after[0])
			if mode.cloudBackups {
				path = filepath.Join(filepath.Dir(filepath.Dir(cloudSaves)), "backups", after[0]+backupExt)
			}
			assert.Equal(t, saved, readZipEntry(t, path, "saves/a.sav"))
		})
	}
}

// A push that fails after its backup deletes no older backup.
func TestFailedPushKeepsOlderBackups(t *testing.T) {
	cloudDir := setupCloud(t)
	pc, job := newDevice(t, cloudDir, "pc")
	saves := job.Slots[0].LocalPath
	for i := range pc.Retention + 2 {
		write(t, saves, "a.sav", "a-"+string(rune('a'+i)))
		mustSync(t, pc, job, ResolveAuto, ActionPush)
		time.Sleep(2 * time.Millisecond)
	}
	before := backupNames(t, pc)
	require.Len(t, before, pc.Retention)
	// A folder where the new file should go makes its upload fail.
	require.NoError(t, os.MkdirAll(filepath.Join(cloudDir, "games", "game1", "current", "saves", "new.sav", "x"), 0o755))
	write(t, saves, "new.sav", "new")

	_, _, err := pc.Sync(context.Background(), job, ResolveAuto)
	require.Error(t, err)

	after := backupNames(t, pc)
	require.Len(t, after, len(before)+1)
	assert.Equal(t, before, after[1:], "older backups")
}

// With as many backups as are kept, restoring the oldest one must not prune it
// away before it has been read.
func TestRestoreOldestBackup(t *testing.T) {
	_, deck, job := fullDeck(t, true)
	names := backupNames(t, deck)

	require.NoError(t, deck.RestoreBackup(context.Background(), job, names[len(names)-1]))

	assert.Equal(t, "pc-b", read(t, job.Slots[0].LocalPath, "a.sav"))
}

// A restore that fails deletes no older backup.
func TestFailedRestoreKeepsOlderBackups(t *testing.T) {
	cloudSaves, deck, job := fullDeck(t, true)
	before := backupNames(t, deck)
	broken := before[0]
	write(t, filepath.Join(filepath.Dir(filepath.Dir(cloudSaves)), "backups"), broken+backupExt, "not a zip")

	require.Error(t, deck.RestoreBackup(context.Background(), job, broken))

	after := backupNames(t, deck)
	for _, name := range before {
		assert.Contains(t, after, name)
	}
}
