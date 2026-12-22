package main

import (
	"testing"

	"github.com/curiousjc/slopdev/internal/profile"
)

func TestChooseScenario(t *testing.T) {
	if s, err := chooseScenario("", "", false); s != nil || err != nil {
		t.Fatal("a normal launch picked a scenario")
	}
	for _, c := range []struct {
		name, after string
		ending      bool
		want        string
	}{{"shortage", "", false, "shortage"}, {"", "servers", false, "after-servers"}, {"", "", true, "last-customer"}} {
		s, err := chooseScenario(c.name, c.after, c.ending)
		if err != nil || s.ID != c.want {
			t.Fatal(c, err)
		}
		if err := preparePreview(profile.Store{Root: t.TempDir()}, s); err != nil {
			t.Fatal(c, err)
		}
	}
	for _, c := range [][2]string{{"nope", ""}, {"", "nope"}, {"shortage", "servers"}} {
		if _, err := chooseScenario(c[0], c[1], false); err == nil {
			t.Fatal("accepted", c)
		}
	}
}

func TestSplash(t *testing.T) {
	for _, delay := range []int{0, 120} {
		s := splash{loaded: make(chan struct{})}
		for tick := 1; tick <= 475+delay; tick++ {
			if tick == 1 && delay == 0 || delay > 0 && tick == 445+delay {
				close(s.loaded)
			}
			if s.update() != (tick == 475+delay) {
				t.Fatalf("unexpected transition at %d", tick)
			}
			lit := tick >= 180 && tick < 185 || tick >= 192 && tick < 195 || tick >= 205
			if s.lit() != lit {
				t.Fatalf("incorrect light at %d", tick)
			}
		}
	}
}

func TestWindowSize(t *testing.T) {
	for _, c := range [][4]int{{0, 0, 1440, 810}, {1920, 1080, 1680, 945}, {1952, 1176, 1920, 1080}, {1951, 1176, 1680, 945}, {2560, 1440, 1920, 1080}, {320, 240, 480, 270}} {
		if w, h := fitWindow(c[0], c[1]); w != c[2] || h != c[3] {
			t.Errorf("%v: got %d x %d", c, w, h)
		}
	}
}
