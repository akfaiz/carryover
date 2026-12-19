# Cloud sync

Notes on rclone (`cloud`) and the sync engine (`syncer`). Paths in backticks are relative to the repository root.

## rclone (`cloud`)

- `cloud.Client` opens each remote once at its root (shared via rclone's `fs/cache`) and addresses files relative to
  it.
  - Don't call `fs.NewFs` per operation or on deep or missing paths. On OneDrive that costs about 10 s per call
    (measured).
  - Folder creation (about 4 s each) and server-side copies (async, about 9 s) are OneDrive's own costs.
  - The cache is cleared when remotes change (`cache.Clear` in `config.go`).
- `tuneRemote` turns off Dropbox upload batching (about 3-4 s down to 1 s per upload), unless the remote sets
  `batch_mode`.
- rclone config is global state. Call `cloud.Init` once per process. Config state-machine calls go through
  `configMu`.

## Deciding and backing up

The sync decision logic is `syncer.Decide`.

### When a backup is made

- Back up the side being overwritten before a push or pull when `BackupRetention > 0`.
  - The default is 0, which means off, because the zip upload slows syncs.
  - 0 is a valid persisted value. Don't treat it as "unset".
  - A backup is also skipped when the transfer changes nothing.
- **The one exception to "off".** An upload forced over a plan that wasn't an upload (a conflict kept as local,
  `ResolveLocal`) replaces saves this device never had, so it always backs them up.
  - The kind is `conflict`, the newest `ConflictKeep` are kept, and they are pruned apart from every other kind.
  - The conflict prompt promises this.

### Pruning

- Prune backups and safety copies only after the transfer or restore has worked (`keepLocalCopy`). Pruning earlier
  lets a failing retry push out the good copies, or delete the backup being restored.
- A failed pull drops its new copy only if a full rehash shows the local saves unchanged.

### Backup format

- Backups are one zip each: `backups/<time>_<device>_<kind>.zip` (see `syncer/backup.go`). Folder creation and
  server-side copies are slow on OneDrive.
- Older folder backups must stay listable, restorable and prunable.
- Names are timestamp-prefixed (millisecond precision) and must stay sortable.

## Save folders without a file path

On Android, a folder granted through the Storage Access Framework is `:saf:<authority>/<tree id>[/<sub>]`.

- It is reached through `internal/cloudsync/localfs`, an `FS` the app registers via `mobile.SetStorage`.
- For transfers it uses the hidden rclone backend `saf` (`cloud/saf.go`).
- In `syncer`, every read or write of a save folder goes through `localfs` (`Open`, `Remove`, `MkdirAll`, `Join`,
  `IsAbs`, `Walk`), never `os` or `filepath` directly. For plain paths those helpers are `os` exactly.
- `pathvar` leaves `:saf:` paths untouched.

## Transferring the difference

Push and pull transfer only what changed.

- `syncer.diff` compares the local scan and the cloud manifest by size and SHA-256.
- `Client.Upload` and `Client.Download` copy exactly those files. `Client.DeleteFiles` and `os.Remove` remove the
  rest.
- Don't go back to `rclone sync` for this. It compares by modtime and size, so it re-transfers or, on backends
  without modtimes, misses same-size changes.
- On push, manifest entries are checked against a listing of the cloud folder, so files left by an interrupted
  upload are repaired or removed.

### Compressed saves

Cloud saves may be compressed (`Manifest.Format`, `syncer/compress.go`; see "Compressed saves" in
`docs/architecture.md`).

- In a format 1 folder every object under `current/` is `<name>.zst`, never a mix. That is what keeps older versions
  from writing compressed bytes, or half a pull, into a save folder.
- The manifest's keys, `size` and `sha256` stay those of the uncompressed file. `storedSize` is the object's.
- Objects of a previous format are deleted only after the new manifest is written.
- Backup zips always hold uncompressed files.
- `core.Engine` writes `FormatZstd`. A new format must likewise ship read support one release before anything
  writes it.
