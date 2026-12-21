package game

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/curiousjc/slopdev/internal/achieve"
	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/screens"
)

func open(t *testing.T, store profile.Store) *Frame {
	t.Helper()
	f, err := New(store)
	if err != nil {
		t.Fatal(err)
	}
	if f.FirstLanguage {
		click(t, f, "lang-en")
	}
	return f
}

func drive(t *testing.T, f *Frame, inputs ...Input) {
	t.Helper()
	for _, in := range inputs {
		if err := f.Step(in); err != nil {
			t.Fatal(err)
		}
	}
}

func click(t *testing.T, f *Frame, ids ...string) {
	t.Helper()
	for _, id := range ids {
		found := false
		for _, b := range f.Page().Buttons {
			if b.ID != id {
				continue
			}
			drive(t, f, Input{Point: b.Rect.Min.Add(b.Rect.Max).Div(2), Click: true})
			found = true
			break
		}
		if !found {
			t.Fatalf("missing %s on %s", id, f.Screen)
		}
	}
}

func TestDevTools(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	click(t, f, "settings")
	check := func(want bool) {
		t.Helper()
		for _, b := range f.Page().Buttons {
			if b.ID == "dev-tools" && b.Selected == want && f.Machine.DevTools == want {
				return
			}
		}
		t.Fatalf("expected dev tools checkbox and setting to be %v", want)
	}
	check(false)
	drive(t, f, Input{Debug: true})
	if f.debug {
		t.Fatal("F3 active without dev tools")
	}
	click(t, f, "dev-tools")
	check(true)
	f = open(t, store)
	click(t, f, "settings")
	check(true)
	drive(t, f, Input{Debug: true})
	if !f.debug {
		t.Fatal("F3 inactive with dev tools")
	}
	click(t, f, "dev-tools")
	check(false)
	if f.debug {
		t.Fatal("overlay still visible")
	}
	f = open(t, store)
	click(t, f, "settings")
	check(false)
}

func TestNameController(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f, err := New(store)
	if err != nil {
		t.Fatal(err)
	}
	yes := Input{Pad: true, Button: 1}
	down := Input{Pad: true, DY: 1}
	right := Input{Pad: true, DX: 1}
	drive(t, f, yes, down, down, down, down, yes, right, yes)
	if f.Screen != screens.NameEntry {
		t.Fatalf("expected keyboard, got %s", f.Screen)
	}
	drive(t, f, down, yes, down, down, down, right, yes)
	if f.Screen != screens.Profiles || f.Player().Name != "A" || f.Page().Buttons[f.focus].ID != "rename-1" {
		t.Fatalf("save returned to %s with name %q", f.Screen, f.Player().Name)
	}
	f.Player().Bindings.Bind(profile.Select, profile.West)
	f.Player().Bindings.Bind(profile.Back, profile.North)
	choose := Input{Pad: true, Button: 3}
	drive(t, f, choose, choose)
	if string(f.Editor.Draft) != "AQ" {
		t.Fatal("rebound Select")
	}
	drive(t, f, Input{Pad: true, Button: 4})
	if f.Screen != screens.Profiles || f.Player().Name != "A" || open(t, store).Player().Name != "A" {
		t.Fatal("rebound Back did not discard draft")
	}
}

func TestNameMouse(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	click(t, f, "play", "sling", "settings", "title", "profiles", "rename-2", "space", "saveName", "key-p", "key-i", "erase", "space", "key-7", "saveName")
	f = open(t, store)
	if f.Slot != 1 || f.Player().Clicks != 1 || f.Player().Name != "" || f.Players[1].Name != "P 7" {
		t.Fatal("rename changed active slot, lost progress or failed to persist")
	}
	click(t, f, "profiles", "rename-2")
	for range screens.NameLimit {
		click(t, f, "key-w")
	}
	if len(f.Editor.Draft) != screens.NameLimit {
		t.Fatal("character limit")
	}
	click(t, f, "back", "rename-2", "erase", "erase", "erase", "saveName")
	if f.Screen != screens.NameEntry || len(f.Editor.Draft) != 0 {
		t.Fatal("blank name accepted")
	}
	click(t, f, "back", "2")
	if f.Player().Name != "P 7" {
		t.Fatal("cancel lost existing name")
	}
}

