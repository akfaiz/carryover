package devices

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/internal/app/appdir"
	"github.com/akfaiz/carryover/services"
)

// harness runs work at once and finishes it when the test says so.
type harness struct {
	vm      *ViewModel
	stored  appdir.Settings
	devs    []services.DeviceView
	saved   []appdir.Settings
	saveErr error
	pending []func()
	forgot  []string
	reused  []string
	refresh int
	notes   int
	errs    []error
	name    string // what the field shows
}

func newHarness() *harness {
	h := &harness{stored: appdir.Settings{DeviceID: "me", DeviceName: "Deck", Theme: "dark"}}
	h.devs = []services.DeviceView{
		{ID: "me", Name: "Deck", This: true},
		{ID: "old", Name: "Deck", SameName: true},
		{ID: "pc", Name: "PC"},
	}
	h.vm = NewViewModel(Deps{
		Devices:  func() []services.DeviceView { return h.devs },
		Settings: func() appdir.Settings { return h.stored },
		Save: func(s appdir.Settings) (appdir.Settings, error) {
			h.saved = append(h.saved, s)
			if h.saveErr != nil {
				return appdir.Settings{}, h.saveErr
			}
			h.stored = s
			h.devs[0].Name = s.DeviceName
			return s, nil
		},
		Forget: func(id string) error { h.forgot = append(h.forgot, id); return nil },
		Reuse:  func(id string) error { h.reused = append(h.reused, id); return nil },
		Run: func(work func() error, done func(error)) {
			err := work()
			h.pending = append(h.pending, func() { done(err) })
		},
		Changed: func() {},
		Refresh: func() { h.refresh++ },
		Saved:   func() { h.notes++ },
		Error:   func(err error) { h.errs = append(h.errs, err) },
	})
	h.vm.Reload()
	h.finishAll()
	return h
}

func (h *harness) read() string { return h.name }

func (h *harness) finish() {
	f := h.pending[0]
	h.pending = h.pending[1:]
	f()
}

func (h *harness) finishAll() {
	for len(h.pending) > 0 {
		h.finish()
	}
}

func TestReloadSplitsThisDeviceFromTheOthers(t *testing.T) {
	h := newHarness()
	require.True(t, h.vm.Loaded())
	assert.Equal(t, "me", h.vm.This().ID)
	assert.Equal(t, "Deck", h.vm.This().Name)
	require.Len(t, h.vm.Others(), 2)
	assert.Equal(t, "old", h.vm.Others()[0].ID)
}

// Only the name changes: the other settings are read afresh, not overwritten.
func TestSaveNameKeepsTheOtherSettings(t *testing.T) {
	h := newHarness()
	h.name = "  Laptop "
	h.vm.SaveName(h.read)
	require.Len(t, h.saved, 1)
	assert.Equal(t, "Laptop", h.saved[0].DeviceName, "trimmed")
	assert.Equal(t, "dark", h.saved[0].Theme)
	assert.Zero(t, h.notes, "not saved until the save finishes")

	h.finishAll()
	assert.Equal(t, "Laptop", h.vm.This().Name)
	assert.Equal(t, 1, h.notes)
	assert.Equal(t, 1, h.refresh, "the sidebar shows the name")
}

func TestSaveNameSavesNothingBlankOrUnchanged(t *testing.T) {
	h := newHarness()
	for _, name := range []string{"", "   ", "Deck", " Deck "} {
		h.name = name
		h.vm.SaveName(h.read)
	}
	assert.Empty(t, h.saved)
	assert.Empty(t, h.pending)
}

// Typing goes on while a save runs: the change is saved right after it, from
// what the field shows then, and not once per keystroke.
func TestANameTypedDuringASaveIsSavedAfterIt(t *testing.T) {
	h := newHarness()
	h.name = "A"
	h.vm.SaveName(h.read)
	h.name = "AB"
	h.vm.SaveName(h.read)
	h.name = "ABC"
	h.vm.SaveName(h.read)
	assert.Len(t, h.saved, 1, "one save at a time")

	h.finishAll()
	require.Len(t, h.saved, 2)
	assert.Equal(t, "ABC", h.saved[1].DeviceName)
	assert.Equal(t, "ABC", h.vm.This().Name)
}

func TestAFailedNameSaveShowsTheError(t *testing.T) {
	h := newHarness()
	h.saveErr = errors.New("disk full")
	h.name = "Laptop"
	h.vm.SaveName(h.read)
	h.finishAll()
	assert.Equal(t, []error{h.saveErr}, h.errs)
	assert.Equal(t, "Deck", h.vm.This().Name)
	assert.Zero(t, h.notes)

	h.saveErr = nil
	h.vm.SaveName(h.read)
	assert.Len(t, h.saved, 2, "not stuck: the next change saves")
}

func TestForgetAndReuseReadTheDevicesAgain(t *testing.T) {
	h := newHarness()
	done := 0
	h.vm.Forget("pc", func() { done++ })
	assert.True(t, h.vm.Busy())
	h.vm.Reuse("old", func() { done++ })
	assert.Empty(t, h.reused, "one change at a time")

	h.devs = h.devs[:2]
	h.finishAll()
	assert.False(t, h.vm.Busy())
	assert.Equal(t, []string{"pc"}, h.forgot)
	assert.Equal(t, 1, done)
	assert.Equal(t, 1, h.refresh)
	require.Len(t, h.vm.Others(), 1, "read again")

	h.vm.Reuse("old", func() { done++ })
	h.finishAll()
	assert.Equal(t, []string{"old"}, h.reused)
	assert.Equal(t, 2, done)
}
