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
	click(t, f, "profiles", "1")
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
			click(t, f, "profiles", "1")
		}
	}
	f = open(t, store)
	click(t, f, "profiles", "1")
	if f.Player().Clicks != 3 || !f.Player().Awards[achieve.FirstToken] || f.toast != 0 {
		t.Fatal("reward missing or replayed")
	}
	click(t, f, "title", "profiles", "2")
	if f.Player().Clicks != 0 || len(f.Player().Awards) != 0 {
		t.Fatal("profile leak")
	}
}

func TestNavigation(t *testing.T) {
	f := open(t, profile.Store{Root: t.TempDir()})
	yes := Input{Accept: true, Pad: true}
	back := Input{Back: true, Pad: true}
	drive(t, f, yes, Input{DY: 1, Pad: true}, yes, yes)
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
	up := Input{DY: -1}
	drive(t, f, up, up, up, Input{DX: 1}, yes, back)
	if f.Machine.Volume != 40 || f.Screen != screens.Research || f.Page().Buttons[f.focus].ID != "settings" {
		t.Fatal("volume or modal focus")
	}
	drive(t, f, back, back)
	if f.Screen != screens.Title || f.Slot != 0 {
		t.Fatal("back")
	}
}

func TestSettings(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	click(t, f, "settings", "language", "fullscreen", "down", "back", "profiles", "1", "settings", "language", "back")
	if f.Language() != "en" {
		t.Fatal("live language")
	}
	f = open(t, store)
	if f.Machine.Volume != 30 || !f.Machine.Fullscreen || f.Word("play") != "Jugar" {
		t.Fatal(f.Machine)
	}
	click(t, f, "profiles", "1")
	if f.Language() != "en" {
		t.Fatal("player language")
	}
	click(t, f, "title", "profiles", "2")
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
