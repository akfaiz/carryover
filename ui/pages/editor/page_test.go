package editor

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/services"
	"github.com/akfaiz/carryover/ui/env"
	"github.com/akfaiz/carryover/ui/internal/uitest"
	"github.com/akfaiz/carryover/ui/kit"
	"github.com/akfaiz/carryover/ui/shell"
)

// lookupBackend answers the lookups a page makes while it is being filled in; the
// rest is the real services'.
type lookupBackend struct {
	Backend

	heroic, lutris, bottles string // the launcher's name for any exe, "" if unknown
	guess, romGuess         string
	suggest                 services.SuggestResult
	suggestErr              error
	emuSuggest              services.EmuSuggestResult
	emuSuggestErr           error
	steam                   []services.StoreMatch
	steamErr                error
	steamLib                []services.SteamLibraryGame
	lutrisLib               []services.LutrisLibraryGame
	heroicLib               []services.HeroicLibraryGame
	bottlesLib              []services.BottlesLibraryGame

	games    []services.ArtGame
	gamesErr error
	grids    []services.ArtGrid
	gridsErr error
}

func (f *lookupBackend) HeroicGame(string) (string, bool)   { return f.heroic, f.heroic != "" }
func (f *lookupBackend) LutrisGame(string) (string, bool)   { return f.lutris, f.lutris != "" }
func (f *lookupBackend) BottlesGame(string) (string, bool)  { return f.bottles, f.bottles != "" }
func (f *lookupBackend) GuessName(string) string            { return f.guess }
func (f *lookupBackend) GuessRomName(string, string) string { return f.romGuess }
func (f *lookupBackend) SuggestSaves(services.SuggestInput) (services.SuggestResult, error) {
	return f.suggest, f.suggestErr
}

func (f *lookupBackend) SuggestEmuSaves(string, services.EmuSuggestInput) (services.EmuSuggestResult, error) {
	return f.emuSuggest, f.emuSuggestErr
}
func (f *lookupBackend) SearchSteam(string) ([]services.StoreMatch, error) {
	return f.steam, f.steamErr
}
func (f *lookupBackend) SteamLibrary() []services.SteamLibraryGame     { return f.steamLib }
func (f *lookupBackend) LutrisLibrary() []services.LutrisLibraryGame   { return f.lutrisLib }
func (f *lookupBackend) HeroicLibrary() []services.HeroicLibraryGame   { return f.heroicLib }
func (f *lookupBackend) BottlesLibrary() []services.BottlesLibraryGame { return f.bottlesLib }
func (f *lookupBackend) SearchGridGames(string) ([]services.ArtGame, error) {
	return f.games, f.gamesErr
}

func (f *lookupBackend) GridArt(services.ArtKind, int, string) ([]services.ArtGrid, error) {
	return f.grids, f.gridsErr
}

// fakePage shows a new-game editor whose lookups go to the returned fake.
func fakePage(t *testing.T) (*uitest.Harness, *Page, *lookupBackend) {
	t.Helper()
	var page *Page
	h := uitest.New(t, shell.Config{
		Page: func(e env.Env, route string) env.Page {
			if route != "/new" {
				return nil
			}
			page = New(e, "", "")
			return page
		},
		AddGame:      func(env.Env) {},
		SyncProblems: func(env.Env, int, []services.SyncResult) {},
	})
	h.Tester.SetSize(1000, 2600)
	h.Open("/new")
	require.NotNil(t, page)
	f := &lookupBackend{Backend: page.vm.be}
	page.vm.be = f
	return h, page, f
}

