package shell

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/akfaiz/carryover/services"
	"github.com/akfaiz/carryover/ui/env"
	"github.com/akfaiz/carryover/ui/store"
)

// What the shell's own tests reach into; they are in shell_test because the
// harness they use imports shell.

func (u *Shell) UpdateOutcome(out services.UpdateOutcome) { u.updateOutcome(out) }
func (u *Shell) StoreChanged(t store.Topic)               { u.onStore(t) }
func (u *Shell) CloseRequested(e *mygo.CloseEvent)        { u.onClose(e) }
func (u *Shell) AskClose()                                { u.askClose() }
func (u *Shell) Closing() bool                            { return u.closing }
func (u *Shell) OpenKeyboard()                            { u.openKeyboard() }

// WrapperViewFunc is the wrapper window's content, showing page.
func (u *Shell) WrapperViewFunc(page env.Page) func(*ui.Context) {
	u.wrapper, u.page = true, page
	return u.wrapperView
}