func TestOpeningSales(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	click(t, f, "profiles", "1", "play")
	b := f.Page().Buttons[f.focus]
	if b.ID != "sling" {
		t.Fatal(b)
	}
	drive(t, f, Input{Point: b.Rect.Min, Click: true})
	if f.Player().Clicks != 0 {
		t.Fatal("pill corner counted")
	}
	for i := 1; i <= 34; i++ {
		pt := b.Rect.Min.Add(b.Rect.Max).Div(2)
		drive(t, f, Input{Point: pt, Click: true})
		for range 60 {
			drive(t, f, Input{Point: pt, Held: true})
		}
		if f.Player().Clicks != i || f.Player().Awards[achieve.FirstToken] != (i >= 3) {
			t.Fatalf("click %d: %+v", i, f.Player())
		}
		if i == 2 {
			click(t, f, "research", "operations")
			f = open(t, store)
			click(t, f, "profiles", "1", "play")
		}
	}
	f = open(t, store)
	click(t, f, "profiles", "1", "play")
	if f.Player().Clicks != 34 || !f.Player().Awards[achieve.FirstToken] || f.toast != 0 {
		t.Fatal("reward missing or replayed")
	}
	click(t, f, "settings", "title", "profiles", "2", "play")
	if f.Player().Clicks != 0 || len(f.Player().Awards) != 0 {
		t.Fatal("profile leak")
	}
}

func TestResumeCoinAndKeepClicking(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	click(t, f, "play", "sling", "sling", "sling")
	f = open(t, store)
	click(t, f, "play")
	if f.Player().Clicks != 3 || !f.Player().Awards[achieve.FirstToken] || f.toast != 0 {
		t.Fatal("first sale did not resume cleanly")
	}
	click(t, f, "research", "operations", "settings", "back")
	if f.Player().Clicks != 3 {
		t.Fatal("gameplay navigation advanced the coin reveal")
	}
	f.focusID("sling")
	selectButton := press(f.Bindings()[profile.Select])
	drive(t, f, selectButton, Input{Held: true})
	if f.Player().Clicks != 4 || f.Page().Buttons[f.focus].ID != "sling" {
		t.Fatal("dismissing the coin should advance Marketing once and keep focus")
	}
	drive(t, f, selectButton, selectButton)
	if f.Player().Clicks != 6 || f.Page().Buttons[f.focus].ID != "sling" {
		t.Fatal("second sale blocked during fade")
	}
}

func TestNavigation(t *testing.T) {
	f := open(t, profile.Store{Root: t.TempDir()})
	yes := Input{Accept: true, Pad: true}
	back := Input{Back: true, Pad: true}
	click(t, f, "profiles")
	drive(t, f, Input{DY: 1, Pad: true}, yes, Input{DY: -1, Pad: true}, Input{DY: -1, Pad: true}, Input{DY: -1, Pad: true}, Input{DY: -1, Pad: true}, yes, yes)
	if !f.Pad || f.Slot != 2 || f.Player().Clicks != 1 {
		t.Fatal("pad entry")
	}
	drive(t, f, Input{DY: -1}, Input{Accept: true})
	if f.Screen != screens.Research {
		t.Fatal("tab to research")
	}
	drive(t, f, back, yes)
	if f.Screen != screens.Settings {
		t.Fatal("settings")
	}
	right := Input{DX: 1, Pad: true}
	drive(t, f, right, right, right, back)
	if f.Machine.Volume != 40 || f.Screen != screens.Research || f.Page().Buttons[f.focus].ID != "settings" {
		t.Fatal("volume or modal focus")
	}
	drive(t, f, back, back)
	if f.Screen != screens.Research || f.Page().Buttons[f.focus].ID != "settings" {
		t.Fatal("Back bypassed the gear")
	}
	drive(t, f, yes)
	click(t, f, "title")
	if f.Screen != screens.Title || f.Slot != 2 {
		t.Fatal("back")
	}
}

