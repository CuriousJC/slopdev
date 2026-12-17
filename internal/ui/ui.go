// Package ui shares geometry between drawing, pointer hits and focus navigation.
package ui

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const Width, Height = 1920, 1080

type Button struct {
	ID, Label, Tip string
	Rect           image.Rectangle
	Primary        bool
}

func (b Button) Contains(p image.Point) bool {
	r := b.Rect.Dy() / 2
	dx := p.X - max(b.Rect.Min.X+r, min(p.X, b.Rect.Max.X-r))
	dy := p.Y - b.Rect.Min.Y - r
	return dx*dx+dy*dy <= r*r
}

type Page struct {
	Buttons []Button
	Labels  []Label
	Modal   bool
}
type Label struct {
	Value             string
	X, Y, Size, Limit int
	Gold              bool
}

func (p *Page) Add(id, label string, x, y, w, h int, primary bool, tip string) {
	p.Buttons = append(p.Buttons, Button{id, label, tip, image.Rect(x-w/2, y-h/2, x+w/2, y+h/2), primary})
}

func (p *Page) Say(s string, x, y, size, limit int, gold bool) {
	p.Labels = append(p.Labels, Label{s, x, y, size, limit, gold})
}

func (p Page) Hit(pt image.Point) int {
	for i, b := range p.Buttons {
		if b.Contains(pt) {
			return i
		}
	}
	return -1
}

func (p Page) Move(i, dx, dy int) int {
	if i < 0 || i >= len(p.Buttons) {
		return 0
	}
	center := func(b Button) image.Point { return b.Rect.Min.Add(b.Rect.Max).Div(2) }
	best, score := i, math.MaxInt
	for j, b := range p.Buttons {
		d := center(b).Sub(center(p.Buttons[i]))
		forward := d.X*dx + d.Y*dy
		side := d.X*dy - d.Y*dx
		if v := forward*forward + 30*side*side; forward > 0 && v < score {
			best, score = j, v
		}
	}
	return best
}

var navy = color.RGBA{16, 38, 75, 255}
var gold = color.RGBA{255, 211, 38, 255}
var blue = color.RGBA{21, 154, 255, 255}
var white = color.RGBA{255, 255, 255, 255}
var panel = color.RGBA{22, 53, 100, 255}

func pill(dst *ebiten.Image, b image.Rectangle, c color.RGBA) {
	r := float32(b.Dy()) / 2
	left, right := float32(b.Min.X)+r, float32(b.Max.X)-r
	vector.FillRect(dst, left, float32(b.Min.Y), right-left, r*2, c, true)
	for _, x := range []float32{left, right} {
		vector.FillCircle(dst, x, float32(b.Min.Y)+r, r, c, true)
	}
}

type Renderer struct {
	Art  *ebiten.Image
	Font *text.GoTextFaceSource
}

func (r Renderer) print(dst *ebiten.Image, l Label, c color.RGBA) {
	f := &text.GoTextFace{Source: r.Font, Size: float64(l.Size)}
	w, _ := text.Measure(l.Value, f, 0)
	if w > float64(l.Limit) {
		f.Size *= float64(l.Limit) / w
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(l.X), float64(l.Y))
	op.PrimaryAlign = text.AlignCenter
	op.SecondaryAlign = text.AlignCenter
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, l.Value, f, op)
}

func (r Renderer) Background(dst *ebiten.Image, header bool) {
	dst.Fill(navy)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	scale := float64(Width) / float64(r.Art.Bounds().Dx())
	op.GeoM.Scale(scale, scale)
	if header {
		op.GeoM.Translate(0, 90)
	}
	dst.DrawImage(r.Art, op)
	vector.FillRect(dst, 0, 810, Width, 270, navy, false)
	vector.FillRect(dst, 0, 810, Width, 6, blue, false)
}

func (r Renderer) Draw(dst *ebiten.Image, p Page, focus int, held, debug bool) {
	if p.Modal {
		vector.FillRect(dst, 0, 0, Width, Height, color.RGBA{8, 19, 38, 204}, false)
		vector.FillRect(dst, 321, 91, 1278, 898, blue, false)
		vector.FillRect(dst, 328, 98, 1264, 884, navy, false)
	}
	for _, l := range p.Labels {
		c := white
		if l.Gold {
			c = gold
		}
		r.print(dst, l, c)
	}
	for i, b := range p.Buttons {
		box := b.Rect
		fill, ink, shade := panel, white, color.RGBA{7, 19, 44, 255}
		if b.Primary {
			fill, ink, shade = gold, navy, color.RGBA{183, 107, 4, 255}
		}
		if i == focus {
			pill(dst, box.Inset(-8).Add(image.Pt(0, 4)), white)
			if b.Primary {
				fill = color.RGBA{255, 229, 95, 255}
			} else {
				fill = blue
			}
		}
		pill(dst, box.Add(image.Pt(0, 8)), shade)
		if i == focus && held {
			box = box.Add(image.Pt(0, 6))
		}
		pill(dst, box, fill)
		center := box.Min.Add(box.Max).Div(2)
		r.print(dst, Label{b.Label, center.X, center.Y, box.Dy() * 43 / 100, box.Dx() - 58, false}, ink)
		if debug {
			vector.StrokeRect(dst, float32(box.Min.X), float32(box.Min.Y), float32(box.Dx()), float32(box.Dy()), 3, gold, false)
			r.print(dst, Label{b.ID, center.X, box.Min.Y - 16, 24, box.Dx(), false}, gold)
		}
	}
}

func (r Renderer) Notice(dst *ebiten.Image, s string, y int) {
	pill(dst, image.Rect(480, y-37, 1440, y+37), navy)
	r.print(dst, Label{s, 960, y, 34, 860, false}, gold)
}

func Bar(dst *ebiten.Image) {
	vector.FillRect(dst, 0, 0, Width, 126, navy, false)
	vector.FillRect(dst, 0, 126, Width, 5, blue, false)
}
