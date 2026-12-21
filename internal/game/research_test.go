package game

import (
	"testing"

	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/research"
	"github.com/curiousjc/slopdev/internal/screens"
	"github.com/curiousjc/slopdev/internal/ui"
)

func hasControl(f *Frame, id string) bool {
	for _, b := range f.Page().Buttons {
		if b.ID == id {
			return true
		}
	}
	return false
}

func TestResearch(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	click(t, f, "play", "research", "tech.marketing")
	if hasControl(f, "tree-buy") || hasControl(f, "tech.coup") || hasControl(f, "tree-reveal") {
		t.Fatal("starting tree")
	}
	click(t, f, "operations")
	for range 33 {
		click(t, f, "sling")
	}
	click(t, f, "research", "tech.marketing", "tree-buy")
	if f.Player().Balance() != 0 || f.Screen != screens.Research || hasControl(f, "tree-buy") || !f.Player().Research.Owned("marketing") {
		t.Fatal("purchase")
	}
	f = open(t, store)
	click(t, f, "play", "research", "tech.artist")
	if !f.Player().Research.Owned("marketing") || f.Player().Balance() != 0 || hasControl(f, "tree-buy") {
		t.Fatal("reload")
	}
	click(t, f, "settings", "dev-tools", "back", "tools", "tree-reveal")
	drive(t, f, Input{Wheel: 1}, press(profile.RightBumper))
	if f.Tree.Offset != 2*ui.ColumnWidth {
		t.Fatal("scroll")
	}
	for range 8 {
		click(t, f, "tree-right")
	}
	click(t, f, "tech.end")
	if hasControl(f, "tree-buy") || f.Player().Finale != nil {
		t.Fatal("reveal granted research")
	}
	click(t, f, "tools", "tree-reveal")
	if f.Tree.Offset != 0 || hasControl(f, "tech.end") {
		t.Fatal("fog")
	}
	click(t, f, "settings", "title", "profiles", "2", "play", "research")
	if f.Player().Balance() != -10 || len(f.Player().Research) > 0 || f.Tree.Reveal {
		t.Fatal("profile leak")
	}
}

func TestEntireTreeThroughControls(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	f.Player().Clicks = 3000
	f.Player().Built = 100
	click(t, f, "play", "research")
	want := f.Player().Balance()
	for _, n := range research.Tree {
		if n.ID == "engineering" {
			continue
		}
		for !hasControl(f, "tech."+n.ID) {
			prev := f.Tree.Offset
			click(t, f, "tree-right")
			if prev == f.Tree.Offset {
				t.Fatal("unreachable", n.ID)
			}
		}
		click(t, f, "tech."+n.ID, "tree-buy")
		want -= n.Cost
		if f.Player().Balance() != want || !f.Player().Research.Owned(n.ID) {
			t.Fatal(n.ID)
		}
	}
	if f.Player().Finale != nil || open(t, store).Player().Balance() != want {
		t.Fatal("ending or reload")
	}
}

func TestResearchControllerPurchase(t *testing.T) {
	f := open(t, profile.Store{Root: t.TempDir()})
	f.Player().Clicks = 33
	click(t, f, "play", "research")
	f.focusID("tech.marketing")
	yes := press(profile.South)
	drive(t, f, yes, Input{Held: true})
	if f.Player().Balance() != 1 || f.Page().Buttons[f.focus].ID != "tree-buy" {
		t.Fatal("inspection spent tokens")
	}
	drive(t, f, yes, Input{Held: true})
	if f.Player().Balance() != 0 || f.Page().Buttons[f.focus].ID != "tech.marketing" {
		t.Fatal("purchase focus or cost")
	}
}

func TestResearchWriteFailure(t *testing.T) {
	f := open(t, profile.Store{Root: t.TempDir()})
	f.Player().Clicks = 33
	click(t, f, "play", "research", "tech.marketing")
	f.store.Root += "/machine.json"
	click(t, f, "tree-buy")
	if f.award.ID != "" || f.Screen != screens.SaveError || f.Player().Balance() != 1 || f.Player().Research.Owned("marketing") {
		t.Fatal("failed purchase charged")
	}
	click(t, f, "back")
	if !hasControl(f, "tree-buy") || f.Tree.Selected != "marketing" {
		t.Fatal("lost purchase focus")
	}
}
