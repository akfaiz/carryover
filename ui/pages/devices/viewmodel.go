// Package devices is the Devices page: this device's name and ID, and the
// other devices the library holds settings of, which can be forgotten or taken
// back as an earlier install of this one.
//
// ViewModel holds the devices and runs the commands, and is tested without the
// toolkit; Page draws it.
package devices

import (
	"strings"

	"github.com/akfaiz/carryover/internal/app/appdir"
	"github.com/akfaiz/carryover/services"
)

// Runner does work off the UI thread and then calls done on it.
type Runner func(work func() error, done func(error))

// Deps is everything the ViewModel talks to.
type Deps struct {
	// Devices lists this device first, then the others (services.SyncService.Devices).
	Devices func() []services.DeviceView
	// Settings and Save read and write the settings, which hold this device's name.
	Settings func() appdir.Settings
	Save     func(appdir.Settings) (appdir.Settings, error)
	// Forget and Reuse forget another device, or take its settings over.
	Forget, Reuse func(id string) error
	Run           Runner
	// Changed is called, on the UI thread, when the page should be drawn again.
	Changed func()
	// Refresh tells the rest of the app the settings or the library changed.
	Refresh func()
	// Saved is called after the name was saved: the page shows its "Saved" note.
	Saved func()
	// Error shows an error to the user.
	Error func(error)
}

// ViewModel is the Devices page's state and commands.
type ViewModel struct {
	d Deps

	this   services.DeviceView
	others []services.DeviceView
	loaded bool
	// busy: forgetting or taking over a device.
	busy bool
	// Names are saved one at a time: a change made while one is saved is saved
	// right after it, from what the field shows then.
	saving, again bool
}

// NewViewModel returns a view model working through d.
func NewViewModel(d Deps) *ViewModel { return &ViewModel{d: d} }

// Loaded reports whether the devices have been read once.
func (vm *ViewModel) Loaded() bool { return vm.loaded }

// This is this device.
func (vm *ViewModel) This() services.DeviceView { return vm.this }

// Others are the other devices, an earlier install of this one first.
func (vm *ViewModel) Others() []services.DeviceView { return vm.others }

// Busy reports whether a device is being forgotten or taken over.
func (vm *ViewModel) Busy() bool { return vm.busy }

// Reload reads the devices again.
func (vm *ViewModel) Reload() {
	var devs []services.DeviceView
	vm.d.Run(func() error { devs = vm.d.Devices(); return nil }, func(error) {
		vm.loaded = true
		vm.this, vm.others = services.DeviceView{}, nil
		for _, d := range devs {
			if d.This {
				vm.this = d
			} else {
				vm.others = append(vm.others, d)
			}
		}
		vm.d.Changed()
	})
}

// SaveName saves the name read() returns as this device's name, now or right
// after the save that is running. A blank name, or the one stored, saves nothing.
func (vm *ViewModel) SaveName(read func() string) {
	if vm.saving {
		vm.again = true
		return
	}
	name := strings.TrimSpace(read())
	if name == "" || name == vm.this.Name {
		return
	}
	vm.saving = true
	var saved appdir.Settings
	vm.d.Run(func() error {
		// Read afresh: only the name changes here.
		st := vm.d.Settings()
		st.DeviceName = name
		var err error
		saved, err = vm.d.Save(st)
		return err
	}, func(err error) {
		vm.saving = false
		if err != nil {
			vm.d.Error(err)
			return
		}
		vm.this.Name = saved.DeviceName
		vm.d.Refresh()
		vm.d.Saved()
		vm.Reload() // another device may have this name, or no longer
		if vm.again {
			vm.again = false
			vm.SaveName(read)
		}
	})
}

// Forget forgets another device; done is called once it is.
func (vm *ViewModel) Forget(id string, done func()) {
	vm.change(func() error { return vm.d.Forget(id) }, done)
}

// Reuse makes this device take over the settings of device id (its ID may
// change); done is called once it has.
func (vm *ViewModel) Reuse(id string, done func()) {
	vm.change(func() error { return vm.d.Reuse(id) }, done)
}

func (vm *ViewModel) change(run func() error, done func()) {
	if vm.busy {
		return
	}
	vm.busy = true
	vm.d.Changed()
	vm.d.Run(run, func(err error) {
		vm.busy = false
		if err != nil {
			vm.d.Error(err)
			vm.d.Changed()
			return
		}
		done()
		vm.d.Refresh()
		vm.Reload()
	})
}
