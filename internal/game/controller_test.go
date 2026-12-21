package game

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/research"
	"github.com/curiousjc/slopdev/internal/screens"
)

func press(button int) Input { return Input{Pad: true, Button: button + 1} }

func TestDirectionRepeat(t *testing.T) {
	var d devices
	right := image.Pt(1, 0)
	if d.move(.4, .3) != (image.Point{}) || d.move(.9, .7) != right {
		t.Fatal("dead zone or diagonal")
	}
	for tick := 1; tick <= 30; tick++ {
		want := image.Point{}
		if tick == 24 || tick == 30 {
			want = right
		}
		if got := d.move(.72, .76); got != want {
			t.Fatalf("tick %d: %v", tick, got)
		}
	}
	if d.move(0, -1) != image.Pt(0, -1) || d.move(0, 0) != (image.Point{}) || d.move(0, -1) != image.Pt(0, -1) {
		t.Fatal("direction change")
	}
}

func TestControlReachability(t *testing.T) {
	f := open(t, profile.Store{Root: t.TempDir()})
	// Traverse the same directional edges as Step. Sliders consume horizontal input.
	check := func() {
		t.Helper()
		p := f.Page()
		seen := map[int]bool{f.focus: true}
		queue := []int{f.focus}
		for len(queue) > 0 {
			i := queue[0]
			queue = queue[1:]
			for _, d := range []image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if p.Buttons[i].Kind == "slider" && d.X != 0 {
					continue
				}
				j := p.Move(i, d.X, d.Y)
				if !seen[j] {
					seen[j] = true
					queue = append(queue, j)
				}
			}
		}
		for i, b := range p.Buttons {
			if !seen[i] {
				t.Errorf("%s/%s: unreachable %s", f.Screen, f.Tab, b.ID)
			}
			if p.Hit(b.Rect.Min.Add(b.Rect.Max).Div(2)) != i {
				t.Errorf("%s: mouse missed %s", f.Screen, b.ID)
			}
		}
	}
	for _, screen := range []screens.Screen{screens.Title, screens.Profiles, screens.Languages, screens.NameEntry, screens.Operations, screens.Research, screens.Achievements, screens.Exit, screens.Statement, screens.FinalChoice, screens.ConfirmEnd, screens.Ending, screens.Recap} {
		if screen == screens.Recap {
			f.Player().Finale = &profile.Finale{Games: 1}
		}
		f.enter(screen)
		check()
		f.Player().Finale = nil
	}
	f.enter(screens.Settings)
	click(t, f, "dev-tools")
	check()
	click(t, f, "animations")
	check()
	click(t, f, "back")
	f.Player().Clicks = 33
	f.enter(screens.Research)
	click(t, f, "tools", "tree-reveal", "tech.marketing")
	check()
	for f.Tree.Offset < f.Tree.Limit(f.Player().Research) {
		click(t, f, "tree-right")
		check()
	}
	click(t, f, "tools", "tree-reveal", "operations")
	f.Player().Research = research.Purchases{}
	for _, id := range research.Roles {
		f.Player().Research[id] = 1
	}
	f.Board = f.Board.Fit(f.Player().Research)
	f.enter(screens.Operations)
	check()
	f.Player().Research = nil
	click(t, f, "settings", "dev-tools")
	f.Player().Clicks = profile.ClicksPerSale
	f.enter(screens.Operations)
	check()
	for _, tab := range []string{"settings", "controls", "credits"} {
		f.Tab = tab
		f.enter(screens.Settings)
		check()
		f.InStudio = true
		check()
		f.InStudio = false
	}
}

