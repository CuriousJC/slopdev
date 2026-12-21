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
	ID, Label, Tip    string
	Rect              image.Rectangle
	Primary, Selected bool
	Disabled, Flash   bool
	Kind              string
	Value             int
}

func (b Button) Contains(p image.Point) bool {
	if b.Kind == "technology" {
		// The gaps above the caption and alongside the medallion are pannable.
		d := p.Sub(image.Pt((b.Rect.Min.X+b.Rect.Max.X)/2, b.Rect.Min.Y+70))
		caption := image.Rect(-190, 64, 190, 113)
		return d.X*d.X+d.Y*d.Y <= 70*70 || d.In(image.Rect(43, -66, 137, -16)) || d.In(caption)
	}
	if b.Kind != "" {
		return p.In(b.Rect)
	}
	r := b.Rect.Dy() / 2
	dx := p.X - max(b.Rect.Min.X+r, min(p.X, b.Rect.Max.X-r))
	dy := p.Y - b.Rect.Min.Y - r
	return dx*dx+dy*dy <= r*r
}

type Cell struct {
	Text   string
	X, Y   int
	Active bool
}

type Page struct {
	Cells              []Cell
	Credits            bool
	Buttons            []Button
	Labels             []Label
	Modal, Wide, Front bool
}
type Label struct {
	Value             string
	X, Y, Size, Limit int
	Gold              bool
}

func (p *Page) Add(id, label string, x, y, w, h int, primary bool, tip string) {
	kind := ""
	if label == "" {
		kind = "icon"
	}
	p.Buttons = append(p.Buttons, Button{ID: id, Label: label, Tip: tip, Rect: image.Rect(x-w/2, y-h/2, x+w/2, y+h/2), Primary: primary, Kind: kind})
}
func (p *Page) Toggle(id string, x, y int, on bool) {
	p.Buttons = append(p.Buttons, Button{ID: id, Rect: image.Rect(x-24, y-24, x+24, y+24), Kind: "toggle", Selected: on})
}
func (p *Page) Slider(id string, x, y, v int, muted bool) {
	p.Buttons = append(p.Buttons, Button{ID: id, Rect: image.Rect(x-230, y-28, x+230, y+28), Kind: "slider", Value: v, Selected: !muted})
}

func (p *Page) Say(s string, x, y, size, limit int, gold bool) {
	p.Labels = append(p.Labels, Label{s, x, y, size, limit, gold})
}

