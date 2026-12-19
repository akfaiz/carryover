# CLAUDE.md

Carryover is a Go desktop game launcher. Its GUI is MyGo (`ui/`, immediate mode, no cgo), and it syncs saves through
rclone, embedded as a Go library.

Where to read more:

- `README.md` and `docs/`: features and usage.
- `docs/architecture.md`: the package layers, the shared `services` API, the GUI structure and the cloud layout.
- `CONTRIBUTING.md`: build, test and packaging steps.

Paths in backticks are relative to the repository root.

## Read these first

Some areas have their own notes. Read the one that matches what you are changing:

| If you change | Read |
| --- | --- |
| `ui/`, or MyGo code elsewhere | `ui/CLAUDE.md` (translations, threading, controller and keyboard use, MyGo pitfalls, look, page structure) |
| `android/`, `mobile/` or the Android build scripts | `android/CLAUDE.md` (it loads by itself only for files under `android/`) |
| sync, transfer, backup or rclone code, or code elsewhere that reads or writes save folders | `internal/cloudsync/CLAUDE.md` |

## Build and tooling

- **GUI toolkit.** The GUI is [MyGo](https://github.com/egoist/mygo) (Go 1.27.3).
  - No cgo, no C compiler and no GUI dev packages. Every build cross-compiles from any host.
  - `CGO_ENABLED=0 go test ./...` runs the whole suite.
  - At run time Linux needs GTK 3 (loaded with dlopen).
  - `mygo.json` (name, identifier, icon) configures `go tool mygo build`. It makes the Windows exe resources (icon,
    per-monitor DPI manifest, version info) and the macOS `.app`.
- **Building and releasing.** All build output goes to `dist/`.
  - The Windows build is `go build -trimpath -ldflags "-s -w -H windowsgui" -o dist/carryover.exe .`.
  - For other platforms, packaging, version stamping and releases, use the `build-release` skill (see also
    CONTRIBUTING.md).
- **Android, from anywhere in the repo:**
  - Never commit a keystore.
  - `mobile` is the only API Kotlin sees.
  - `GOOS=android` also satisfies the `linux` build tag, so `_other.go` files are compiled in.
  - Desktop code must keep reading only its own device's launch fields.
  - Map a new desktop emulator preset that has an Android app in `EmulatorPresets.onAndroid`.
- **Generated files.** Do not edit them by hand.
  - `internal/saves/ludusavi/index.json.gz` (the embedded Ludusavi save-path index): `go run ./internal/saves/ludusavi/gen`
    downloads the manifest and rebuilds it.
  - `internal/app/version/zz_release.go`: written by the release scripts.
- **Testing the binary.** Run it with `CARRYOVER_HOME=<dir>` to use an isolated data dir (settings, library,
  rclone.conf, state). Never test against the real user config dir.

## Architecture rules

### The `services` API

`services/` is the API over `internal/core`, shared by both apps: the desktop GUI and Android (through `mobile`).

- Keep GUI-toolkit, Steam-only and Android-only assumptions out of it. Pass a platform choice in as a parameter
  (`defaultRootOn(goos, ...)`) rather than adding `runtime.GOOS` checks.
- `mobile` may read `internal/core` directly, but every change goes through `services`. It holds the locks, the
  session checks and the `Bus` events. `TestMobileWritesThroughServices` allowlists the `s.core` reads.
- `services` reports changes through `services.Bus` (library, status, prompt and sync-progress callbacks, called on
  arbitrary goroutines).
  - Desktop: `ui/store` is the only listener. It keeps the shared state and tells pages by topic (see "Desktop GUI"
    in `docs/architecture.md`).
  - Android: `mobile` forwards them to `Host`.

### Package layout

- `internal/` is grouped by layer. `app`, `cloudsync`, `saves` and `stores` are at the bottom; `library` and
  `launcher` sit above them, then `core`.
- Import only from your own group or below, never upward.
- Put a new package in the group that matches what it knows about (see "Code map" in `docs/architecture.md`).
- `ui/kit` holds the reusable MyGo building blocks: cards, badges, rows, layouts, palette and theme, toaster, image
  cache, `kit.OnUI` and `kit.Async`.
  - It must stay toolkit-only: no `i18n`, `services` or `core` import, and no user-visible text (pass labels in).
  - New generic widgets go there with exported names. Anything that knows about games or translations stays in the
    other `ui/` packages.
  - Tests that run UI work inline set `kit.OnUI`.
- Never make the default-focused button one that overwrites saves (`kit.FocusSafe`).

### Text the core shows to users

Status, progress, errors people can act on and hints are a message of `internal/app/msg`, never a plain string (see
"Translating the core's text" in `docs/architecture.md`).

- Define the message in `catalog.go`, one line each. Codes are stable: they are saved and read by the apps.
- Make errors with `msg.X.Err` or `msg.X.Wrap`, not `errors.New` or `fmt.Errorf`.
- Give a view field with such text a `...Msg` field next to it, and clear both together.
- Add the text to every `ui/i18n/translations/*.json` (the English template is the key), every `strings.xml` file
  and `data/CoreMessages.kt`. `TestCoreMessagesAreInTheCatalog` and `TestAndroidCatalog` check this.
- Apps show it with `i18n.Msg`, `i18n.Text` or `i18n.Err` (desktop), or `Texts.core`, `Texts.error` or `coreText`
  (Android). Never use `err.Error()` or `e.message`.
- Every exported `mobile` function that returns an error starts with `defer wire(&err)`.
- Technical errors, the log and the CLI stay English.

### Cloud providers

- Supported: Google Drive, Dropbox, OneDrive, WebDAV, SFTP and SMB. `local` is compiled in but hidden, because it is
  needed to read save folders.
- Backend imports and the `Supported` list live together in `internal/cloudsync/cloud/backends.go`. Keep them in sync
  (`TestProvidersMatchSupported`).
- Never import `backend/all`.

## Play sessions and syncing

### Desktop play session

Steam's "Exit game" or "Stop" kills the `carryover run` wrapper together with the game:

| OS | What happens |
| --- | --- |
| Linux | SIGKILL |
| Windows | WM_CLOSE first (the wrapper window ignores it once the game has started), then a kill |
| macOS | A quit request that reaches the window's close handler, then a signal to every process it started |

- MyGo quits the app on SIGINT and SIGTERM, so the wrapper window takes those signals over once the game runs
  (`wrapperClose.holdSignals`).
- `Play` writes the session marker (`state/<CloudKey>.session`, JSON with game and emulator) and calls
  `Core.WatchSession`. That starts `carryover finish-session --home <dir> <key>` through `internal/app/detach`:
  - Linux: `systemd-run --user`.
  - Windows: WMI `Win32_Process.Create`.
  - macOS: a shell that backgrounds it and exits. launchd adopts the process, so it is no longer a descendant that
    Steam signals.
- Anything started directly by the wrapper dies with it, even outside the job object.
- Start the watcher from `core.SelfExecutable()`, not `os.Executable()`. The AppImage's FUSE mount disappears with
  the wrapper, and the watcher would then die with SIGBUS.
- The watcher inherits no environment, so pass everything as arguments.
- Once the wrapper's local lock is free and the marker is still there, `Core.FinishSession`:
  - uploads (push only, never pull; a conflict is flagged),
  - releases the cloud lock,
  - returns a `core.Notice`, shown as a desktop notification (`internal/app/notify`).
- In gamescope, or if sending fails, the notice is saved to `state/notices/` and the UI shows it once
  (`TakeNotices`).
- Tests replace `startDetached` and `notifySend` in `main`, and never set `Core.WatchSession` in `core`.

### Detached sessions (Android)

See `docs/android-architecture.md`.

- `Play` is `beginPlay` + `launcher.Run` + `playSession.end`.
- `Core.StartSession` runs only the start (no launch), writes the marker with `Detached` and releases the local
  lock. `Core.EndSession` (the same as `FinishSession`) ends it.
- Nothing holds the local lock in between. An open detached session (`Core.SessionOpen`) is what keeps manual
  sync, backup, restore (`core.ErrPlaying`, which wraps `syncer.ErrLocked`) and `RecoverSessions` away. Keep that
  check in any new operation that writes a game's local saves (`SyncService.lockGame`).
- Any failure of `EndSession` marks the marker `Ended`, because the game has closed all the same. That makes the
  session no longer open.
- `Core.PendingSessions` lists those, and `Core.EndPending` finishes only a marker that is still `Ended` (checked
  under the local lock). A background retry (`SyncWorker`) can therefore never end a session that was started again.

### Offline

- Play sessions, `FinishSession`, `RecoverSessions` and `SyncService.Sync` / `SyncAll` first call `Core.Online`
  (`cloud.Client.Probe`, bounded by `probeTimeout`; tests stub `Core.probe`). rclone's retries take minutes without
  a network.
- Offline (`cloud.IsOffline`, wrapping `ErrOffline`) is not a sync error: no `SetError` and no failure prompt. The
  game starts without syncing, and after playing the marker is kept with `Ended` for `RecoverSessions`.
- Before playing, only a failed *plan* counts as offline. A failed download keeps the prompt, because the saves may
  be half replaced.
- Never hold a game's local lock across unbounded cloud I/O. `Play` waits only `localLockWait` for it.

### Cancelling

- Syncs are cancellable through their `context`: `SyncService.Cancel`, `SessionService.Cancel` (via
  `SessionUI.SyncCancelable`) and Ctrl+C in `carryover sync`.
- Cancelling is not an error (no `SetError`). A partly written backup is deleted (`discardBackup`).
- In a play session only the sync phases are cancellable, never the game process.

### Single instance

The main GUI is single-instance per data dir (`internal/app/singleinstance`, loopback TCP plus `state/gui.addr`).
`carryover run` wrapper windows skip it.

## Self-update

Code: `internal/app/update` and `services.UpdateService`.

- The release file names, their inner layout and `SHA256SUMS.txt` from `release.yml` are what installed versions
  download. Renaming or reshaping one breaks updating for everyone.
- A download without a matching checksum is never installed.
- The program is replaced under its own name (Steam shortcuts depend on it). Files an update leaves behind use the
  `.update-new` and `.update-old` suffixes, and `update.Cleanup` removes only those.
- `Install` is refused while `core.InUse`. Dev builds never check for updates.
- Channels are the settings' `UpdateChannel` (`""` for stable, `"prerelease"`). A channel never downgrades.
- The Windows installer is run as `/S /UPDATE`, with no `/D` (it needs to be unquoted).
- The desktop shell must close the single instance before starting the new version.

## Library, games and emulators

### Games and devices

- Games are identified by UUID, not name.
- Per-device data lives in `Game.Devices[deviceID]`. Merges are per device, by `UpdatedAt`.
- `library.Store` returns deep copies. Keep it that way.
- Android's device ID is derived on a first start from `ANDROID_ID` (`mobile.Init`'s `deviceKey`,
  `appdir.DeviceIDFrom`). Keep it stable and never re-randomize it.
