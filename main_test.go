package main

import "testing"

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

func TestThreeClicks(t *testing.T) {
	var g game
	g.input(0, 0, true)
	g.input(button.Min.X, button.Min.Y, true)
	for i := 1; i <= 4; i++ {
		g.input(960, 960, true)
		for range 60 {
			g.input(960, 960, false)
		}
		if g.clicks != min(i, 3) || g.hover != (i < 3) {
			t.Fatalf("click %d: count %d, hover %v", i, g.clicks, g.hover)
		}
	}
}
