package game

import (
	"image"

	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/screens"
	"github.com/curiousjc/slopdev/internal/ui"
)

// Capture the starting view so a drag stays attached to the same world point,
// even when it crosses controls or reverses after hitting the end of the track.
type panGesture struct {
	active, thumb bool
	start         image.Point
	bar           ui.Scrollbar
	board         ui.BoardView
}

func (f *Frame) panBoard(p ui.Page, in Input) bool {
	if in.Click {
		var bar ui.Scrollbar
		switch f.Screen {
		case screens.Research:
			bar = ui.Scrollbar{Position: f.Tree.Offset, Limit: f.Tree.Limit(f.Player().Research)}
		case screens.Operations:
			if f.Player().Clicks == profile.ClicksPerSale {
				return false
			}
			bar = f.Board.Scrollbar()
		default:
			return false
		}
		if in.Point.Y < 90 || p.Hit(in.Point) >= 0 {
			return false
		}
		f.pan = panGesture{active: true, thumb: in.Point.In(ui.ScrollTrack), start: in.Point, bar: bar, board: f.Board}
		if f.pan.thumb && !in.Point.In(bar.Thumb()) {
			f.pan.start.X = (bar.Thumb().Min.X + bar.Thumb().Max.X) / 2
		}
	}
	if !f.pan.active {
		return false
	}

	f.focus = -1
	f.age = 0
	delta := in.Point.Sub(f.pan.start)
	bar := f.pan.bar
	if f.pan.thumb {
		delta = image.Pt(bar.Position-bar.Drag(delta.X), 0)
	}
	if f.Screen == screens.Research {
		f.Tree.Offset = max(0, min(bar.Limit, bar.Position-delta.X))
	} else {
		f.Board = f.pan.board.Pan(delta).Fit(f.Player().Research)
	}
	return true
}