- A game's or emulator's own `UpdatedAt` decides whose shared fields win a merge. Stamp it only when a shared field
  changes (`sameSharedGame`), never for a device-only edit.
- A device's entries can't be deleted from the maps by hand, because merges bring them back. Use
  `Store.ForgetDevice` or `Store.MoveDevice` (`Core.ForgetDevice` or `Core.ReuseDevice`). `ReuseDevice` moves an
  earlier install's settings to this device's own ID, never the other way.
- `library.CatalogVersion` makes older clients refuse to rewrite a catalog they don't understand. It is 3 only
  once a device has been forgotten (`Device.ForgottenAt` in `Catalog.Devices`), otherwise 2.

### Emulators

- A game's saves are keyed by a sync key, `core.SyncKey(gameID, emulatorID)`: `gameID` for the native profile,
  `gameID.emulatorID` for an emulator. It is what `syncer.Job.GameID` holds, so each emulator has its own cloud
  folder, state, lock, backups and session marker.
- `services/` methods that take a "gameID" for sync, backups, status and Steam accept either form
  (`core.ParseKey`).
- Native games keep the bare id, so existing cloud data needs no migration.
- Emulators (`library.Emulator`) are global. `DeviceConfig.Emulators`, `LastEmulator` and `Game.Emulators` hold the
  per-game data.
