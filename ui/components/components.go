// Package components holds widgets and dialogs that know about the app (help
// text, confirm dialogs, status badges, the save-sides chooser). This is the
// MyGo build: each function draws into the Context it is given, and keeps the
// same shape throughout, so a page reads the same everywhere.
package components

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/akfaiz/carryover/internal/cloudsync/syncer"
	"github.com/akfaiz/carryover/services"
	"github.com/akfaiz/carryover/ui/env"
	"github.com/akfaiz/carryover/ui/i18n"
	"github.com/akfaiz/carryover/ui/kit"
)

// StatusBadge is the sync state badge of a game.
func StatusBadge(c *ui.Context, g services.GameView) ui.Element {
	text, kind := StatusOf(g)
	return kit.Badge(c, text, kind)
}

// Help is a short explanation with a small "More" button under it that
// unfolds the rest. Whether it is unfolded is remembered for the session (by
// its summary), so a page that is built again doesn't fold it.
func Help(c *ui.Context, u env.Env, summary string, details ...string) ui.Element {
	open := u.HelpOpen()
	// No gap on the column: the details take no room while folded, so each part
	// brings the space above it.
	return ui.Column(c).Children(func() {
		kit.Muted(c, summary)
		if len(details) == 0 {
			return
		}
		kit.Reveal(c, "help-details", open[summary], func() {
			ui.Column(c).Gap(kit.S1).Padding(kit.S1, 0, 0, 0).Children(func() {
				for _, d := range details {
					kit.Muted(c, d)
				}
			})
		})
		label, icon := i18n.L("More"), kit.IconChevronDown
		if open[summary] {
			label, icon = i18n.L("Less"), kit.IconChevronUp
		}
		kit.Btn(c, u.Navigator(), [2]any{"help", summary}, kit.BtnGhost, icon, label,
			func() { open[summary] = !open[summary] }, kit.BtnSmall()).AlignSelf(ui.Start).Margin(kit.S1, 0, 0, -kit.S2)
	})
}

// ConfirmDanger asks before something is deleted, in a dialog: the message, an
// optional checkbox to delete more, Cancel and a red action button.
func ConfirmDanger(u env.Env, o ConfirmOpts) {
	action := o.Action
	if action == "" {
		action = i18n.L("Delete")
	}
	u.Confirm(kit.ConfirmOptions{
		Title: o.Title, Body: o.Message, Cancel: i18n.L("Cancel"), OK: action, Danger: true,
		Check: o.Check, Checked: o.Checked, KeptHint: o.KeptHint, OnConfirm: o.OnConfirm, Warning: o.Warning,
	}, nil)
}

// ConfirmDiscard asks whether to leave a form with unsaved changes.
func ConfirmDiscard(u env.Env, leave func()) {
	u.Confirm(kit.ConfirmOptions{
		Title: i18n.L("Discard changes?"), Body: i18n.L("Your changes on this page haven't been saved."),
		Cancel: i18n.L("Keep editing"), OK: i18n.L("Discard changes"), Danger: true,
	}, leave)
}

// RemoveButton is a "Remove" button tinted red, so it doesn't read like the
// button next to it. key tells it from the others on the page.
func RemoveButton(c *ui.Context, u env.Env, key any, onRemove func()) ui.Element {
	return kit.Btn(c, u.Navigator(), [2]any{"remove", key}, kit.BtnDanger, kit.IconTrash, i18n.L("Remove"), onRemove)
}

// CopyField is a read-only text with a Copy button that tells it copied.
func CopyField(c *ui.Context, u env.Env, text string) ui.Element {
	return ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		kit.Mono(c, text).Grow(1)
		kit.Btn(c, u.Navigator(), [2]any{"copy", text}, kit.BtnSecondary, nil, i18n.L("Copy"), func() {
			mygo.Clipboard.WriteText(text)
			u.Toast(i18n.L("Copied"), kit.ToastOK)
		})
	})
}

// DeletesCloud reports whether keeping this device's saves would delete the
// cloud's: there are none here, but there are in the cloud.
func DeletesCloud(local, remote syncer.Summary) bool { return local.Files == 0 && remote.Files > 0 }

// NoSavesHere explains a conflict that DeletesCloud.
func NoSavesHere() string {
	return i18n.L("There are no saves on this device any more, but the cloud still has them. If the save folder is missing or its path changed, keep the cloud saves to restore them. If you delete the cloud saves, your other devices also delete theirs the next time they sync. A backup of the cloud saves is kept.")
}

// SaveSides shows this device's saves and the cloud's side by side, the newer
// one marked. With onKeep, each side has a button that keeps it: onKeep gets
// "local" or "cloud". Used wherever a conflict is settled, so it reads the
// same in the play dialog and on the game page. The buttons register with nav
// (the gamepad), under keys prefixed with scope. Keeping a side with no files
// empties the other one, so its button says that instead.
func SaveSides(c *ui.Context, nav *kit.Navigator, scope string, local, remote syncer.Summary, hasRemote bool, onKeep func(side string)) ui.Element {
	newer := ""
	if hasRemote {
		if local.Newest.After(remote.Newest) {
			newer = "local"
		} else if remote.Newest.After(local.Newest) {
			newer = "cloud"
		}
	}
	side := func(key, label, keepLabel string, s syncer.Summary, has bool) {
		kit.SubCard(c, func() {
			ui.Row(c).Gap(kit.S2).AlignItems(ui.Center).Children(func() {
				ui.Text(c, label).FontWeight(600)
				if newer == key {
					kit.Badge(c, i18n.L("Newer"), kit.BadgeOK)
				}
			})
			if s.DeviceName != "" && key == "cloud" {
				kit.Muted(c, i18n.L("from {{.Device}}", map[string]any{"Device": s.DeviceName}))
			}
			text := i18n.L("no Carryover saves for this game yet")
			if has {
				text = i18n.N("{{.Count}} file · {{.Size}}\nLast modified {{.Date}}", s.Files,
					map[string]any{"Count": s.Files, "Size": kit.FormatBytes(s.Bytes), "Date": FmtDate(s.Newest)})
			}
			ui.Text(c, text).Wrap()
			// Only the cloud's compressed saves take another size than their files.
			if has && key == "cloud" && s.StoredBytes > 0 && s.StoredBytes != s.Bytes {
				kit.Muted(c, i18n.L("{{.Size}} in the cloud (compressed)", map[string]any{"Size": kit.FormatBytes(s.StoredBytes)}))
			}
			if onKeep != nil {
				kind := kit.BtnPrimary
				if key == "local" && DeletesCloud(local, remote) {
					kind, keepLabel = kit.BtnDanger, i18n.L("Delete the cloud saves")
				}
				ui.Spacer(c) // the two buttons line up, whatever is above them
				kit.Btn(c, nav, [3]any{"keep", scope, key}, kind, nil, keepLabel, func() { onKeep(key) }, kit.BtnDisabled(!has))
			}
		}).Grow(1)
	}
	return ui.Row(c).Gap(kit.S3).AlignItems(ui.Stretch).Children(func() {
		side("local", i18n.L("This device"), i18n.L("Keep this device's saves"), local, true)
		side("cloud", i18n.L("Cloud"), i18n.L("Keep cloud saves"), remote, hasRemote)
	})
}
