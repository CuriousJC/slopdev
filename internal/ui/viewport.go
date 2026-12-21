package ui

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The track stays clear of the gear and the purchase button on both tabs.
var ScrollTrack = image.Rect(90, 1035, 1720, 1077)

type Scrollbar struct {
	Position, Limit int
}

func (s Scrollbar) Thumb() image.Rectangle {
	track := ScrollTrack
	width := max(64, track.Dx()*Width/(Width+s.Limit))
	left := track.Min.X
	if s.Limit > 0 {
		left += (track.Dx() - width) * s.Position / s.Limit
	}
	return image.Rect(left, track.Min.Y, left+width, track.Max.Y)
}

func (s Scrollbar) Drag(dx int) int {
	if dx == 0 {
		return s.Position
	}
	travel := ScrollTrack.Dx() - s.Thumb().Dx()
	if travel <= 0 {
		return 0
	}
	thumb := s.Thumb()
	if thumb.Min.X+dx <= ScrollTrack.Min.X {
		return 0
	}
	if thumb.Max.X+dx >= ScrollTrack.Max.X {
		return s.Limit
	}
	return max(0, min(s.Limit, s.Position+dx*s.Limit/travel))
}

func (s Scrollbar) Draw(dst *ebiten.Image) {
	if s.Limit == 0 {
		return
	}
	track, thumb := ScrollTrack, s.Thumb()
	track.Min.Y += 11
	track.Max.Y -= 11
	thumb.Min.Y += 8
	thumb.Max.Y -= 8
	pill(dst, track, color.RGBA{7, 24, 55, 255})
	pill(dst, thumb, color.RGBA{91, 218, 255, 255})
	for _, d := range []int{-10, 0, 10} {
		x := (thumb.Min.X+thumb.Max.X)/2 + d
		vector.FillRect(dst, float32(x-2), float32(thumb.Min.Y+6), 4, 14, panel, false)
	}
}

// Operations offsets are measured in world pixels from the initial view.
// Keep both primary nodes and their progress bars within reach.
type BoardView struct {
	X, Y               int
	staffed, employees bool
}

func (v BoardView) span() int {
	if v.employees {
		return 1120
	}
	if v.staffed {
		return 1040
	}
	return EngineerGap
}

func (v BoardView) Engineer() image.Point {
	return v.Marketing().Add(image.Pt(v.span(), 0))
}

func (v BoardView) Marketer() image.Point {
	return v.Marketing().Add(image.Pt(v.span()/2, 0))
}

func (v BoardView) travel() int {
	if v.employees {
		return 50
	}
	return (Width - 440 - v.span()) / 2
}

func (v BoardView) Scrollbar() Scrollbar {
	return Scrollbar{v.X + v.travel(), 2 * v.travel()}
}

func (v BoardView) Pan(delta image.Point) BoardView {
	return BoardView{
		staffed: v.staffed, employees: v.employees,
		X: max(-v.travel(), min(v.travel(), v.X-delta.X)),
		Y: max(TileY-750, min(TileY-485, v.Y-delta.Y)),
	}
}

func (v BoardView) Marketing() image.Point { return image.Pt(220+v.travel()-v.X, TileY-v.Y) }
