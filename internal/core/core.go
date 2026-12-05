// Package core wires Carryover's components together. It is used by both the
// GUI services and the command line modes.
package core

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/akfaiz/carryover/internal/app/appdir"
	"github.com/akfaiz/carryover/internal/app/msg"
	"github.com/akfaiz/carryover/internal/cloudsync/cloud"
	"github.com/akfaiz/carryover/internal/cloudsync/syncer"
	"github.com/akfaiz/carryover/internal/library"
	"github.com/akfaiz/carryover/internal/saves/pathvar"
	"github.com/akfaiz/carryover/internal/stores/steam"
)

// Core holds application state.
type Core struct {
	Dirs     appdir.Dirs
	Settings *appdir.SettingsStore
	Library  *library.Store
	States   *syncer.StateStore

	steamOnce sync.Once
	steamRoot string

	evMu    sync.RWMutex
	onEvent func(syncer.Event)

	libMu sync.Mutex // serializes SyncLibrary (read, merge, write)

	playing sync.Map // gameID -> struct{}: games Play is running in this process

	// WatchSession, if set, is called (on its own goroutine) when a play
	// session has written its session marker, with the session's cloud key.
	// It starts a watcher outside the game's process tree that runs
	// FinishSession once this process is gone, so a session killed with the
	// game (Steam's "Exit game") still uploads its saves.
	WatchSession func(cloudKey string)

	// probe, if set, replaces the check that the cloud can be reached (tests).
	probe func(ctx context.Context) error
}

// ErrOffline is wrapped by errors meaning the cloud couldn't be reached (no
// internet). It is not a sync failure: the saves stay on this device and the
// next sync uploads them.
var ErrOffline = cloud.ErrOffline

// IsOffline reports whether err means the cloud couldn't be reached.
func IsOffline(err error) bool { return cloud.IsOffline(err) }

// probeTimeout bounds the check that the cloud can be reached before a play
// session's syncs. Without it, rclone's retries took minutes offline.
var probeTimeout = 8 * time.Second

// Online checks within probeTimeout that the cloud answers. The error wraps
// ErrOffline when it doesn't.
func (c *Core) Online(ctx context.Context) error {
	if c.probe != nil {
		return c.probe(ctx)
	}
	eng, err := c.Engine()
	if err != nil {
		return err
	}
	return eng.Client.Probe(ctx, probeTimeout)
}

// offline reports whether err (from a call made with ctx) means the cloud
// couldn't be reached, rather than that ctx was cancelled.
func offline(ctx context.Context, err error) bool {
	return err != nil && ctx.Err() == nil && cloud.IsOffline(err)
}

// New opens Carryover's data directory.
func New() (*Core, error) {
	dirs, err := appdir.Resolve()
	if err != nil {
		return nil, err
	}
	settings, err := appdir.OpenSettings(dirs.SettingsFile())
	if err != nil {
		return nil, err
	}
	lib, err := library.Open(dirs.LibraryFile())
	if err != nil {
		return nil, err
	}
	if err := cloud.Init(dirs.RcloneConfig()); err != nil {
		return nil, err
	}
	return &Core{
		Dirs:     dirs,
		Settings: settings,
		Library:  lib,
		States:   &syncer.StateStore{Dir: dirs.StateDir()},
	}, nil
}

// DeviceID returns this device's id.
func (c *Core) DeviceID() string { return c.Settings.Get().DeviceID }

// Platform is this device's platform as its record in the library says
// (RegisterDevice): its GOOS, "android" on Android.
func (c *Core) Platform() string { return runtime.GOOS }

// SetEventHandler sets the receiver of sync progress events.
func (c *Core) SetEventHandler(fn func(syncer.Event)) {
	c.evMu.Lock()
	c.onEvent = fn
	c.evMu.Unlock()
}

func (c *Core) emit(ev syncer.Event) {
	c.evMu.RLock()
	fn := c.onEvent
	c.evMu.RUnlock()
	if fn != nil {
		fn(ev)
	}
}

// SteamRoot returns the detected Steam installation ("" if none).
func (c *Core) SteamRoot() string {
	c.steamOnce.Do(func() { c.steamRoot = steam.FindRoot() })
	return c.steamRoot
}

// CloudConfigured reports whether a remote is selected.
func (c *Core) CloudConfigured() bool { return c.Settings.Get().CloudBase() != "" }

// Engine returns a sync engine for the configured remote.
func (c *Core) Engine() (*syncer.Engine, error) {
	s := c.Settings.Get()
	cl, err := cloud.NewClient(s.CloudBase())
	if err != nil {
		return nil, err
	}
	return &syncer.Engine{
		Client:     cl,
		States:     c.States,
		Device:     syncer.Device{ID: s.DeviceID, Name: s.DeviceName},
		Retention:  s.BackupRetention,
		SafetyDir:  c.Dirs.SafetyDir(),
		SafetyKeep: s.SafetyCopies,
		// Every release since the one that started reading them reads
		// compressed cloud saves; a game's folder is converted on its next push.
		WriteFormat: syncer.FormatZstd,
		OnEvent:     c.emit,
	}, nil
}

