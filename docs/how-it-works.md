# How Carryover syncs saves

Each game has one copy of its saves in the cloud. Every device keeps a record of the cloud state it saw at its
last successful sync, and compares three things: its local save files, the cloud copy and that record.

```mermaid
flowchart TD
    Play([Play]) --> Scan["Scan local saves,<br/>read the cloud manifest"]
    Scan --> Changed{"What changed since<br/>the last sync?"}
    Changed -->|cloud only| Pull["Pull changed files<br/>(local saves backed up first)"]
    Changed -->|both| Choose[You choose]
    Changed -->|local only| Push["Push changed files<br/>(cloud saves backed up first, if on)"]
    Changed -->|nothing| Lock
    Choose -->|keep cloud| Pull
    Choose -->|keep local| Push
    Pull --> Lock
    Push --> Lock
    Lock["Lock the game in the cloud<br/>(asks first if another device holds it)"] --> Run([Game runs])
    Run -->|quit| Final[Push changed files]
    Final --> Release[Release the lock]
```

1. **Before playing**, Carryover scans the local save folders and reads the cloud manifest (the file list with a
   SHA-256 for each file). Once the saves are in sync, it writes a lock in the cloud ("being played on
   `<device>`") so another device knows the game is in use.
2. **It decides what to do:**

   | Local | Cloud | Result |
   |---|---|---|
   | unchanged | unchanged | nothing to do |
   | unchanged | newer | **pull** the cloud saves |
   | changed | unchanged | **push** the local saves |
   | changed | changed (and different) | **conflict**, you choose which side to keep |

   A device that has never synced the game pulls if it has no local saves, pushes if the cloud has none, and
   reports a conflict if both have different saves. A save folder that went missing or was emptied is reported
   as a conflict, never uploaded as "delete everything".
3. **Only the difference is transferred.** Files are compared by size and SHA-256, so unchanged files are not
   uploaded or downloaded again, and files that were deleted on one side are removed on the other.
4. **The side being overwritten is backed up first.**
   - With **"Back up saves to the cloud before they're overwritten"** turned on in Settings (off by default,
     because the upload slows syncs), it is zipped into the game's cloud backups. The last N are kept.
   - With it off, a download that would replace this device's saves first zips them on the device
     (the last 5 per game; Settings sets how many, 1–100). Nothing is uploaded.
   - With it off, **keeping this device's saves in a conflict still backs up the cloud saves** in the cloud, because
     this device never had them (the last 5 per game). So does forcing an upload over newer cloud saves
     (`carryover sync <game> --push`).
   - Old backups and copies are removed only after the sync works, so one that keeps failing doesn't push them
     out. A download that fails without changing your saves doesn't keep the new copy it made either.
   - "Back up now" on the game page makes a manual backup. Manual backups are pinned, and pinned backups are never
     deleted automatically. You can pin any backup, and restore any of them from the game page.
5. **After you quit the game**, the new local saves are pushed and the lock is released.

In Steam, the shortcut `carryover run <game>` does the same steps around the game process. You can cancel a sync
while it runs, but never the game itself.

> [!NOTE]
> **Steam's "Exit game" / "Stop" is fine.** Carryover still uploads your saves a few seconds later and lets you
> know with a notification (in Steam Deck Game Mode, the next time you open Carryover). On Linux this needs systemd,
> which SteamOS has; without it (e.g. Flatpak Steam), press "Sync now" before you play on another device.

## Without internet

Carryover checks that the cloud answers before each sync of a play session (a few seconds at most).

- **Offline before playing:** the game starts without syncing. Nothing is locked in the cloud.
- **Offline after playing:** the saves stay on this device and the game shows "not uploaded". The next sync or play
  uploads them. The cloud lock is released by that play or the next start of Carryover; until then, your other
  devices say the game is being played here (for at most 12 hours).
- If you also played on another device meanwhile, the next sync reports a conflict and you choose which saves to
  keep. Nothing is overwritten without asking.

## Two devices

Playing on a PC, then on a Steam Deck:

```mermaid
sequenceDiagram
    participant PC
    participant Cloud
    participant Deck
    Cloud-->>PC: manifest: nothing new
    PC->>Cloud: lock: "being played on PC"
    Note over PC: game runs
    PC->>Cloud: push changed files, unlock
    Cloud->>Deck: manifest: cloud is newer
    Cloud->>Deck: pull (Deck saves backed up)
    Deck->>Cloud: lock: "being played on Deck"
    Note over Deck: game runs
    Deck->>Cloud: push changed files, unlock
```

If the Deck had started the game while the PC still held the lock, Carryover would say the game is being played
on the PC and ask whether to play anyway.

## Games played without Carryover

When the launcher opens or regains focus, it checks for saves that changed since their last sync (for example, the
game was started outside Carryover) and marks those games "not uploaded". Press "Sync now" to upload them.

## Emulators

Each emulator a game uses keeps its own saves in the cloud, so they never mix; the same emulator on another device
shares them.

## On Android

An Android app can't wait for another app the way a Steam shortcut waits for a game, so the Android app starts the
game itself: Play (or a frontend, or a home-screen shortcut) syncs first, then starts the emulator. While you play,
it watches which app is on screen (with Usage access) and uploads once you've left the game for 10 seconds, or when
you tap **Done playing** in its notification; a notification tells you how it went. A game started from the emulator
directly isn't synced around it: the next time you open Carryover, it is marked "changed here". See
[Android architecture](android-architecture.md).

## What is stored in the cloud

Each save file is stored compressed on its own (zstd, as `<name>.zst`), so the saves take less cloud space and a
sync still uploads only the files that changed. Saves that are already compressed by the game shrink little, but
cost nothing extra. Game folders synced by an older version are converted the next time their saves are uploaded.
That upload sends every file and then removes the old ones, which can take a few minutes for a game with many
files. If you cancel while they are being removed, the saves are already uploaded; the next upload removes the rest.

Update all your devices to Carryover 0.7.0 or later: older versions can't download compressed saves. Before you try
to sync on an older one, read
[what retrying there does to your backups](troubleshooting.md#an-older-version-says-a-save-file-isnt-found-in-the-cloud).

See [Cloud layout](architecture.md#cloud-layout) in the architecture notes.
