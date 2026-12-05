//go:build windows || darwin

package kit

import "github.com/egoist/mygo"

// MarkSteamGame marks w as a window of a Steam app for gamescope, which runs
// only on Linux: elsewhere it does nothing.
func MarkSteamGame(*mygo.Window, uint32) error { return nil }
