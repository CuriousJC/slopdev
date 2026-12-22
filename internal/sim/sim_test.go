package sim

import (
	"reflect"
	"testing"

	"github.com/curiousjc/slopdev/data"
	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/research"
)

// Tuning can change how long the game takes. It must never make it impossible.
func TestEndIsReachable(t *testing.T) {
	start := profile.Fresh("en")
	for _, hands := range []Hands{{.2, .2}, {1, 1}, {1, 0}} {
		for name, plan := range map[string]Plan{"cheapest": Cheapest(start, "end"), "steady": Steady(start, "end")} {
			if !Legal(start, plan.Steps) {
				t.Fatal("illegal plan", name)
			}
			r := Run(start, plan, hands, 12*60*profile.Minute)
			if !r.Done || !r.Player.Research.Owned("end") {
				t.Errorf("%s with %+v stalled at %d of %d purchases, balance %d", name, hands, len(r.Events), len(plan.Steps), r.Player.Balance())
			}
			if r.Player.Balance() < 0 || r.Player.Vibes() < 0 {
				t.Errorf("%s overspent", name)
			}
		}
	}
	if len(start.Research) != 0 || start.Agents.Hired != nil {
		t.Fatal("a run changed its starting studio")
	}
}

func TestEveryNodeIsReachable(t *testing.T) {
	var all []string
	for _, n := range data.Nodes[1:] {
		all = append(all, n.ID)
	}
	start := profile.Fresh("en")
	if r := Run(start, Steady(start, all...), Hands{1, 1}, 12*60*profile.Minute); !r.Done || len(r.Player.Research) != len(all) {
		t.Fatal("stalled after", len(r.Player.Research))
	}
}

func TestSearch(t *testing.T) {
	start := profile.Fresh("en")
	hands, limit := Hands{1, 1}, 60*profile.Minute
	plan, got := Search(start, hands, limit, 6, 1, "servers")
	again, same := Search(start, hands, limit, 6, 1, "servers")
	if !got.Done || !reflect.DeepEqual(plan, again) || got.Ticks != same.Ticks {
		t.Fatal("search is not repeatable")
	}
	base := Run(start, Cheapest(start, "servers"), hands, limit)
	if got.Ticks > base.Ticks {
		t.Fatal("search lost to its own starting point")
	}
	if replay := Run(start, plan, hands, limit); replay.Ticks != got.Ticks {
		t.Fatal("the plan does not reproduce its result")
	}
}

func TestLegal(t *testing.T) {
	start := profile.Fresh("en")
	for _, steps := range [][]Step{
		{{ID: "artist"}},
		{{Hire: true, ID: "marketing"}},
		{{ID: "marketing"}, {ID: "marketing"}},
		{{ID: "marketing"}, {Hire: true, ID: "builder"}},
	} {
		if Legal(start, steps) {
			t.Error("accepted", steps)
		}
	}
	if got := research.Closure("harness"); !reflect.DeepEqual(got, []string{"marketing", "artist", "cache", "harness"}) {
		t.Fatal(got)
	}
}
