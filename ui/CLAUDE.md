# Desktop GUI

Paths in backticks are relative to the repository root. For the overall design, read "Desktop GUI" in
`docs/architecture.md` before adding a page.

## Translations

UI text goes through `ui/i18n`, which has its own go-i18n localizer and no toolkit import.

- Write `i18n.L("English text")`. A template looks like `i18n.L("Hi {{.Name}}", map[string]any{...})`. Counts use
  `i18n.N`.
- Add the same key to `ui/i18n/translations/en.json`. `TestTranslationCatalog` scans every Go file under `ui/` and
  fails otherwise.
- `i18n.N` keys need `one` and `other` forms in `en.json`. Each other catalog needs the forms its language uses:
  Spanish and Portuguese add `many` (`TestPluralsCoverEachLanguagesForms`).
- A language code is lower case (`pt-br`), as the settings save it.
- To add a language, copy `en.json` to `<lang>.json` and list it in `i18n.Options` (`ui/i18n/i18n.go`).
  `TestLanguageCatalogsMatchEnglish` checks keys and placeholders.
- The Language setting applies at startup (`i18n.Load` runs `i18n.Init` once per process).
- Never call `i18n.L` at package level, because catalogs load in `start`. Use functions, not maps or consts.

## Threading and drawing

- MyGo state is used on the UI goroutine only (the main one).
- Work that starts elsewhere (a goroutine, a `Bus` callback) hops back with `kit.OnUI`, which also asks every window
  for a new frame.
- Use `kit.Async` or `kit.Async0` for service calls that do I/O, so the UI never blocks.
- MyGo draws the window every frame from Go code (immediate mode). A page is `View(c *ui.Context)`. It reads its
  ViewModel and keeps `ui.Handle`s and scroll positions.
- Two elements under one parent must not share a key (`c.Key(...)`). Create each element once, even when its style
  depends on state.

## Controller and keyboard

A gamepad works everywhere through one `kit.Navigator` per window.

### How the pad is read

- `ui/shell/gamepad.go` sets the Navigator's hooks.
- `kit.MygoPad` reads the first pad through MyGo's gamepad package (XInput, evdev, GameController). It does this
  only in Game Mode or when Steam started Carryover (`padWanted`). When started by hand, Steam's Desktop Layout
  already turns the controller into mouse and keys, and reading it too would double every press.

### Making controls reachable

- MyGo cannot list a window's focusable controls or click one from code. So every control the D-pad should reach is
  registered while it is built: `nav.Item(handle, element, action)`. `nav.Handle(key)` keeps handles for controls
  drawn in loops.
- The D-pad picks the next control by the boxes of the last frame (`kit/spatialpick.go`).

### Buttons

| Button | Does |
| --- | --- |
| D-pad | Moves focus |
| A | Runs the item's action (the first A with nothing focused only picks a start) |
| B | Runs the open dialog's back, or the page's |
| LB / RB | Switch sections |
| X | Search |
| Y | Sync |
| View | Toggles full screen |
| Right stick | Scrolls the page's `Scroll()` |

### Dialogs and inputs

- Dialogs are `kit.Dialog`s on `env.Dialogs()` (or `kit.Confirm`). Each is a scope of the Navigator that starts on
  its `kit.FocusSafe` control.