func (p Page) Hit(pt image.Point) int {
	for i := len(p.Buttons) - 1; i >= 0; i-- {
		if p.Buttons[i].Contains(pt) {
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
	Spins map[string][6]*ebiten.Image
	Art   *ebiten.Image
	Icons map[string]*ebiten.Image
	Font  *text.GoTextFaceSource
}

func (r Renderer) print(dst *ebiten.Image, l Label, c color.RGBA) {
	f := &text.GoTextFace{Source: r.Font, Size: float64(l.Size)}
	f.SetVariation(text.MustParseTag("wght"), 700)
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

func (r Renderer) Background(dst *ebiten.Image, header, front bool) {
	dst.Fill(navy)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	scale := float64(Width) / float64(r.Art.Bounds().Dx())
	op.GeoM.Scale(scale, scale)
	if front {
		dst.DrawImage(r.Art, op)
		// Fade the lower edge of the capsule into the menu and footer.
		for y := 330; y < Height; y += 5 {
			alpha := min(255, (y-330)*255/570)
			vector.FillRect(dst, 0, float32(y), Width, 5, color.NRGBA{R: navy.R, G: navy.G, B: navy.B, A: uint8(alpha)}, false)
		}
		return
	}
	if header {
		op.GeoM.Translate(0, 90)
	}
	dst.DrawImage(r.Art, op)
	vector.FillRect(dst, 0, 810, Width, 270, navy, false)
	vector.FillRect(dst, 0, 810, Width, 6, blue, false)
}

func (r Renderer) Draw(dst *ebiten.Image, p Page, focus int, held, debug bool) {
	if p.Wide {
		dst.Fill(navy)
		vector.FillRect(dst, 660, 48, 1200, 984, panel, false)
		vector.FillRect(dst, 660, 48, 6, 984, blue, false)
	} else if p.Modal {
		vector.FillRect(dst, 0, 0, Width, Height, color.RGBA{8, 19, 38, 204}, false)
		vector.FillRect(dst, 321, 91, 1278, 898, blue, false)
		vector.FillRect(dst, 328, 98, 1264, 884, navy, false)
	}
	if p.Credits {
		for i, key := range []string{"rainbow", "vitae"} {
			icon := r.Icons[key]
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Scale(34/float64(icon.Bounds().Dx()), 34/float64(icon.Bounds().Dy()))
			op.GeoM.Translate(float64(747+i*520), 252)
			dst.DrawImage(icon, op)
		}
	}
	for _, cell := range p.Cells {
		box := image.Rect(cell.X-38, cell.Y-44, cell.X+38, cell.Y+44)
		border := blue
		if cell.Active {
			border = gold
		}
		vector.FillRect(dst, float32(box.Min.X), float32(box.Min.Y), 76, 88, border, true)
		vector.FillRect(dst, float32(box.Min.X+4), float32(box.Min.Y+4), 68, 80, panel, true)
		r.print(dst, Label{cell.Text, cell.X, cell.Y, 46, 62, false}, white)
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
		if b.ID == "sling" || b.Kind == "technology" || b.Kind == "worker" {
			// Drawn with the gameplay view.
		} else if b.Kind == "studio-tab" || b.Kind == "gear" {
			r.studioControl(dst, b, i == focus)
		} else if b.Kind != "" {
			r.control(dst, b, i == focus)
		} else {
			fill, ink, shade := panel, white, color.RGBA{7, 19, 44, 255}
			if p.Wide && box.Min.X > 660 {
				fill = navy
			}
			if b.Selected {
				fill = blue
			}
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
			if b.Disabled {
				fill, ink, shade = panel, color.RGBA{126, 147, 177, 255}, navy
			}
			if b.Flash {
				fill, ink = gold, navy
			}
			pill(dst, box.Add(image.Pt(0, 8)), shade)
			if i == focus && held {
				box = box.Add(image.Pt(0, 6))
			}
			pill(dst, box, fill)
			center := box.Min.Add(box.Max).Div(2)
			r.print(dst, Label{b.Label, center.X, center.Y, max(26, box.Dy()*43/100), box.Dx() - min(58, box.Dx()/3), false}, ink)
		}
		if debug {
			center := box.Min.Add(box.Max).Div(2)
			vector.StrokeRect(dst, float32(box.Min.X), float32(box.Min.Y), float32(box.Dx()), float32(box.Dy()), 3, gold, false)
			r.print(dst, Label{b.ID, center.X, box.Min.Y - 16, 24, box.Dx(), false}, gold)
		}
	}
}

// Keep a focused control's tooltip inside the canvas.
func (r Renderer) Tooltip(dst *ebiten.Image, b Button, y int) {
	x := max(500, min(Width-500, (b.Rect.Min.X+b.Rect.Max.X)/2))
	if y+42 > b.Rect.Min.Y && y-42 < b.Rect.Max.Y {
		y = b.Rect.Max.Y + 67
	}
	y = max(48, min(Height-48, y))
	pill(dst, image.Rect(x-480, y-37, x+480, y+37), navy)
	r.print(dst, Label{b.Tip, x, y, 34, 880, false}, gold)
}

func (r Renderer) Notice(dst *ebiten.Image, s string, y int) {
	pill(dst, image.Rect(480, y-37, 1440, y+37), navy)
	r.print(dst, Label{s, 960, y, 34, 860, false}, gold)
}

func Bar(dst *ebiten.Image) {
	vector.FillRect(dst, 0, 0, Width, 126, navy, false)
	vector.FillRect(dst, 0, 126, Width, 5, blue, false)
}

func (r Renderer) control(dst *ebiten.Image, b Button, focus bool) {
	box := b.Rect
	x, y, w, h := float32(box.Min.X), float32(box.Min.Y), float32(box.Dx()), float32(box.Dy())
	if focus {
		vector.StrokeRect(dst, x-5, y-5, w+10, h+10, 4, white, true)
	}
	switch b.Kind {
	case "icon":
		fill := panel
		if focus {
			fill = blue
		}
		vector.FillRect(dst, x, y, w, h, fill, false)
		icon := r.Icons[b.ID]
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(48/float64(icon.Bounds().Dx()), 48/float64(icon.Bounds().Dy()))
		op.GeoM.Translate(float64(x+10), float64(y+10))
		dst.DrawImage(icon, op)
	case "toggle":
		vector.FillRect(dst, x, y, w, h, navy, false)
		vector.StrokeRect(dst, x, y, w, h, 3, blue, true)
		if b.Selected {
			vector.StrokeLine(dst, x+9, y+24, x+20, y+35, 6, gold, true)
			vector.StrokeLine(dst, x+20, y+35, x+40, y+11, 6, gold, true)
		}
	case "slider":
		c := gold
		if !b.Selected {
			c = color.RGBA{120, 147, 180, 255}
		}
		y += h / 2
		level := w * float32(b.Value) / 100
		vector.FillRect(dst, x, y-7, w, 14, navy, false)
		vector.FillRect(dst, x, y-7, level, 14, c, false)
		vector.FillCircle(dst, x+level, y, 17, c, true)
	}
}

// The crash screen never reads the studio artwork or the failed scene.
func (r Renderer) DrawFault(dst *ebiten.Image, p Page, focus int) {
	dst.Fill(navy)
	r.Draw(dst, p, focus, false, false)
}