- An emulator may opt in to another's cloud save (`GameEmulator.ShareWith`). Then `core.CloudKey` (cloud folder,
  cloud lock, local lock, session marker, backups) differs from `SyncKey` (sync state, `Job.StateKey`), so use the
  right one.
- A sharing emulator's slots are filled in on load and not stored (`withSharedSlots`, `compactGame`).
- `Emulator.Platforms` (a shared field; empty means any) says where an emulator has a version.
  - On another platform it is `NoVersionHere` in `services` views, and is left out of the desktop's ways to play
    and of the game's readiness.
  - `Emulator.RunsOn` also treats a stored "Lemon" as Android only.
  - `EmulatorService.Save` keeps the stored platforms when the input's are nil, so clients that don't know them
    never drop them.

### Emulator save suggestions

Code: `internal/saves/emumanifest` and `services/emulator_suggest.go`.

- They use the per-game manifests of sharkusmanch/ludusavi-emulator-manifests. These are downloaded on demand into
  `<data>/manifests/` and never embedded (they are tens of MB, and the repo has no license).
- `Emulator.Preset` and `EmulatorDevice.DataDir` say where `<root>` is.
- **yuzu family (Eden, Citron, Suyu, yuzu).** A game's save is synced as the exact title folder of this device's own
  profile (`internal/saves/yuzu` reads the emulator's `profiles.dat`), as two slots keyed `account` and `device`.
  The profile ID differs per installation and must never be part of the cloud layout, or the other device gets an
  "orphaned profile".
- **Ryujinx.** Its manifest has one entry for all saves, so per-game saves come from its own index
  (`internal/saves/ryujinx`, the `{ryujinx:<title id>:account|device}` path token) and sync the committed copy
  (`.../<id>/0`) only.

### Save locations (slots)

A slot is shared: every device syncs its own folder with the same cloud folder through the same filters.

- Anything that puts a suggested folder into a slot goes through `services.PlaceSuggestion` (the desktop editor and
  `mobile`).
- A slot another device uses takes only a folder of the same name with compatible filters. Its filters are never
  changed (`SlotState.TakesFilters`).
- Autofill adds no slot to a game set up elsewhere, because every device needs a folder for each slot before it can
  sync.

### Launcher modes

`LaunchHeroic`, `LaunchLutris` and `LaunchBottles` start the game through that launcher (`heroicSpec`, `lutrisSpec`
and `bottlesSpec` in `core/session.go`), so it keeps the launcher's Wine prefix.

- `Exe` only identifies the game and names the process to wait for.
- `throughLauncher` keeps the mode on a direct Steam shortcut.
- **Lutris** (Linux only) is read from its `games/<slug>-<ts>.yml`, never `pga.db`. `internal/stores/lutris` takes
  the library slug for `lutris:rungame/<slug>` from the file name, or from `game_slug` while the file still carries
  the installer's `slug` (saving a game's settings in Lutris renames the file).
