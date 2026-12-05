package core

import (
	"log"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/akfaiz/carryover/internal/app/msg"
	"github.com/akfaiz/carryover/internal/cloudsync/syncer"
	"github.com/akfaiz/carryover/internal/library"
)

// ErrThisDevice is returned when a device operation names this device itself.
var ErrThisDevice = msg.LibraryThisDevice.Err()

// ErrSessionsOpen is returned by ReuseDevice while a play session hasn't
// finished: the settings it plays with could change under it.
var ErrSessionsOpen = msg.SessionOpen.Err()

// ErrOtherPlatform is returned by ReuseDevice for a device whose Carryover
// runs on another platform: its save folders are not where this device keeps
// them, so its settings can't be this device's.
var ErrOtherPlatform = msg.LibraryOtherPlatform.Err()

// CanReuse reports whether ReuseDevice may take over the settings of a device
// that registered platform: one on this device's platform, or one whose
// platform is unknown (its record was written before devices registered it, or
// it has none). An earlier install of this device runs where this one does.
func (c *Core) CanReuse(platform string) bool {
	return platform == "" || platform == runtime.GOOS
}

// RegisterDevice writes this device's record in the library (its name and
// platform), when it doesn't say so already; it reports whether it changed.
// It runs with every library sync, and after the name changes.
func (c *Core) RegisterDevice() bool {
	s := c.Settings.Get()
	changed, err := c.Library.RegisterDevice(s.DeviceID, s.DeviceName, runtime.GOOS, time.Now().UTC())
	if err != nil {
		log.Printf("register device: %v", err)
	}
	return changed
}

// ForgetDevice removes another device's settings from the library, on every
// device (library.Store.ForgetDevice). Its cloud saves and backups stay.
func (c *Core) ForgetDevice(id string) error {
	if id == "" || id == c.DeviceID() {
		return ErrThisDevice
	}
	if !c.Library.HasDevice(id) {
		return library.ErrUnknownDevice
	}
	return c.Library.ForgetDevice(id, time.Now().UTC())
}

// ReuseDevice makes this device take over the settings of device id, which
// the library knows from before (typically this device before the app was
// reinstalled or its data cleared, which gave it a new id): they move to this
// device's id (the newer kept where both have some), and id is forgotten.
// This device keeps its own id, which on Android is derived from the system's
// identifier of the device, so the next clean install finds them again.
// Refused for a device on another platform (CanReuse) and while a play
// session hasn't finished.
func (c *Core) ReuseDevice(id string) error {
	own := c.DeviceID()
	if id == "" || id == own {
		return ErrThisDevice
	}
	if !c.Library.HasDevice(id) {
		return library.ErrUnknownDevice
	}
	if !c.CanReuse(c.Library.DevicePlatform(id)) {
		return ErrOtherPlatform
	}
	if c.anySession() {
		return ErrSessionsOpen
	}
	return c.Library.MoveDevice(id, own, time.Now().UTC())
}

// InUse reports whether a game is being played or synced on this device, by
// this or another Carryover process (a "run" wrapper holds its game's local
// lock), or a session started with StartSession is open: the program must not
// be replaced then.
func (c *Core) InUse() bool {
	entries, err := os.ReadDir(c.Dirs.StateDir())
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if key, ok := strings.CutSuffix(e.Name(), sessionExt); ok && c.SessionOpen(key) {
			return true
		}
		if key, ok := strings.CutSuffix(e.Name(), localLockExt); ok {
			// Taking the lock is the test: a dead process's lock is taken over.
			lock, err := syncer.AcquireLocalLock(c.Dirs.StateDir(), key)
			if err != nil {
				return true
			}
			lock.Release()
		}
	}
	return false
}

// localLockExt ends the file name of a game's local lock (syncer.AcquireLocalLock).
const localLockExt = ".lock"

// anySession reports whether a session marker exists: a game is being played
// on this device, or its session hasn't finished uploading.
func (c *Core) anySession() bool {
	entries, err := os.ReadDir(c.Dirs.StateDir())
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), sessionExt) {
			return true
		}
	}
	return false
}