func TestControlSwapsAndReset(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	click(t, f, "settings", "tab-controls", "style-2", "padNext")
	drive(t, f, press(profile.South))
	labels := f.Page().Labels
	if f.Player().Bindings[profile.Select] != profile.RightBumper || !strings.Contains(labels[len(labels)-3].Value, "R to select") {
		t.Fatal("select was not swapped")
	}
	drive(t, f, press(profile.South))
	if f.Page().Buttons[f.focus].ID != "padDelete" {
		t.Fatal("next control")
	}
	drive(t, f, press(profile.LeftBumper))
	if f.Page().Buttons[f.focus].ID != "padNext" {
		t.Fatal("previous control")
	}
	click(t, f, "padOptions")
	drive(t, f, press(profile.LeftTrigger), press(profile.LeftTrigger))
	if f.Screen != screens.Title {
		t.Fatal("settings shortcut")
	}
	drive(t, f, press(profile.LeftTrigger))
	click(t, f, "tab-controls", "confirm", "back")
	if f.Capture != "" || f.Screen != screens.Settings {
		t.Fatal("click to cancel capture leaked")
	}
	click(t, f, "reset")
	if open(t, store).Player().Bindings != profile.Defaults() {
		t.Fatal("reset did not persist")
	}
}

func TestControllerSession(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f, err := New(store)
	if err != nil {
		t.Fatal(err)
	}
	yes, back, menu := press(profile.South), press(profile.East), press(profile.Menu)
	down, right, up := Input{Pad: true, DY: 1}, Input{Pad: true, DX: 1}, Input{Pad: true, DY: -1}
	drive(t, f, yes, menu, down, yes, right, right, yes)
	if f.Machine.PadStyle != 1 {
		t.Fatal("PlayStation labels")
	}
	drive(t, f, down)
	if f.Page().Buttons[f.focus].ID != "confirm" {
		t.Fatalf("expected select, got %s", f.Page().Buttons[f.focus].ID)
	}
	trigger := press(profile.RightTrigger)
	drive(t, f, yes, trigger)
	if f.Capture != "" || f.Player().Bindings[profile.Select] != profile.RightTrigger {
		t.Fatal("rebind")
	}
	f = open(t, store)
	drive(t, f, trigger)
	if f.Screen != screens.Operations || len(f.Page().Labels) != 1 {
		t.Fatal("saved mapping or hint")
	}
	drive(t, f, trigger, Input{}, Input{})
	if f.Player().Clicks != 1 {
		t.Fatal("repeat")
	}
	drive(t, f, trigger, trigger, back)
	if f.Screen != screens.Operations || f.Page().Buttons[f.focus].ID != "settings" {
		t.Fatal("Back should focus the gear during the reveal")
	}
	drive(t, f, trigger, down, down, down, trigger)
	if f.Screen != screens.Title || f.Player().Clicks != 3 {
		t.Fatal("demo")
	}
	f.Player().Finale = &profile.Finale{Consumers: 1, Games: 17}
	drive(t, f, trigger, up, trigger, back, trigger, right, trigger, trigger, trigger)
	if f.Screen != screens.Title || f.Player().Finale.Consumers != 0 {
		t.Fatal("ending", f.Screen)
	}
}

func (f *Frame) hintTextForTest() string {
	labels := f.Page().Labels
	return labels[len(labels)-1].Value
}

func TestLegacyBindings(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	if err := os.WriteFile(filepath.Join(store.Root, "profiles", "1", "profile.json"), []byte(`{"Version":1,"Confirm":3,"Cancel":2}`), 0600); err != nil {
		t.Fatal(err)
	}
	f = open(t, store)
	drive(t, f, press(profile.North), press(profile.East), press(profile.West))
	if f.Screen != screens.Operations || f.Player().Clicks != 0 {
		t.Fatal("legacy bindings")
	}
	click(t, f, "settings", "title", "profiles", "rename-1")
	drive(t, f, press(profile.North), press(profile.South), press(profile.North))
	if string(f.Editor.Draft) != "Q Q" {
		t.Fatal("space shortcut")
	}
	drive(t, f, press(profile.East))
	if string(f.Editor.Draft) != "Q " {
		t.Fatal("delete shortcut")
	}
}
