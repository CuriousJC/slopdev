package game

import (
	"image"
	"testing"

	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/research"
	"github.com/curiousjc/slopdev/internal/ui"
)

// Use the actual control layout. The first-sale overlay and scrolling
// research canvas intentionally allow overlap and clipping.
func TestOperationsControlsFit(t *testing.T) {
	f := open(t, profile.Store{Root: t.TempDir()})
	click(t, f, "play")
	f.Machine.DevTools = true
	f.Player().Clicks = 3000
	f.Player().Built = 100
	canvas := image.Rect(0, 0, ui.Width, ui.Height)
	check := func(stage string) {
		t.Helper()
		for _, x := range []int{-ui.Width, 0, ui.Width} {
			for _, y := range []int{-ui.Height, 0, ui.Height} {
				board := ui.BoardView{}.Fit(f.Player().Research)
				f.Board = board.Pan(image.Pt(x, y)).Fit(f.Player().Research)
				p := f.Page()
				for i, b := range p.Buttons {
					if !b.Rect.In(canvas) || b.Rect.Overlaps(ui.ScrollTrack) {
						t.Errorf("%s at %+v: %s outside usable area %v", stage, f.Board, b.ID, b.Rect)
					}
					for _, other := range p.Buttons[:i] {
						if b.Rect.Overlaps(other.Rect) {
							t.Errorf("%s at %+v: %s overlaps %s", stage, f.Board, b.ID, other.ID)
						}
					}
				}
			}
		}
	}
	check("starter")
	for _, n := range research.Tree {
		if n.ID == "engineering" {
			continue
		}
		if !f.Player().BuyResearch(n.ID) {
			t.Fatal(n.ID)
		}
		check(n.ID)
	}
}
