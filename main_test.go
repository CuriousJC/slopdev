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
