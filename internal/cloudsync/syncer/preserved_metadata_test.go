package syncer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/internal/cloudsync/localfs"
)

// Model an emulator/provider that rewrites bytes while retaining a positive
// timestamp. All data is synthetic; the SAF side is an in-memory provider.
func preservedMetadataSlot(t *testing.T, saf bool) (Slot, func(string), func() string) {
	t.Helper()
	stamp := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	if saf {
		mem := localfs.NewMem()
		mem.Now = func() time.Time { return stamp }
		localfs.Register(localfs.SAF, mem)
		t.Cleanup(func() { localfs.Register(localfs.SAF, nil) })
		root := localfs.SAF + "synthetic/primary%3AIssue57/saves"
		return Slot{Key: "saves", LocalPath: root},
			func(s string) { writeFS(t, root+"/progress.sav", s) },
			func() string { return readFS(t, root+"/progress.sav") }
	}
	root := t.TempDir()
	name := filepath.Join(root, "progress.sav")
	return Slot{Key: "saves", LocalPath: root}, func(s string) {
		require.NoError(t, os.WriteFile(name, []byte(s), 0o600))
		require.NoError(t, os.Chtimes(name, stamp, stamp))
	}, func() string { return read(t, root, "progress.sav") }
}

func preservedMetadataHash(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func TestScanLocalPreservedMetadata(t *testing.T) {
	for _, saf := range []bool{false, true} {
		name := "filesystem"
		if saf {
			name = "SAF"
		}
		t.Run(name, func(t *testing.T) {
			slot, put, get := preservedMetadataSlot(t, saf)
			put("old")
			first, err := ScanLocal(context.Background(), []Slot{slot}, nil)
			require.NoError(t, err)
			put("new")
			second, err := ScanLocal(context.Background(), []Slot{slot}, first)
			require.NoError(t, err)
			a, b := first.Files["saves/progress.sav"], second.Files["saves/progress.sav"]
			require.Positive(t, a.ModTime.UnixMilli())
			require.Equal(t, a.ModTime, b.ModTime)
			require.Equal(t, a.Size, b.Size)
			assert.Equal(t, preservedMetadataHash("new"), b.Hash)
			assert.Equal(t, preservedMetadataHash("old"), a.Hash, "previous manifest must remain unchanged")
			assert.Equal(t, "new", get(), "scanning must not change saves")
		})
	}
}

func TestSyncPreservedMetadata(t *testing.T) {
	for _, saf := range []bool{false, true} {
		for _, resolution := range []Resolution{ResolveAuto, ResolveLocal} {
			name := "filesystem/"
			if saf {
				name = "SAF/"
			}
			mode := "auto"
			if resolution == ResolveLocal {
				mode = "forced-local"
			}
			t.Run(name+mode, func(t *testing.T) {
				transport := setupCloud(t)
				sender, job := newDevice(t, transport, "sender")
				receiver, other := newDevice(t, transport, "receiver")
				sender.WriteFormat, receiver.WriteFormat = FormatZstd, FormatZstd
				slot, put, get := preservedMetadataSlot(t, saf)
				job.Slots = []Slot{slot}
				put("old")
				mustSync(t, sender, job, ResolveAuto, ActionPush)
				mustSync(t, receiver, other, ResolveAuto, ActionPull)
				put("new")
				mustSync(t, sender, job, resolution, ActionPush)
				mustSync(t, receiver, other, ResolveAuto, ActionPull)
				assert.Equal(t, "new", read(t, other.Slots[0].LocalPath, "progress.sav"))
				assert.Equal(t, "new", get())
				// A content-identical rescan must still avoid unnecessary transfers.
				mustSync(t, sender, job, ResolveAuto, ActionNone)
			})
		}
	}
}

func TestBackupNowPreservedMetadata(t *testing.T) {
	for _, saf := range []bool{false, true} {
		name := "filesystem"
		if saf {
			name = "SAF"
		}
		t.Run(name, func(t *testing.T) {
			transport := setupCloud(t)
			e, job := newDevice(t, transport, "sender")
			slot, put, _ := preservedMetadataSlot(t, saf)
			job.Slots = []Slot{slot}
			put("old")
			mustSync(t, e, job, ResolveAuto, ActionPush)
			put("new")
			name, err := e.BackupNow(context.Background(), job)
			require.NoError(t, err)
			archive := filepath.Join(transport, "games", job.GameID, "backups", name+".zip")
			assert.Equal(t, "new", readZipEntry(t, archive, "saves/progress.sav"))
			var manifest Manifest
			require.NoError(t, json.Unmarshal([]byte(readZipEntry(t, archive, "manifest.json")), &manifest))
			assert.Equal(t, preservedMetadataHash("new"), manifest.Files["saves/progress.sav"].Hash,
				"backup manifest checksum must describe its actual member bytes")
		})
	}
}

func TestConflictWithPreservedMetadata(t *testing.T) {
	for _, saf := range []bool{false, true} {
		name := "filesystem"
		if saf {
			name = "SAF"
		}
		t.Run(name, func(t *testing.T) {
			transport := setupCloud(t)
			local, job := newDevice(t, transport, "local")
			remote, other := newDevice(t, transport, "remote")
			slot, put, get := preservedMetadataSlot(t, saf)
			otherSlot, putOther, getOther := preservedMetadataSlot(t, false)
			job.Slots, other.Slots = []Slot{slot}, []Slot{otherSlot}
			put("old")
			mustSync(t, local, job, ResolveAuto, ActionPush)
			mustSync(t, remote, other, ResolveAuto, ActionPull)
			put("loc")
			putOther("rem")
			mustSync(t, remote, other, ResolveAuto, ActionPush)
			_, action, err := local.Sync(context.Background(), job, ResolveAuto)
			require.ErrorIs(t, err, ErrConflict)
			assert.Equal(t, ActionConflict, action)
			assert.Equal(t, "loc", get(), "local offline progress must not be overwritten")
			assert.Equal(t, "rem", getOther(), "remote progress must remain intact")
		})
	}
}

type preservedMetadataReadFailure struct{ localfs.FS }

func (preservedMetadataReadFailure) Open(string) (io.ReadCloser, error) {
	return nil, os.ErrPermission
}

func TestPreservedMetadataReadFailure(t *testing.T) {
	_, job, mem, saves := newSAFDevice(t, setupCloud(t))
	writeFS(t, saves+"/progress.sav", "old")
	first, err := ScanLocal(context.Background(), job.Slots, nil)
	require.NoError(t, err)
	// Metadata is still available and unchanged, but the current bytes cannot
	// be read. A previous checksum must never turn that failure into success.
	localfs.Register(localfs.SAF, preservedMetadataReadFailure{FS: mem})
	scanned, err := ScanLocal(context.Background(), job.Slots, first)
	require.ErrorIs(t, err, os.ErrPermission)
	assert.Nil(t, scanned)
}