- **Bottles** (Linux) is read from its config files only (`internal/stores/bottles`: `data.yml`'s
  `custom_bottles_path`, `bottle.yml`, `placeholder.yml`; `wineprefix` uses it too). The command is
  `bottles-cli run -b <bottle Name>`, with `-p <program>` only when that name is unique in the bottle, else
  `-e <exe>`.

### Deleting

Deleting is a tombstone (`Deleted`, `DeletedAt`) that keeps the whole record for `library.TrashRetention` (30 days),
so `Store.Restore` can undo it.

- `Store.ExpireTrash` (run from `Core.syncLibrary` and `LibraryService.Trash`) then reduces it to id, name and
  timestamps. So does `DeleteForever` (`gone()`).
- `MergeGame` and `MergeEmulator` never merge settings back into a `gone` winner.
- Cover images are removed only at that point (`Core.DropImages`), never on a soft delete.
- "Delete with saves" (`LibraryService.DeleteWithSaves`, `EmulatorService.DeleteWithSaves`) purges the
  `games/<key>` cloud folders before the tombstone is stripped. It uses `Core.SaveKeysOf*` and `PurgeSaves`, which
  list the cloud folder so stale emulator folders are found.
- `Core.Leftovers` lists `games/` folders that no game uses (not those of a game in the trash).
  `RestoreLeftover` rebuilds the game from the cloud manifest's slots.

## Steam

`shortcuts.vdf` is binary VDF. Writes must keep the `.carryover.bak` backup. Steam overwrites the file on exit, so
users must restart Steam.

## Platforms

Changes must work on Windows, Linux and macOS.

- Linux includes the Steam Deck and SteamOS, with Proton games wrapped through `-- %command%`.
- macOS has no Proton. Steam wraps native games the same way.
- OS-specific code goes in `_windows.go`, `_darwin.go` and `_other.go` files with build tags. Where a `_darwin.go`
  exists, `_other.go` is `!windows && !darwin` (Linux only). Otherwise macOS gets the `_other.go` code.
- A game or emulator exe may be a macOS `.app` bundle (a folder).
  - `launcher.BundleExe` resolves it to `Contents/MacOS/<CFBundleExecutable>` when starting.
  - The exe pickers use `kit.PickProgram` (MyGo's system open dialog, which lets a bundle be chosen as one file).
  - A program picked inside a bundle is still stored as the bundle (`launcher.AppBundle`).
- On macOS `{appdata}`, `{localappdata}` and `{xdgdata}` are all `~/Library/Application Support`. `Contract`
  prefers `{appdata}` there.
- The GUI needs no cgo, so `GOOS=linux CGO_ENABLED=0 golangci-lint run ./...` type-checks everything from any host.

## Conventions

- Commit messages use Conventional Commits: `feat:`, `fix:`, `chore:`, `refactor:`, `test:`, `docs:`.
