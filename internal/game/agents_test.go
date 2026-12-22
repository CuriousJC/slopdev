package game

import (
	"reflect"
	"testing"

	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/screens"
)

func TestOpeningAgentLoop(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	click(t, f, "play")
	if f.Player().Balance() != -10 || !hasControl(f, "builder") || hasControl(f, "role.marketing") {
		t.Fatal("opening board")
	}
	for range 6 {
		click(t, f, "sling")
	}
	for range 1800 {
		drive(t, f, Input{})
	}
	if f.Player().Clicks != 6 || f.Player().Balance() != -8 {
		t.Fatal("unearned progress")
	}
	for range 27 {
		click(t, f, "sling")
	}
	click(t, f, "research", "tech.cache")
	if hasControl(f, "tree-buy") {
		t.Fatal("skipped first agent")
	}
	click(t, f, "tech.marketing", "tree-buy")
	if f.Player().Balance() != 0 || open(t, store).Player().Agents.Count("marketing") != 1 {
		t.Fatal("first research did not fund agent")
	}
	click(t, f, "operations")
	if !hasControl(f, "role.marketing") {
		t.Fatal("missing marketer")
	}
	for range profile.MarketingBeat - 2 {
		drive(t, f, Input{})
	}
	if f.Player().Clicks != 33 {
		t.Fatal("early automatic click")
	}
	drive(t, f, Input{})
	if f.Player().Clicks != 34 {
		t.Fatal("missing first beat")
	}
}

func TestHireMarketing(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	f.Player().Clicks = 33
	click(t, f, "play", "research", "tech.marketing", "tree-buy", "operations", "role.marketing")
	if hasControl(f, "hire-worker") {
		t.Fatal("hire offered without funds")
	}
	click(t, f, "back")
	for range 6 {
		click(t, f, "sling")
	}
	click(t, f, "role.marketing", "back")
	if f.Player().Balance() != 2 {
		t.Fatal("charged on inspection")
	}
	click(t, f, "role.marketing", "hire-worker")
	if f.Screen != screens.Operations || f.Player().Balance() != 0 || f.Player().Agents.Count("marketing") != 2 {
		t.Fatal("hire")
	}
	click(t, f, "research")
	for range 3*profile.MarketingBeat/2 - 1 {
		drive(t, f, Input{})
	}
	if f.Player().Clicks != 42 || f.Player().Balance() != 1 {
		t.Fatal("automatic sale on Research")
	}
	click(t, f, "settings")
	saved := open(t, store).Player()
	if !reflect.DeepEqual(saved.Agents, f.Player().Agents) || saved.Balance() != 1 || saved.Agents.HirePrice("marketing") != 4 {
		t.Fatal("reload")
	}
}

func TestShortageReload(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	f.Player().Clicks = 33
	click(t, f, "play", "research", "tech.marketing", "tree-buy", "operations")
	f.Player().Agents.BillTicks = profile.Minute - 1
	drive(t, f, Input{})
	f = open(t, store)
	click(t, f, "play")
	p := f.Player()
	work, progress := p.BuildWork, p.Agents.Progress
	for range 360 {
		drive(t, f, Input{})
	}
	if !p.Agents.Paused() || p.BuildWork != work || p.Agents.Progress != progress {
		t.Fatal("unpaid agents ran after reload")
	}
	for range 6 {
		click(t, f, "sling")
	}
	if p.Agents.Paused() || p.Balance() != 0 || p.Agents.Spent != 2 {
		t.Fatal("bill not paid exactly once")
	}
}

func TestHireRollback(t *testing.T) {
	f := open(t, profile.Store{Root: t.TempDir()})
	f.Player().Clicks = 39
	click(t, f, "play", "research", "tech.marketing", "tree-buy", "operations", "role.marketing")
	f.store.Root += "/machine.json"
	click(t, f, "hire-worker")
	if f.Screen != screens.SaveError || f.Player().Balance() != 2 || f.Player().Agents.Count("marketing") != 1 {
		t.Fatal("failed hire committed")
	}
}

func TestUpkeepRemovesBuyButton(t *testing.T) {
	f := open(t, profile.Store{Root: t.TempDir()})
	f.Player().Clicks = 33
	click(t, f, "play", "research", "tech.marketing")
	f.focusID("tree-buy")
	f.Player().Agents.BillTicks = profile.Minute - 1
	drive(t, f, press(profile.South))
	if f.Player().Balance() != 0 || f.Player().Research.Owned("marketing") || f.Page().Buttons[f.focus].ID != "tech.marketing" {
		t.Fatal("stale buy button")
	}
}
