package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Clips draw a single frame without advancing time. Rewinding must reproduce
// the same particles and poses as playing forward to that frame.
type Clip struct {
	Name               string
	Frames, Hold, Size int // Hold is the number of 60 Hz ticks per source frame.
	draw               func(Renderer, *ebiten.Image, int, int)
}

type Gallery struct {
	Clips                             []Clip
	Index, Frame, Speed, Size, Ground int
	Paused                            bool
	phase                             int // quarter ticks within a source frame
}

var rates = [...]int{4, 8, 1, 2}
var sizes = [...]int{16, 24, 32, 48, 84, 128, 256, 330, 476}
var grounds = [...]string{"arcadeBlue", "navyBlue", "light", "checker"}

func (g Gallery) Current() Clip { return g.Clips[g.Index] }
func (g Gallery) Pixels() int {
	if g.Size == 0 {
		return g.Current().Size
	}
	return sizes[g.Size-1]
}
func (g Gallery) Rate() string       { return fmt.Sprintf("%g×", float64(rates[g.Speed])/4) }
func (g Gallery) Background() string { return grounds[g.Ground] }
func (g *Gallery) Tick() {
	if g.Paused {
		return
	}
	g.phase += rates[g.Speed]
	duration := 4 * g.Current().Hold
	g.Frame = (g.Frame + g.phase/duration) % g.Current().Frames
	g.phase %= duration
}
func (g *Gallery) Select(i int) {
	g.Index = i
	g.Frame, g.phase, g.Size = 0, 0, 0
}
func (g *Gallery) Control(id string) bool {
	switch id {
	case "anim-play":
		g.Paused = !g.Paused
	case "anim-replay":
		g.Frame, g.phase, g.Paused = 0, 0, false
	case "anim-prev", "anim-next":
		delta := 1
		if id == "anim-prev" {
			delta = -1
		}
		n := g.Current().Frames
		g.Frame, g.phase, g.Paused = (g.Frame+n+delta)%n, 0, true
	case "anim-rate":
		g.Speed = (g.Speed + 1) % len(rates)
	case "anim-bg":
		g.Ground = (g.Ground + 1) % len(grounds)
	case "anim-smaller", "anim-larger":
		delta := 1
		if id == "anim-smaller" {
			delta = -1
		}
		idx, exact := slices.BinarySearch(sizes[:], g.Pixels())
		if !exact && delta > 0 {
			idx--
		}
		g.Size = 1 + (idx+delta+len(sizes))%len(sizes)
	default:
		return false
	}
	return true
}

var stage = image.Rect(560, 80, 1860, 800)

func (r Renderer) DrawGallery(dst *ebiten.Image, g Gallery) {
	dst.Fill(navy)
	vector.FillRect(dst, 0, 0, 510, Height, panel, false)
	area := dst.SubImage(stage).(*ebiten.Image)
	previewGround(area, stage, g.Ground)
	vector.StrokeRect(dst, 558, 78, 1304, 724, 4, color.RGBA{68, 111, 164, 255}, false)
	c := g.Current()
	c.draw(r, area, g.Frame, g.Pixels())
	pill(dst, image.Rect(560, 810, 1860, 822), panel)
	end := 560 + 12 + 1288*(g.Frame+1)/c.Frames
	pill(dst, image.Rect(560, 810, end, 822), gold)
}

func previewGround(area *ebiten.Image, stage image.Rectangle, ground int) {
	area.Fill([]color.RGBA{blue, navy, white, {206, 216, 231, 255}}[ground])
	if grounds[ground] == "checker" {
		for y := stage.Min.Y; y < stage.Max.Y; y += 40 {
			for x := stage.Min.X + 40*((y-stage.Min.Y)/40%2); x < stage.Max.X; x += 80 {
				vector.FillRect(area, float32(x), float32(y), 40, 40, white, false)
			}
		}
	}
}

func center(dst *ebiten.Image) (float32, float32) {
	b := dst.Bounds()
	return float32(b.Min.X+b.Max.X) / 2, float32(b.Min.Y+b.Max.Y) / 2
}

func sprite(dst, src *ebiten.Image, x, y, size, angle float64) {
	b := src.Bounds()
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	scale := size / float64(max(b.Dx(), b.Dy()))
	op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Rotate(angle)
	op.GeoM.Translate(x, y)
	dst.DrawImage(src, op)
}

func sequence(name string, frames []*ebiten.Image) Clip {
	return Clip{name, len(frames), 6, 256, func(_ Renderer, dst *ebiten.Image, i, size int) {
		x, y := center(dst)
		sprite(dst, frames[i], float64(x), float64(y), float64(size), 0)
	}}
}

func rain(name string, frames []*ebiten.Image, tiny *ebiten.Image) Clip {
	return Clip{name, 180, 1, 48, func(_ Renderer, dst *ebiten.Image, i, size int) {
		b := dst.Bounds()
		for j := 0; j < 54; j++ {
			d := float64(size) * (.4 + .6*float64(j%7)/6)
			// Rotation restarts only when this coin is outside the stage.
			age := (i + j*47) % 180
			t := float64(age) / 180
			y := float64(b.Min.Y) - d + t*(.4+.6*t)*(float64(b.Dy())+2*d)
			x := float64(b.Min.X+(j*379)%b.Dx()) + math.Sin(6*t+float64(j))*d
			img := frames[(age/(3+j%4)+j)%len(frames)]
			if d <= 24 && j%2 == 0 {
				img = tiny
			}
			sprite(dst, img, x, y, d, float64(j)+t*4)
		}
	}}
}

func tokenBloom(name string, hero, tiny *ebiten.Image) Clip {
	return Clip{name, 90, 1, 476, func(renderer Renderer, dst *ebiten.Image, i, size int) {
		cx, cy := center(dst)
		s := float32(size) / 476
		x, y, r := bloomPose(pop(float64(i)/25), cx, cy+55*s, s)
		if hero == nil {
			renderer.icon(dst, "slop-token", x, y, 2*r)
			return
		}
		img := hero
		if size <= 32 {
			img = tiny
		}
		sprite(dst, img, float64(x), float64(y), float64(2*r)/.9, 0)
	}}
}
