# Android

Notes for the Android app and the `mobile` bridge. Paths in backticks are relative to the repository root. For the
design, see `docs/android-architecture.md`.

## Build and CI

- `scripts/android-build.ps1` (Windows) or `scripts/android-build.sh` (Linux, macOS) builds the Go core and the
  APKs.
  - The Go core is a gomobile bind of `mobile` into `android/app/libs/carryover-core.aar`. To run only that step,
    use `scripts/android-bind.sh`, and rerun it after Go changes.
  - The APKs go to `dist/carryover-<version>-android-<abi>[-debug].apk`.
  - `-Release` or `--release` signs with the key from `CARRYOVER_KEYSTORE`, `CARRYOVER_KEYSTORE_PASSWORD` and
    `CARRYOVER_KEY_ALIAS`. Never commit a keystore.
  - `-SkipBind` or `--skip-bind` reuses the Go core.
  - Gradle reads the version and ABIs from `-Pcarryover.versionName`, `-Pcarryover.versionCode` and
    `-Pcarryover.abis`.
- CI (`ci.yml`, job `android`) builds the app and runs `testDebugUnitTest lintDebug`. Lint errors fail it.
- `release.yml` attaches signed APKs, with the key from the `CARRYOVER_KEYSTORE_BASE64`,
  `CARRYOVER_KEYSTORE_PASSWORD` and `CARRYOVER_KEY_ALIAS` secrets.

## The `mobile` bridge

- `mobile` is the only API Kotlin sees: JSON strings in and out, plus the `Host` callback interface.
- An Android process has no `HOME` or writable `/tmp`, so `mobile.Init` sets `HOME`, `TMPDIR` and `XDG_*` itself.
- rclone's OAuth reaches the browser through `oauthutil.OpenURL` → `Host.OpenURL`.
- `GOOS=android` also satisfies the `linux` build tag, so `_other.go` files are compiled in.

### Launch settings

Android keeps its launch settings in the existing per-device fields, with no catalog change:

| Field | Holds |
| --- | --- |
| `EmulatorDevice.Exe` | `package` or `package/activity` |
| `EmulatorDevice.Args` | an optional `am start`-style template with `{rom}` (parsed by `android/.../core/Launch.kt`) |
| `EmulatorConfig.Rom` | a path or a `content://` URI |
| `DeviceConfig.Exe` | an Android game's package |

Desktop code must keep reading only its own device's launch fields.

## UI building blocks

Screens build on `ui/kit/Kit.kt` and the look in `ui/kit/Theme.kt`. They are the twin of the desktop's `ui/kit`:
`AppButton`, `Callout`, `EmptyState`, `SectionCard`, `PageTopBar` and `PageColumn`. `StyleTest` fails on raw Material
buttons and cards, literal radii and colours, and filled icons.

### Motion

See "Motion" in `docs/android-architecture.md` and `ui/kit/Motion.kt`.

- What is on its way out gets `Modifier.inert()` and draws from the state it was given.
- `ListRows` takes a key and stays composed while empty (in a `ListCard`).
- Items of a list that uses `animateItem` have keys. Those below a growing card use
  `placementSpec = PlacementMotion`, because the pages' `SharedTransitionLayout` would otherwise make them jump
  ahead of it.
- A game's cover is marked with `sharedCover` once per page.

### D-pad

- `AppButton` draws the focus ring itself.
- In a dialog that can overwrite or delete anything, the button that changes nothing (Cancel, Decide later) takes
  `Modifier.dpadStart()`. Without it the first press lands on the first button.

### Text, theme and language

- UI text goes in `res/values/strings.xml`. Translations are in `res/values-es/`, `res/values-in/` (Bahasa
  Indonesia) and `res/values-pt-rBR/`.
- `CatalogTest` checks every `values-*/strings.xml` against English, and that `ui/` and `launch/` pass no literal to
  `Text(...)`.
- The theme is the core's `Settings.Theme`. The language is set per app (`AppLanguage`).

## What the app shows

The app shows only what plays on Android (`EmulatorPresets.onAndroid`, `GameView.forAndroid`). Map a new desktop
emulator preset that has an Android app there.

## `LaunchActivity` is exported

`launch/LaunchActivity` is exported for frontends and shortcuts (`docs/android-frontends.md`). Keep these checks:

- It may only start apps set up on this device as an emulator or a game's app, never Carryover.
- It passes on only the URI grants the caller gave (`launch/Forward.kt`, unit tested).

## Structure and layering

### The `ui/` folders

`android/.../ui/` is split by folder:

| Folder | Holds | May import |
| --- | --- | --- |
| `kit` | building blocks, theme, focus, page insets | no other `ui` folder |
| `nav` | `Screen`, `Nav` | no other `ui` folder |
| `state` | `AppViewModel`, `DisplayLogic` | no other `ui` folder |
| `components` | shared widgets that know the app | `kit` and `state` |
| one per feature: `library`, `game`, `emulators`, `settings`, `cloud`, `backups`, `trash`, `art` | its screens with their view model | `kit`, `nav`, `state`, `components` and itself, never another feature |

`ui/App.kt` is the shell that ties them together.

### Layers

`LayeringTest` checks the app's layers:

- `ui/` screens (not `*ViewModel.kt`) never use `Core`, `AppPrefs`, `AppServices` or `SettingsRepository`,
  `SessionManager` or `SessionService`, or `BackgroundSync`.
- `core/` imports nothing above it. `data/` imports nothing from the screens.
- The session rules (`session/SessionManager`, `PlayFlow`, `PendingUploads`, `Front`) import no `android.*`, so they
  run in JVM tests against a fake `SessionCore`.

### View models and the data layer

- There is one view model per area: `AppViewModel`, `SettingsViewModel`, `CloudViewModel`, `TrashViewModel`,
  `ArtViewModel`, `BackupsViewModel`, `SuggestViewModel` and `LaunchViewModel`.
- They are plain `ViewModel`s with no `android.*` import (`LayeringTest`).
- They take `AppServices` (`data/`), which holds:
  - the `SettingsRepository` shared state,
  - `Messenger` and `Texts`,
  - the `CoreApi`,
  - the `AppPlatform` for everything Android.
- `LaunchViewModel` takes a `LaunchPlatform` made for the incoming intent.
- Tests pass the fakes in the test sources.
- Syncing is `data/SyncController`, plain Kotlin over `SyncCore`.
- `Core` is the only real `CoreApi`. To add a new bridge call, add it to `core/CoreApi.kt`. A word the core sends
  (action, kind, answer) becomes an enum in `Models.kt`, with a default for unknown values.