func TestDetectLaunchers(t *testing.T) {
	cases := []struct {
		name   string
		set    func(*lookupBackend)
		detect func(*Page, string)
		want   services.LaunchMode
		toast  string
	}{
		{"heroic", func(f *lookupBackend) { f.heroic = "Hades" }, (*Page).detectHeroic, services.LaunchHeroic, "Hades is installed by Heroic — it will be started through Heroic."},
		{"lutris", func(f *lookupBackend) { f.lutris = "Hades" }, (*Page).detectLutris, services.LaunchLutris, "Hades is installed by Lutris — it will be started through Lutris."},
		{"bottles", func(f *lookupBackend) { f.bottles = "Hades" }, (*Page).detectBottles, services.LaunchBottles, "Hades is in Bottles — it will be started through Bottles."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, p, f := fakePage(t)
			p.vm.dev.Exe = "/games/hades"

			tc.detect(p, "/games/hades") // unknown to the launcher
			h.Settle()
			assert.Equal(t, services.LaunchDirect, p.vm.dev.LaunchMode)

			tc.set(f)
			tc.detect(p, "/games/other") // no longer the exe set
			h.Settle()
			assert.Equal(t, services.LaunchDirect, p.vm.dev.LaunchMode)

			tc.detect(p, "/games/hades")
			h.Settle()
			assert.Equal(t, tc.want, p.vm.dev.LaunchMode)
			assert.Contains(t, h.Texts(), tc.toast)

			tc.detect(p, "/games/hades") // already through a launcher
			h.Settle()
			assert.Equal(t, tc.want, p.vm.dev.LaunchMode)
		})
	}
}

func TestLaunchHintPerMode(t *testing.T) {
	h, p, _ := fakePage(t)
	for mode, hint := range map[services.LaunchMode]string{
		services.LaunchHeroic:    "Heroic starts the game",
		services.LaunchLutris:    "Lutris starts the game",
		services.LaunchBottles:   "Bottles starts the game",
		services.LaunchSteamWrap: "Steam starts the game",
		services.LaunchDirect:    "Carryover runs the executable",
	} {
		p.vm.dev.LaunchMode = mode
		h.Settle()
		assert.True(t, hasText(h, hint), "%s", mode)
		assert.Equal(t, !otherLauncher(mode), hasText(h, "Arguments"), "%s", mode)
	}
}