- A native `Select` or text field can't be opened with A, so use:
  - `kit.SelectOf`: a drawn field with a `ui.PopoverBase` list below it, one look for mouse, keys and pad. The list
    is a Navigator overlay that starts on the current choice; A picks and B closes. A list the mouse opens (a
    `kit.MenuButton`'s too) starts with nothing focused, so only the row under the pointer is lit.
  - `kit.TextField`: A opens Steam's keyboard.
- MyGo rings only keyboard focus, so the Navigator draws the pad's ring itself (a spread shadow).
- Never make the default-focused button one that overwrites saves (`kit.FocusSafe`).

## MyGo pitfalls

- In `ui.Tester`, an element's `Click` fails when the element is outside the window. Make the test window tall:
  `h.Tester.SetSize(w, h)`.
- `ui.Tester` finds text by what it shows, not by an input's value. Focus a field through `nav.Handle(key).Focus()`
  and `Type`.
- `Handle.Bounds` is of the committed frame, so the Navigator acts on the previous frame's layout.

## Look and feel

Pages share one look from `ui/kit` (see "Look and feel" in `docs/architecture.md`). Use these building blocks:

| For | Use |
| --- | --- |
| Buttons | `kit.Btn`, `kit.IconBtn` (they register with the Navigator); `kit.BtnLarge()` for the page's main action |
| Finding a button for the default focus | a page's `DefaultFocus` calls `kit.BtnHandle(nav, key)` |
| Text inputs | `kit.Field`, `kit.TextArea`, `kit.SearchField` |
| Switches | `kit.Toggle` (in settings: `kit.ToggleRow`) |
| Page content | `kit.Page` |
| Rows | `kit.ListRow` |
| Dialog buttons | `kit.Footer` |
| Sizes | the `kit.Text*`, `kit.S*` and `kit.Radius*` tokens |
| Icons | `kit.Icon*` |
| Warnings and errors | `kit.Callout` |
| Empty pages and lists | `kit.EmptyState` |
| Long explanations | fold into `components.Help` |
| Secondary actions | a "⋯" `kit.MenuButton`, which drops them down as a menu |

Never use `ui.Button`, `ui.PrimaryButton`, `ui.Checkbox`, `ui.TextInput`, `ui.TextArea`, a literal `FontSize` or a
glyph such as ＋ or 🗑 in a page. `TestPagesUseTheKitStyle` checks this.

Split a long page view by topic into files of its package, as `pages/game` and `pages/editor` do.

### Motion

See "Motion" in `docs/architecture.md` and `ui/kit/motion.go`.

- A `Draw` asks about the pointer only through `kit.Hovered` or `kit.HoverColor`. An exiting copy runs old `Draw`s,
  where `el.Hovered()` panics.
- Anything with an `Enter` or `Exit`, and its parent, is keyed.
- A list whose rows come and go uses a `kit.Reflow`.
- Looping or counting-down motion paints from `Draw`, rather than animating a value the view reads.

## Page structure and imports

`ui/` is split by role. In short:

- A page is a ViewModel (state and rules, no widgets, tested without the toolkit) plus a view
  (`View(c *ui.Context)`).
- A page sees the app only through `env.Env`. Its backend holds only `envcore.Services`.
- `ui/pages/library` is the reference page.
- `components` holds widgets and dialogs that know the app. `flows` holds the multi-step actions built on them (add
  a game, Steam import, SteamGridDB key, open in Steam).

**Import order**, each package importing only those to its left:

`kit`, `i18n`, `textutil` ← `store` ← `envcore` ← `env` ← `components` ← `flows`, `prompts` ← `pages/*` ← `shell` ←
`ui` (the root, the composition root)

### Rules

- Under `ui/` only `shell` and the root import `internal/core`. Everything else reaches `internal/` through
  `services` (`services/aliases.go` re-exports the types it needs).
- Pages never import `shell` or each other. They move with `env.Navigate`.
- `depguard` in `.golangci.yml` enforces this, and keeps a `viewmodel.go` free of `github.com/egoist/mygo` and
  `i18n`.
- A ViewModel never holds translated text. The view calls `i18n.L`.
- ViewModels, backends, `store`, `envcore`, `i18n` and `textutil` must not reach any GUI toolkit, even
  transitively (`TestToolkitFree` in `ui/envcore`, depguard `toolkit-free`). Put plain helpers in `ui/textutil`, not
  `kit` or `components`.
- Page contracts (`env.Page`, `Stateful`, `Guarded`, ...) have exported methods because the shell calls them from
  another package.

### Page tests

- They use `ui/internal/uitest`, which never imports pages.
- A page's own view tests live in its package, in an external `_test` package. They use a shell that shows only that
  page and a stand-in for every other route.
- The root `ui` package keeps only the whole-app tests, those that need several real pages at once (navigation
  history, the sidebar, gamepad reach, sync across pages).
