package syncer

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/internal/cloudsync/localfs"
)

// One rejected object must not partly replace an older valid game save set,
// even when account and device saves are separate slots.
func TestPullRejectsEntireUnverifiedSet(t *testing.T) {
	for _, format := range []int{FormatRaw, FormatZstd} {
		for _, saf := range []bool{false, true} {
			for _, split := range []bool{false, true} {
				name := "raw/filesystem/one-slot"
				if format == FormatZstd {
					name = "zstd/filesystem/one-slot"
				}
				if saf {
					name += "/SAF"
				}
				if split {
					name += "/account-and-device"
				}
				t.Run(name, func(t *testing.T) {
					ctx := context.Background()
					transport := setupCloud(t)
					sender, send := newDevice(t, transport, "sender")
					receiver, receive := newDevice(t, transport, "receiver")
					if saf {
						receiver, receive, _, _ = newSAFDevice(t, transport)
					}
					sender.WriteFormat = format
					if split {
						send.Slots = []Slot{{Key: "account", LocalPath: localfs.Join(send.Slots[0].LocalPath, "account")},
							{Key: "device", LocalPath: localfs.Join(send.Slots[0].LocalPath, "device")}}
						receive.Slots = []Slot{{Key: "account", LocalPath: localfs.Join(receive.Slots[0].LocalPath, "account")},
							{Key: "device", LocalPath: localfs.Join(receive.Slots[0].LocalPath, "device")}}
					}
					last := len(send.Slots) - 1
					firstSource := localfs.Join(send.Slots[0].LocalPath, "a.sav")
					secondSource := localfs.Join(send.Slots[last].LocalPath, "z.sav")
					oldSource := localfs.Join(send.Slots[0].LocalPath, "remove-later.sav")
					writeFS(t, firstSource, "first old progress")
					writeFS(t, secondSource, "second old progress")
					writeFS(t, oldSource, "must survive a rejected incoming set")
					mustSync(t, sender, send, ResolveAuto, ActionPush)
					mustSync(t, receiver, receive, ResolveAuto, ActionPull)
					before, err := ScanLocal(ctx, receive.Slots, nil)
					require.NoError(t, err)
					stateBefore, err := receiver.States.Load(receive.StateID())
					require.NoError(t, err)
					writeFS(t, firstSource, "first NEW progress")
					writeFS(t, secondSource, "second NEW progress")
					require.NoError(t, localfs.Remove(oldSource))
					mustSync(t, sender, send, ResolveAuto, ActionPush)
					object := filepath.Join(transport, "games", send.GameID, "current", send.Slots[last].Key,
						storedName("z.sav", format))
					intact, err := os.ReadFile(object)
					require.NoError(t, err)
					bad := []byte("wrong second file")
					if format == FormatZstd {
						bad = zstdBytes(t, bad)
					}
					require.NoError(t, os.WriteFile(object, bad, 0o600))
					_, _, err = receiver.Sync(ctx, receive, ResolveAuto)
					require.Error(t, err)
					after, err := ScanLocal(ctx, receive.Slots, nil)
					require.NoError(t, err)
					assert.True(t, SameFiles(before, after), "a rejected set must leave every original file intact")
					stateAfter, err := receiver.States.Load(receive.StateID())
					require.NoError(t, err)
					assert.Equal(t, stateBefore.LastSynced.Revision, stateAfter.LastSynced.Revision)
					// Repair only the synthetic transport object. An unchanged local
					// set can then retry normally, without a spurious conflict.
					require.NoError(t, os.WriteFile(object, intact, 0o600))
					mustSync(t, receiver, receive, ResolveAuto, ActionPull)
					assert.Equal(t, "first NEW progress", readFS(t, localfs.Join(receive.Slots[0].LocalPath, "a.sav")))
					assert.Equal(t, "second NEW progress", readFS(t, localfs.Join(receive.Slots[last].LocalPath, "z.sav")))
					_, err = localfs.Stat(localfs.Join(receive.Slots[0].LocalPath, "remove-later.sav"))
					assert.ErrorIs(t, err, os.ErrNotExist)
				})
			}
		}
	}
}

// A pulled save gets the mode any new file gets here, not a temporary file's
// owner-only one.
func TestPulledSaveMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no Unix file modes")
	}
	for _, format := range []int{FormatRaw, FormatZstd} {
		transport := setupCloud(t)
		sender, send := newDevice(t, transport, "sender")
		receiver, receive := newDevice(t, transport, "receiver")
		sender.WriteFormat = format
		write(t, send.Slots[0].LocalPath, "a.sav", "progress")
		mustSync(t, sender, send, ResolveAuto, ActionPush)
		mustSync(t, receiver, receive, ResolveAuto, ActionPull)

		ref, err := os.Create(filepath.Join(t.TempDir(), "ref"))
		require.NoError(t, err)
		require.NoError(t, ref.Close())
		want, err := os.Stat(ref.Name())
		require.NoError(t, err)
		got, err := os.Stat(filepath.Join(receive.Slots[0].LocalPath, "a.sav"))
		require.NoError(t, err)
		assert.Equal(t, want.Mode().Perm(), got.Mode().Perm(), "format %d", format)
	}
}
