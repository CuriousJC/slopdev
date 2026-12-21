package game

import (
	"image"
	"testing"

	"github.com/curiousjc/slopdev/internal/profile"
)

func TestEngineerAndPayouts(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	click(t, f, "play")
	if !hasControl(f, "builder") || !hasControl(f, "sling") {
		t.Fatal("missing opening pair")
	}
	f.Machine.AnimationSpeed = 2
	f.Machine.ReducedMotion = true
	for range 1349 {
		drive(t, f, Input{})
	}
	click(t, f, "research")
	for range 1349 {
		drive(t, f, Input{})
	}
	if f.Player().Built != 0 {
		t.Fatal("animation speed accelerated engineering")
	}
	drive(t, f, Input{})
	if f.Player().Built != 1 || open(t, store).Player().Built != 1 {
		t.Fatal("build did not finish and save on Research")
	}
	click(t, f, "operations")
	for range 6 {
		click(t, f, "sling")
	}
	if f.Player().Balance() != -8 {
		t.Fatal("opening payouts changed")
	}
	for range 3 {
		click(t, f, "sling")
	}
	if f.Player().Balance() != -6 {
		t.Fatal("expected two tokens on sale three")
	}
	click(t, f, "settings")
	progress := f.Player().BuildWork
	for range 10 {
		drive(t, f, Input{})
	}
	if f.Player().BuildWork != progress {
		t.Fatal("build ran while paused")
	}
	f = open(t, store)
	if f.Player().Balance() != -6 || f.Player().BuildWork != progress {
		t.Fatal("lost payout or work on reload")
	}
}

func TestEarlyTeam(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	p := f.Player()
	p.Clicks = 150
	click(t, f, "play", "research", "tech.marketing", "tree-buy", "tech.artist", "tree-buy", "tech.engineer")
	if hasControl(f, "tree-buy") || p.BuyResearch("engineer") || p.Balance() != 37 {
		t.Fatal("research must require both balances")
	}
	for _, id := range []string{"engineer", "marketer", "designer"} {
		p.BuildWork = profile.BuildTarget - 100
		drive(t, f, Input{})
		if p.Vibes() != 1 {
			t.Fatal("missing build reward")
		}
		click(t, f, "tech."+id, "tree-buy")
		if p.Vibes() != 0 || p.Agents.Count(id) != 0 {
			t.Fatal("unlock should spend one vibe and grant no worker")
		}
	}
	click(t, f, "operations")
	for _, id := range []string{"artist", "engineer", "marketer", "designer"} {
		click(t, f, "role."+id, "hire-worker")
	}
	for id, at := range map[string]image.Point{"engineer": f.Board.Engineer(), "marketer": f.Board.Marketer()} {
		if pos := f.Board.Support(id); pos.X <= at.X || pos.Y != at.Y {
			t.Fatal("misplaced employee", id)
		}
	}
	p = open(t, store).Player()
	if p.Vibes() != 0 || p.VibesSpent != 3 || p.Balance() != 14 || p.BuildRate() != 150 || p.Agents.MarketingRate() != 150 || p.Agents.Bill() != 9 {
		t.Fatalf("unexpected saved team %+v", p)
	}
}

func TestResearchChangesOperations(t *testing.T) {
	f := open(t, profile.Store{Root: t.TempDir()})
	f.Player().Clicks = 36
	click(t, f, "play", "research", "tech.marketing", "tree-buy", "tech.cache", "tree-buy")
	if f.award.ID != "cache" || f.Player().Research.BuildRate() != 110 {
		t.Fatal("missing speed bonus")
	}
	work := f.Player().BuildWork
	drive(t, f, Input{})
	if f.Player().BuildWork-work != 110 {
		t.Fatal("bonus not applied")
	}
	click(t, f, "operations")
	if !hasControl(f, "role.marketing") || f.Player().Balance() != 0 {
		t.Fatal("missing unlocked role")
	}
}
