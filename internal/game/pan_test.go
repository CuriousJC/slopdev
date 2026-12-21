package game

import (
	"image"
	"testing"

	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/ui"
)

func dragBoard(t *testing.T, f *Frame, start, end image.Point) {
	t.Helper()
	drive(t, f, Input{Point: start, Click: true, Held: true}, Input{Point: end, Held: true}, Input{Point: end})
}

func TestTreePan(t *testing.T) {
	f := open(t, profile.Store{Root: t.TempDir()})
	f.Player().Clicks = 33
	click(t, f, "play", "settings", "dev-tools", "back", "research", "tools", "tree-reveal", "tech.marketing")
	// The empty space to the left of the Engineering badge is part of the canvas.
	dragBoard(t, f, image.Pt(130, 319), image.Pt(24, 519))
	if f.Tree.Offset != 106 || f.Tree.Selected != "marketing" {
		t.Fatal(f.Tree)
	}
	dragBoard(t, f, image.Pt(420, 512), image.Pt(1540, 958))
	if f.Tree.Offset != 0 || f.Player().Balance() != 1 {
		t.Fatal("drag activated research")
	}
	dragBoard(t, f, image.Pt(255, 842), image.Pt(0, 737))
	if f.Tree.Offset != 0 || f.Tree.Selected != "marketing" {
		t.Fatal("node started a pan")
	}
	click(t, f, "tech.marketing")
	dragBoard(t, f, image.Pt(435, 665), image.Pt(120, 665))
	f.focusID("tech.engineer")
	drive(t, f, Input{Pad: true, DX: -1})
	if b := f.Page().Buttons[f.focus]; b.ID != "tech.engineering" || b.Rect.Min.X < 0 {
		t.Fatal("clipped focus", b)
	}
	drive(t, f, Input{Wheel: -1})
	track := ui.ScrollTrack
	dragBoard(t, f, image.Pt(track.Min.X+12, 1055), image.Pt(track.Max.X, 1010))
	if f.Tree.Offset != f.Tree.Limit(f.Player().Research) || !hasControl(f, "tech.end") {
		t.Fatal("thumb did not reach end")
	}
	if hasControl(f, "tree-buy") {
		t.Fatal("offscreen purchase target")
	}
	drive(t, f, Input{Click: true, Point: image.Pt(95, 1055)})
	click(t, f, "tree-buy")
	if f.Player().Balance() != 0 || f.focus >= len(f.Page().Buttons) {
		t.Fatal("purchase after returning to node")
	}
	drive(t, f, Input{Click: true, Point: image.Pt(95, 1055)})
	if f.Tree.Offset != 0 {
		t.Fatal("track click did not jump to start")
	}
}

func TestOperationsPan(t *testing.T) {
	f := open(t, profile.Store{Root: t.TempDir()})
	click(t, f, "play")
	start := image.Pt(385, 550)
	dragBoard(t, f, start, image.Pt(ui.TileX, ui.TileY))
	if f.Board.Marketing() != image.Pt(985, 690) || f.Player().Clicks != 0 {
		t.Fatal(f.Board)
	}
	drive(t, f, Input{Point: image.Pt(ui.TileX, ui.TileY), Click: true})
	if f.Player().Clicks != 0 {
		t.Fatal("stale Marketing hit")
	}
	click(t, f, "sling", "settings", "dev-tools", "back", "research", "tools", "tree-reveal")
	dragBoard(t, f, image.Pt(1600, 154), image.Pt(1444, 154))
	click(t, f, "operations")
	if f.Board.Marketing() != image.Pt(985, 690) || f.Player().Clicks != 1 {
		t.Fatal("lost board or progress")
	}
	dragBoard(t, f, image.Pt(1710, 1055), image.Pt(1710, 1055))
	if f.Board.Marketing() != image.Pt(220, 690) {
		t.Fatal("horizontal track changed vertical position", f.Board)
	}
	click(t, f, "research")
	if f.Tree.Offset != 156 {
		t.Fatal("lost tree position")
	}
	click(t, f, "operations", "sling", "sling", "sling")
	if f.Player().Clicks != 4 {
		t.Fatal("coin reveal changed after panning")
	}
	click(t, f, "settings", "title", "play")
	if f.Board != (ui.BoardView{}) || f.Tree.Offset != 0 {
		t.Fatal("camera leaked between sessions")
	}
}
