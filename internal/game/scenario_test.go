package game

import (
	"testing"

	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/scenario"
	"github.com/curiousjc/slopdev/internal/screens"
)

// Every scenario opens on its screen and keeps running with its controls live.
func TestScenariosOpen(t *testing.T) {
	for _, s := range scenario.All {
		t.Run(s.ID, func(t *testing.T) {
			p, err := s.Player()
			if err != nil {
				t.Fatal(err)
			}
			store := profile.Store{Root: t.TempDir()}
			if err := store.SavePlayer(1, p); err != nil {
				t.Fatal(err)
			}
			f := open(t, store)
			if err := f.OpenStudio(screens.Screen(s.Screen)); err != nil {
				t.Fatal(err)
			}
			want := screens.Screen(s.Screen)
			if s.Finale != nil {
				want = screens.FinalChoice
				if s.Finale.Consumers == 0 {
					want = screens.Recap
				}
			}
			if f.Screen != want {
				t.Fatalf("opened %s instead of %s", f.Screen, want)
			}
			for range 120 {
				drive(t, f, Input{})
			}
			if s.Finale != nil {
				return
			}
			click(t, f, "operations", "research", "operations")
			clicks := f.Player().Clicks
			click(t, f, "sling")
			if f.Player().Clicks != clicks+1 {
				t.Fatal("Marketing did not respond")
			}
		})
	}
}