func TestSettings(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f, err := New(store)
	if err != nil {
		t.Fatal(err)
	}
	if !f.FirstLanguage || f.Screen != screens.Languages {
		t.Fatal("missing first launch language")
	}
	drive(t, f, Input{Back: true})
	click(t, f, "lang-es", "settings", "fullscreen")
	f.focusID("music")
	drive(t, f, Input{DX: -1})
	click(t, f, "back", "profiles", "1", "play", "settings", "language", "lang-en", "back")
	if f.Language() != "en" {
		t.Fatal("live language")
	}
	f = open(t, store)
	if f.Machine.Volume != 30 || !f.Machine.Fullscreen || f.Word("play") != "Play" || f.Machine.Language != "es" {
		t.Fatal(f.Machine)
	}
	click(t, f, "profiles", "1", "play")
	if f.Language() != "en" {
		t.Fatal("player language")
	}
	click(t, f, "settings", "title", "profiles", "2", "play")
	if f.Language() != "es" {
		t.Fatal("new player default")
	}
}

func TestIncompatibleSlot(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	if err := store.SavePlayer(1, profile.Player{Version: 2}); err != nil {
		t.Fatal(err)
	}
	f := open(t, store)
	if !f.Unavailable[0] {
		t.Fatal("accepted future version")
	}
	drive(t, f, Input{Accept: true}, Input{Accept: true})
	if f.Slot != 2 {
		t.Fatal("unusable slot took focus")
	}
	if _, _, err := store.Player(1, "en"); err == nil {
		t.Fatal("overwritten")
	}
	if err := os.WriteFile(filepath.Join(store.Root, "machine.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := New(store); err == nil {
		t.Fatal("malformed machine settings accepted")
	}
}

func TestLinksAndNestedMenus(t *testing.T) {
	f := open(t, profile.Store{Root: t.TempDir()})
	var got string
	f.openLink = func(url string) { got = url }
	for _, id := range []string{"discord", "youtube", "website"} {
		got = ""
		click(t, f, id)
		if got == "" || got != links[id] || f.Screen != screens.Title {
			t.Fatal(id, got)
		}
	}
	click(t, f, "settings", "tab-credits", "quit", "back")
	if f.Screen != screens.Settings || f.Tab != "credits" || f.Page().Buttons[f.focus].ID != "quit" {
		t.Fatal("return from quit")
	}
	click(t, f, "back", "play", "research", "settings", "language", "lang-es", "back")
	if f.Screen != screens.Research || f.Page().Buttons[f.focus].ID != "settings" || f.Language() != "es" {
		t.Fatal("nested return")
	}
	click(t, f, "settings", "title", "achievements", "back")
	if f.Screen != screens.Title || len(f.stack) != 0 {
		t.Fatal("stale return")
	}
}

func TestAudioAndBindingPersistence(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	click(t, f, "profiles", "3", "settings", "toggle-music", "sounds")
	drive(t, f, Input{Point: image.Pt(800, 390), Held: true})
	click(t, f, "tab-controls", "style-2", "confirm")
	drive(t, f, Input{Button: 2, Back: true, Pad: true})
	if f.Screen != screens.Settings || f.Capture != "" {
		t.Fatal("captured input leaked")
	}
	f = open(t, store)
	if f.Slot != 3 || f.Machine.Sounds != 0 || f.Machine.MusicLevel() != 0 || f.Machine.Volume != 35 || f.Machine.PadStyle != 2 || f.Player().Bindings[profile.Select] != 1 || f.Player().Bindings[profile.Back] != 0 {
		t.Fatal(f.Slot, f.Machine, f.Player())
	}
	drive(t, f, Input{Button: 2, Pad: true})
	if f.Screen != screens.Operations {
		t.Fatal("remapped confirm")
	}
	drive(t, f, Input{Button: 1, Pad: true}, Input{Button: 2, Pad: true})
	click(t, f, "title", "profiles", "2")
	if f.Player().Bindings[profile.Select] != 0 || f.Player().Bindings[profile.Back] != 1 {
		t.Fatal("binding leak")
	}
	click(t, f, "settings", "tab-controls", "cancel")
	for range 300 {
		drive(t, f, Input{})
	}
	if f.Capture != "" {
		t.Fatal("capture timeout")
	}
}