// hasText reports whether some text on screen starts with prefix.
func hasText(h *uitest.Harness, prefix string) bool {
	for _, s := range h.Texts() {
		if len(s) >= len(prefix) && s[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}

func TestSteamSearchResults(t *testing.T) {
	h, p, f := fakePage(t)
	p.vm.name = "x"
	p.searchSteam() // too short to search
	assert.False(t, p.vm.searching)

	p.vm.name = "Hades"
	f.steamErr = errors.New("no network")
	p.searchSteam()
	h.Settle()
	assert.Contains(t, h.Texts(), "Steam search failed: no network")
	assert.False(t, p.vm.showResults)

	f.steamErr = nil
	p.searchSteam()
	h.Settle()
	assert.Contains(t, h.Texts(), "No match on Steam. You can still add the game.")
	h.Click("Close")
	assert.False(t, p.vm.showResults)

	f.steam = []services.StoreMatch{{Name: "Hades II", AppID: "1145350"}}
	p.searchSteam()
	h.Settle()
	h.Click("Hades II")
	assert.Equal(t, "Hades II", p.vm.name)
	assert.Equal(t, "1145350", p.vm.storeAppID)
	assert.Contains(t, h.Texts(), "Steam app 1145350")
	h.Click("Unlink")
	assert.Empty(t, p.vm.storeAppID)
}

func TestSuggestionList(t *testing.T) {
	h, p, f := fakePage(t)
	p.suggestSaves(false) // nothing to look up yet
	assert.False(t, p.vm.suggesting)
	p.vm.name = "Hades"

	f.suggestErr = errors.New("broken index")
	p.suggestSaves(false)
	h.Settle()
	assert.Contains(t, h.Texts(), "Save suggestions: broken index")

	f.suggestErr = nil
	p.suggestSaves(false)
	h.Settle()
	assert.True(t, hasText(h, "No known save locations for “Hades”."))

	f.suggest = services.SuggestResult{Matched: "Hades"}
	p.suggestSaves(false)
	h.Settle()
	assert.Contains(t, h.Texts(), "None that apply to this device.")

	var found, folder, missing services.SaveSuggestion
	found.Path, found.Files, found.Include, found.Kind = "{home}/found", 2, []string{"*.sav", "sub/**"}, "proton"
	found.Prefix = "Heroic: Hades"
	folder.Path, folder.Exists, folder.Kind = "{home}/folder", true, "steamcloud"
	missing.Path, missing.MSStore = "{home}/missing", true
	f.suggest.Suggestions = []services.SaveSuggestion{found, folder, missing}
	p.suggestSaves(false)
	h.Settle()
	for _, s := range []string{"{home}/found · *.sav", "Heroic: Hades", "Folder exists, no saves", "Not on this device", "Microsoft Store version"} {
		assert.Contains(t, h.Texts(), s)
	}

	h.Click("Use") // the first suggestion, into the empty location
	assert.Equal(t, "{home}/found", p.vm.slots[0].path)
	h.Click("Hide")
	assert.Nil(t, p.vm.suggest)
}

func TestPrefillFromLaunchers(t *testing.T) {
	h, p, f := fakePage(t)
	var s services.SteamLibraryGame
	s.AppID, s.Name = "1", "From Steam"
	var l services.LutrisLibraryGame
	l.ConfigID, l.Name = "cfg", "From Lutris"
	var he services.HeroicLibraryGame
	he.Runner, he.AppName, he.Name = "gog", "app", "From Heroic"
	var b services.BottlesLibraryGame
	b.Bottle, b.ProgramID, b.Name = "bottle", "prog", "From Bottles"
	f.steamLib = []services.SteamLibraryGame{s}
	f.lutrisLib = []services.LutrisLibraryGame{l}
	f.heroicLib = []services.HeroicLibraryGame{he}
	f.bottlesLib = []services.BottlesLibraryGame{b}

	for want, prefill := range map[string]func(){
		"From Steam":   func() { p.prefillFromSteam("1") },
		"From Lutris":  func() { p.prefillFromLutris("cfg") },
		"From Heroic":  func() { p.prefillFromHeroic("gog", "app") },
		"From Bottles": func() { p.prefillFromBottles("bottle", "prog") },
	} {
		p.vm.name = ""
		prefill()
		h.Settle()
		assert.Equal(t, want, p.vm.name)
	}
}

func TestPrefillingConstructors(t *testing.T) {
	var built env.Page
	var build func(env.Env) env.Page
	h := uitest.New(t, shell.Config{
		Page: func(e env.Env, route string) env.Page {
			if route != "/new" {
				return nil
			}
			built = build(e)
			return built
		},
		AddGame:      func(env.Env) {},
		SyncProblems: func(env.Env, int, []services.SyncResult) {},
	})
	for _, tc := range []struct {
		build func(env.Env) env.Page
		check func(*Page)
	}{
		{func(e env.Env) env.Page { return NewFromLutris(e, "cfg") }, func(p *Page) { assert.Equal(t, "cfg", p.vm.lutrisID) }},
		{func(e env.Env) env.Page { return NewFromHeroic(e, "gog", "app") }, func(p *Page) { assert.Equal(t, [2]string{"gog", "app"}, p.vm.heroicGame) }},
		{func(e env.Env) env.Page { return NewFromBottles(e, "b", "p") }, func(p *Page) { assert.Equal(t, [2]string{"b", "p"}, p.vm.bottlesID) }},
		{func(e env.Env) env.Page { return New(e, "", "440") }, func(p *Page) { assert.Equal(t, "440", p.vm.steamAppID) }},
	} {
		build = tc.build
		h.Open("/")
		h.Open("/new")
		p, ok := built.(*Page)
		require.True(t, ok)
		tc.check(p)
		assert.Equal(t, KindDirect, p.Kind())
		assert.NotNil(t, p.Scroll())
	}
}

// addEmulatorTo sets the page's game up with an emulator that has suggestions.
func addEmulatorTo(h *uitest.Harness, p *Page, id, name string) *emuForm {
	ev := services.EmulatorView{ID: id, Name: name, Preset: "eden"}
	p.vm.emuList = append(p.vm.emuList, ev)
	p.vm.kind = KindEmulator
	p.addEmulator(ev)
	h.Settle()
	return p.vm.emus[len(p.vm.emus)-1]
}

func TestEmulatorSaveSuggestions(t *testing.T) {
	h, p, f := fakePage(t)
	m := addEmulatorTo(h, p, "e1", "Eden")
	p.addEmulator(services.EmulatorView{ID: "e1"}) // already added
	assert.Equal(t, []string{"Eden"}, p.EmulatorNames())

	p.suggestEmuSaves(m, false) // neither a name nor a game file
	assert.False(t, m.suggesting)

	m.rom = "mk.nsp"
	f.emuSuggestErr = errors.New("download failed")
	p.suggestEmuSaves(m, false)
	h.Settle()
	assert.Contains(t, h.Texts(), "download failed")

	f.emuSuggestErr = nil
	p.suggestEmuSaves(m, false)
	h.Settle()
	assert.True(t, hasText(h, "No save location is known for this game."))
	h.Click("Close")
	assert.Nil(t, m.sug)

	var sg services.EmuSuggestion
	sg.Game, sg.Path, sg.Exists = "Mario Kart", "{home}/mk", true
	f.emuSuggest = services.EmuSuggestResult{Suggestions: []services.EmuSuggestion{sg}, Note: "A note"}
	p.suggestEmuSaves(m, false)
	h.Settle()
	assert.Contains(t, h.Texts(), "A note")
	assert.Contains(t, h.Texts(), "Found on this device")
	h.Click("Mario Kart")
	assert.Equal(t, "{home}/mk", m.slots[0].path)
}

func TestSharingEmulatorSaves(t *testing.T) {
	h, p, f := fakePage(t)
	first := addEmulatorTo(h, p, "e1", "Eden")
	first.rom = "mk.nsp"
	second := addEmulatorTo(h, p, "e2", "Citron")
	assert.Equal(t, "mk.nsp", second.rom, "the game file starts as the other emulator's")

	h.Shell.Navigator().Handle([2]any{"share", second}).Focus()
	p.vm.setShare(second, first)
	h.Settle()
	assert.True(t, hasText(h, "Both emulators now read and write one cloud save."))
	assert.True(t, hasText(h, "Path on this device: "))

	var sg services.EmuSuggestion
	sg.Game, sg.Path = "Mario Kart", "{home}/elsewhere"
	f.emuSuggest = services.EmuSuggestResult{Suggestions: []services.EmuSuggestion{sg}}
	p.suggestEmuSaves(second, false)
	h.Settle()
	h.Click("Mario Kart")
	assert.True(t, hasText(h, "This emulator shares another emulator's saves"))
}

func TestPickedRomNamesTheGame(t *testing.T) {
	h, p, f := fakePage(t)
	m := addEmulatorTo(h, p, "e1", "Eden")
	f.romGuess = "Mario Kart"
	m.rom = "mk.nsp"
	p.romPicked(m)
	h.Settle()
	assert.Equal(t, "Mario Kart", p.vm.name)

	p.romPicked(m) // a name is set: only the suggestions are looked up again
	h.Settle()
	assert.NotNil(t, m.sug)
}

func TestArtPickerSearchesAndPicks(t *testing.T) {
	h, p, f := fakePage(t)
	p.vm.hasGridKey, p.vm.name, p.vm.artOpen = true, "Hades", true
	f.games = []services.ArtGame{{ID: 7, Name: "Hades (game)", Year: 2020, Verified: true}}
	var grid services.ArtGrid
	grid.ID, grid.URL = 11, "https://example.invalid/g.png"
	f.grids = []services.ArtGrid{grid}

	p.openArtPicker(services.ArtCover)
	h.Settle()
	require.True(t, h.Shell.Dialogs().Open())
	assert.Contains(t, h.Texts(), "2020")

	h.Click("Hades (game)")
	assert.Equal(t, 7, p.vm.gridGameID)
	assert.Equal(t, "Hades (game)", p.vm.gridGameName)
	// The thumbnail shares its label with the Cover tab: the pad picks it.
	h.Shell.Navigator().Handle([3]any{"art-grid", services.ArtCover, 11}).Focus()
	h.Settle()
	h.Shell.Navigator().Press(kit.PadAccept)
	h.Settle()
	require.NotNil(t, p.vm.gridPick)
	assert.Equal(t, 11, p.vm.gridPick.ID)

	h.Click("Background")
	assert.True(t, hasText(h, "Pick an image in each tab"))
	h.Click("Change game")
	assert.Contains(t, h.Texts(), "2020", "back at the list")
	h.Click("Done")
	assert.False(t, h.Shell.Dialogs().Open())
	assert.Contains(t, h.Texts(), "SteamGridDB cover — downloaded when you save.")

	// The game chosen earlier opens straight away; a kind other than the cover
	// is remembered as an artwork edit.
	f.grids = nil
	p.openArtPicker(services.ArtHero)
	h.Settle()
	assert.Contains(t, h.Texts(), "No backgrounds for this game yet.")
	h.Click("Change game") // no list yet: it searches for one
	assert.Contains(t, h.Texts(), "2020")
	h.Click("Done")

	showArtPicker(p.u, artPickerOpts{be: f, steamAppID: "1145360", kind: services.ArtLogo,
		onPick: func(services.ArtKind, services.ArtGrid) {}})
	f.gridsErr = errors.New("art unavailable")
	h.Settle()
	assert.Contains(t, h.Texts(), "Steam app 1145360")
}

func TestArtPickerErrors(t *testing.T) {
	h, p, f := fakePage(t)
	f.gamesErr = errors.New("bad key")
	showArtPicker(p.u, artPickerOpts{be: f, term: "Hades", kind: services.ArtCover})
	h.Settle()
	assert.Contains(t, h.Texts(), "bad key")
	assert.Contains(t, h.Texts(), "No games found.")
	h.Click("Done")

	f.gridsErr = errors.New("art unavailable")
	showArtPicker(p.u, artPickerOpts{be: f, gameID: 7, gameName: "Hades", kind: services.ArtIcon})
	h.Settle()
	assert.Contains(t, h.Texts(), "art unavailable")
	assert.Contains(t, h.Texts(), "No icons for this game yet.")
}

func TestArtworkEditsShowOnTheCard(t *testing.T) {
	h, p, _ := fakePage(t)
	p.vm.artOpen = true
	hero := p.vm.artEdit(services.ArtHero)
	hero.src = "/pictures/hero.png"
	var grid services.ArtGrid
	grid.URL = "https://example.invalid/l.png"
	p.vm.artEdit(services.ArtLogo).pick = &grid
	h.Settle()
	assert.Contains(t, h.Texts(), "hero.png — copied when you save.")
	assert.Contains(t, h.Texts(), "SteamGridDB image — downloaded when you save.")

	h.Tester.Advance(time.Second) // the folded artwork has opened
	h.Settle()
	h.Click("Clear") // the background is the first with something to clear
	assert.Empty(t, hero.src)

	icon := p.vm.artEdit(services.ArtIcon)
	icon.path, icon.clear = "/old.png", true
	h.Settle()
	assert.Contains(t, h.Texts(), "Removed when you save.")

	h.Click("Add key…")
	assert.True(t, h.Shell.Dialogs().Open())
}

func TestCoverSources(t *testing.T) {
	h, p, _ := fakePage(t)
	p.vm.coverSrc = "/pictures/cover.png"
	h.Settle()
	assert.Contains(t, h.Texts(), "cover.png — copied when you save.")

	p.vm.coverSrc = ""
	p.vm.gridPick = &services.ArtGrid{}
	h.Settle()
	assert.Contains(t, h.Texts(), "SteamGridDB cover — downloaded when you save.")

	p.vm.gridPick, p.vm.coverPath = nil, "/stored.png"
	h.Settle()
	assert.True(t, hasText(h, "Portrait image"))
}

func TestSaveWithoutAnEmulatorSaysWhy(t *testing.T) {
	h, p, _ := fakePage(t)
	p.vm.name, p.vm.kind = "Game A", KindEmulator
	h.Settle()
	assert.Contains(t, h.Texts(), "Add the emulator you play it with.")
	p.save()
	h.Settle()
	assert.Contains(t, h.Texts(), "Add at least one emulator, or choose “PC or Steam game”.")
}