// PathContext returns the token context for a game on this device.
func (c *Core) PathContext(g library.Game) pathvar.Context {
	return c.PathContextFor(g, "")
}

// Job builds the sync job for a game's native profile on this device. See
// JobFor for emulator profiles.
func (c *Core) Job(g library.Game) (syncer.Job, error) {
	return c.JobFor(g, "")
}

func labelOr(s library.SaveSlot) string {
	if s.Label != "" {
		return s.Label
	}
	return s.Key
}

const catalogPath = "library.json"

// SyncLibrary merges the cloud catalog into the local library and uploads the
// result, then syncs the cover and artwork images the games refer to (unless
// Settings.CoversLocalOnly keeps them on this device). Calls
// are serialized so a background publish and a manual sync can't overwrite
// each other's upload.
func (c *Core) SyncLibrary(ctx context.Context) error {
	return c.syncLibrary(ctx, true)
}

// SyncCatalog is SyncLibrary without the images: one round trip less, for
// when the caller is waiting (before a game starts).
func (c *Core) SyncCatalog(ctx context.Context) error {
	return c.syncLibrary(ctx, false)
}

func (c *Core) syncLibrary(ctx context.Context, withImages bool) error {
	c.libMu.Lock()
	defer c.libMu.Unlock()
	c.ExpireTrash(ctx)
	c.RegisterDevice()
	s := c.Settings.Get()
	if !s.SyncLibrary || s.CloudBase() == "" {
		return nil
	}
	cl, err := cloud.NewClient(s.CloudBase())
	if err != nil {
		return err
	}
	if err := c.syncCatalog(ctx, cl); err != nil {
		return err
	}
	if withImages && !s.CoversLocalOnly {
		// Missing images only cost a blank tile: don't fail the library sync.
		if err := c.syncCovers(ctx, cl); err != nil && ctx.Err() == nil {
			log.Printf("cover sync: %v", err)
		}
	}
	return nil
}

func (c *Core) syncCatalog(ctx context.Context, cl *cloud.Client) error {
	var remote library.Catalog
	found, err := cl.ReadJSON(ctx, catalogPath, &remote)
	if err != nil {
		return msg.CloudLibraryRead.Wrap(err)
	}
	if found {
		if _, err := c.Library.MergeCatalog(remote); err != nil {
			return err
		}
	}
	local := c.Library.Catalog()
	if found && catalogsEqual(local, remote) {
		return nil
	}
	return cl.WriteJSON(ctx, catalogPath, local)
}

func catalogsEqual(a, b library.Catalog) bool {
	if len(a.Games) != len(b.Games) || len(a.Emulators) != len(b.Emulators) || a.Version != b.Version {
		return false
	}
	if len(a.Devices) != len(b.Devices) {
		return false
	}
	for id, d := range a.Devices {
		o, ok := b.Devices[id]
		if !ok || o.Name != d.Name || o.Platform != d.Platform || !o.UpdatedAt.Equal(d.UpdatedAt) || !o.ForgottenAt.Equal(d.ForgottenAt) {
			return false
		}
	}
	eidx := map[string]library.Emulator{}
	for _, e := range b.Emulators {
		eidx[e.ID] = e
	}
	for _, e := range a.Emulators {
		o, ok := eidx[e.ID]
		if !ok || !o.UpdatedAt.Equal(e.UpdatedAt) || o.Deleted != e.Deleted || len(o.Devices) != len(e.Devices) {
			return false
		}
		for k, d := range e.Devices {
			if !o.Devices[k].UpdatedAt.Equal(d.UpdatedAt) {
				return false
			}
		}
	}
	idx := map[string]library.Game{}
	for _, g := range b.Games {
		idx[g.ID] = g
	}
	for _, g := range a.Games {
		o, ok := idx[g.ID]
		if !ok || !o.UpdatedAt.Equal(g.UpdatedAt) || o.Deleted != g.Deleted || len(o.Devices) != len(g.Devices) {
			return false
		}
		for k, d := range g.Devices {
			if !o.Devices[k].UpdatedAt.Equal(d.UpdatedAt) {
				return false
			}
		}
	}
	return true
}

// SelfExecutable returns the path Steam should launch for Carryover.
func SelfExecutable() (string, error) {
	if p := os.Getenv("APPIMAGE"); p != "" && runtime.GOOS == "linux" {
		return p, nil
	}
	p, err := os.Executable()
	if err != nil {
		return "", err
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	return p, nil
}
