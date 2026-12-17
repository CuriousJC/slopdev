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

func TestThreeClicks(t *testing.T) {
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
	for i := 1; i <= 4; i++ {
		pt := image.Pt(960, 960)
		drive(t, f, Input{Point: pt, Click: true})
		for range 60 {
			drive(t, f, Input{Point: pt, Held: true})
		}
		if f.Player().Clicks != min(i, 3) || f.Player().Awards[achieve.FirstToken] != (i >= 3) {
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
	if f.Player().Clicks != 3 || !f.Player().Awards[achieve.FirstToken] || f.toast != 0 {
		t.Fatal("reward missing or replayed")
	}
	click(t, f, "title", "profiles", "2", "play")
	if f.Player().Clicks != 0 || len(f.Player().Awards) != 0 {
		t.Fatal("profile leak")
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
	drive(t, f, Input{Tab: 1}, Input{Accept: true})
	if f.Screen != screens.Research {
		t.Fatal("tab to research")
	}
	drive(t, f, Input{DX: 1}, Input{DX: 1}, yes)
	if f.Screen != screens.Settings {
		t.Fatal("settings")
	}
	right := Input{DX: 1, Pad: true}
	drive(t, f, right, right, right, back)
	if f.Machine.Volume != 40 || f.Screen != screens.Research || f.Page().Buttons[f.focus].ID != "settings" {
		t.Fatal("volume or modal focus")
	}
	drive(t, f, back, back)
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
	click(t, f, "title", "profiles", "2", "play")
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
	drive(t, f, Input{Face: 2, Back: true, Pad: true})
	if f.Screen != screens.Settings || f.Capture != "" {
		t.Fatal("captured input leaked")
	}
	f = open(t, store)
	if f.Slot != 3 || f.Machine.Sounds != 0 || f.Machine.MusicLevel() != 0 || f.Machine.Volume != 35 || f.Machine.PadStyle != 2 || f.Player().Confirm != 1 || f.Player().Cancel != 0 {
		t.Fatal(f.Slot, f.Machine, f.Player())
	}
	drive(t, f, Input{Face: 2, Pad: true})
	if f.Screen != screens.Operations {
		t.Fatal("remapped confirm")
	}
	drive(t, f, Input{Face: 1, Pad: true})
	click(t, f, "profiles", "2")
	if f.Player().Confirm != 0 || f.Player().Cancel != 1 {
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
