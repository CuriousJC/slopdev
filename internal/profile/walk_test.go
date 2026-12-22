package profile

import (
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

// Keep the same rules usable on a machine without a display or audio device.
// Check indirect imports too, including the catalogs pulled in by tests.
func TestEconomyDependencies(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-test", ".", "../research", "../achieve", "../sim", "../scenario", "../../data", "../../tools/playthrough", "../../tools/catalog").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	for _, path := range strings.Fields(string(out)) {
		if strings.HasPrefix(path, "github.com/hajimehoshi/ebiten") || strings.HasPrefix(path, "github.com/ebitengine/oto") {
			t.Errorf("the economy now depends on %s", path)
		}
	}
}

// Play from a fresh slot, using only visible prices and production. Spend
// immediately on a second marketer, then manually cover a missed bill.
func TestOpeningSurvivesReload(t *testing.T) {
	store := Store{Root: t.TempDir()}
	resumed, _, err := store.Player(1, "en")
	if err != nil {
		t.Fatal(err)
	}
	plain := resumed
	reload := func(tick int) {
		t.Helper()
		if err := store.SavePlayer(1, resumed); err != nil {
			t.Fatal(err)
		}
		var found bool
		resumed, found, err = store.Player(1, "en")
		if err != nil || !found {
			t.Fatalf("tick %d: reload failed: %v", tick, err)
		}
	}
	var midBeat, missed, recovered bool
	for tick := 1; tick <= 3*Minute; tick++ {
		for _, p := range []*Player{&plain, &resumed} {
			p.Advance()
			switch {
			case !p.Research.Owned("marketing"):
				if tick%30 == 0 {
					p.Marketing()
				}
				if p.Balance() > 0 && !p.BuyResearch("marketing") {
					t.Fatal("first purchase refused")
				}
			case p.Agents.Paused():
				if tick%30 == 0 {
					p.Marketing()
				}
			case p.Agents.Count("marketing") == 1 && p.Balance() >= p.Agents.HirePrice("marketing"):
				if !p.Hire("marketing") {
					t.Fatal("hire refused")
				}
			}
		}
		switch {
		case !midBeat && plain.Agents.Progress == MarketingBeat/2:
			midBeat = true
			reload(tick)
		case !missed && plain.Agents.Paused():
			missed = true
			reload(tick)
		case missed && !recovered && !plain.Agents.Paused():
			recovered = true
			reload(tick)
		}
		if !reflect.DeepEqual(plain, resumed) {
			t.Fatalf("first divergence at tick %d, continuous balance %d, resumed %d", tick, plain.Balance(), resumed.Balance())
		}
	}
	if !midBeat || !missed || !recovered || plain.Agents.Count("marketing") != 2 || plain.Built < 2 {
		t.Fatalf("opening did not finish: mid-beat %t, shortage %t, recovery %t, marketers %d, builds %d", midBeat, missed, recovered, plain.Agents.Count("marketing"), plain.Built)
	}
}
