package ui

import (
	"fmt"
	"image"
	"image/color"
	"strconv"
	"strings"

	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/research"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type TreeView struct {
	Offset   int
	Selected string
	Reveal   bool
}

const ColumnWidth = 470

func (v TreeView) Limit(owned research.Purchases) int {
	last := 0
	for _, n := range research.Tree {
		if v.Reveal || owned.Visible(n) {
			last = max(last, n.Column)
		}
	}
	// Let the player center the newest branch even in a young studio.
	return max(0, 255+last*ColumnWidth-Width/2)
}

// Show brings a partially visible keyboard or controller target into view.
func (v *TreeView) Show(b Button, owned research.Purchases) bool {
	const margin = 24
	delta := min(0, b.Rect.Min.X-margin) + max(0, b.Rect.Max.X+margin-Width)
	if delta == 0 {
		return false
	}
	v.Offset = max(0, min(v.Limit(owned), v.Offset+delta))
	return true
}

// Columns with a fourth row sit closer together.
var crowded = func() map[int]bool {
	m := map[int]bool{}
	for _, n := range research.Tree {
		if n.Row == 3 {
			m[n.Column] = true
		}
	}
	return m
}()

func (v TreeView) center(n research.Node) (int, int) {
	x := 255 + ColumnWidth*n.Column - v.Offset
	if crowded[n.Column] {
		return x, 323 + 184*n.Row
	}
	return x, 340 + 240*n.Row
}

func (v TreeView) Controls(p *Page, player profile.Player, w func(string) string) {
	owned := player.Research
	limit := v.Limit(owned)
	p.Add("tree-left", "<", 500, 168, 96, 64, false, w("earlier"))
	p.Buttons[len(p.Buttons)-1].Disabled = v.Offset == 0
	p.Add("tree-right", ">", 1420, 168, 96, 64, false, w("later"))
	p.Buttons[len(p.Buttons)-1].Disabled = v.Offset == limit
	p.Say(w("research"), 960, 164, 51, 376, false)
	for _, n := range research.Tree {
		x, y := v.center(n)
		if x <= -190 || x >= Width+190 || (!v.Reveal && !owned.Visible(n)) {
			continue
		}
		title := w("tech." + n.ID)
		if !owned.Owned(n.ID) && !owned.Ready(n) && !v.Reveal {
			title = "???"
		}
		p.Add("tech."+n.ID, title, x, y+22, 378, 184, false, "")
		b := &p.Buttons[len(p.Buttons)-1]
		b.Kind = "technology"
		b.Selected = v.Selected == n.ID
	}
	n, ok := research.Find(v.Selected)
	if ok && !owned.Owned(n.ID) && owned.Ready(n) && player.Balance() >= n.Cost && player.Vibes() >= n.Vibes {
		x, y := v.center(n)
		if x >= 190 && x <= Width-190 {
			label := fmt.Sprintf(w("treeBuy"), n.Cost)
			if n.Vibes > 0 {
				label = fmt.Sprintf(w("buyBoth"), n.Cost, n.Vibes)
			}
			p.Add("tree-buy", label, x, y+88, 380, 50, false, w("buyTip"))
			p.Buttons[len(p.Buttons)-1].Selected = true
		}
	}
}

func (r Renderer) DrawTree(dst *ebiten.Image, p Page, v TreeView, owned research.Purchases, focus int) {
	Scrollbar{v.Offset, v.Limit(owned)}.Draw(dst)
	// Keep the incoming and outgoing parts of routes at the viewport edges.
	for _, n := range research.Tree {
		if !v.Reveal && !owned.Visible(n) {
			continue
		}
		x, y := v.center(n)
		for _, id := range n.Requires {
			parent, _ := research.Find(id)
			px, py := v.center(parent)
			if x < 0 || px > Width {
				continue
			}
			c := color.RGBA{70, 165, 213, 255}
			if owned.Owned(id) {
				c = gold
			}
			// Leave both medallions horizontally so the route avoids the captions.
			for _, stroke := range []struct {
				width float32
				ink   color.RGBA
			}{{15, navy}, {6, c}} {
				a, b := float32(px+151), float32(x-151)
				vector.StrokeLine(dst, float32(px), float32(py), a, float32(py), stroke.width, stroke.ink, true)
				vector.StrokeLine(dst, a, float32(py), b, float32(y), stroke.width, stroke.ink, true)
				vector.StrokeLine(dst, b, float32(y), float32(x), float32(y), stroke.width, stroke.ink, true)
				vector.FillCircle(dst, a, float32(py), stroke.width/2, stroke.ink, true)
				vector.FillCircle(dst, b, float32(y), stroke.width/2, stroke.ink, true)
			}
		}
	}
	for i, b := range p.Buttons {
		if b.Kind != "technology" {
			continue
		}
		n, _ := research.Find(strings.TrimPrefix(b.ID, "tech."))
		x, y := v.center(n)
		done, ready := owned.Owned(n.ID), owned.Ready(n)
		hidden := !done && !ready && !v.Reveal
		role, _ := research.Unlocks(n.ID)
		id := role.Art
		if !hidden && r.Icons[id] != nil {
			if i == focus {
				vector.FillCircle(dst, float32(x), float32(y), 80, white, true)
			}
			if b.Selected {
				vector.FillCircle(dst, float32(x), float32(y), 74, gold, true)
			}
			r.icon(dst, id, float32(x), float32(y), 132)
		} else {
			drawBadge(dst, float32(x), float32(y), n.Kind, hidden, b.Selected, i == focus)
		}
		badge := image.Rect(x+43, y-66, x+137, y-16)
		pill(dst, badge, navy)
		switch {
		case done:
			vector.StrokeLine(dst, float32(x+72), float32(y-41), float32(x+85), float32(y-28), 9, mint, true)
			vector.StrokeLine(dst, float32(x+82), float32(y-28), float32(x+108), float32(y-54), 9, mint, true)
		case !ready && !v.Reveal:
			r.print(dst, Label{"?", x + 90, y - 42, 34, 74, false}, white)
		default:
			if n.Vibes > 0 {
				pill(dst, image.Rect(x-137, y-66, x-43, y-16), navy)
				r.icon(dst, "vibe-token", float32(x-110), float32(y-41), 40)
				r.print(dst, Label{strconv.Itoa(n.Vibes), x - 72, y - 42, 32, 44, false}, white)
			}
			r.icon(dst, "slop-token", float32(x+70), float32(y-41), 40)
			r.print(dst, Label{strconv.Itoa(n.Cost), x + 109, y - 42, 32, 44, false}, gold)
		}
		box := image.Rect(x-190, y+64, x+190, y+113)
		ink := white
		if done {
			ink = mint
		} else if !ready {
			ink = color.RGBA{149, 180, 218, 255}
		}
		pill(dst, box, navy)
		r.print(dst, Label{b.Label, x, (box.Min.Y + box.Max.Y) / 2, 30, box.Dx() - 24, false}, ink)
	}
}

var mint = color.RGBA{99, 255, 165, 255}

func drawBadge(dst *ebiten.Image, x, y float32, kind string, hidden, selected, focused bool) {
	rim := color.RGBA{255, 144, 28, 255}
	switch kind {
	case "human":
		rim = color.RGBA{62, 185, 255, 255}
	case "server", "orbit":
		rim = color.RGBA{197, 128, 255, 255}
	case "robot":
		rim = color.RGBA{204, 225, 239, 255}
	}
	dot := func(dx, dy, size float32, c color.RGBA) { vector.FillCircle(dst, x+dx, y+dy, size, c, true) }
	rect := func(dx, dy, w, h float32, c color.RGBA) { vector.FillRect(dst, x+dx, y+dy, w, h, c, false) }
	if focused {
		dot(0, 0, 80, white)
	}
	if selected {
		dot(0, 0, 75, gold)
	}
	if hidden {
		rim = panel
	}
	dot(0, 4, 69, navy)
	dot(0, 0, 65, navy)
	dot(0, 0, 60, rim)
	dot(0, 0, 52, panel)
	if hidden {
		switch kind {
		case "robot", "server", "chip":
			rect(-33, -33, 66, 66, navy)
		case "human":
			dot(0, -6, 32, navy)
			rect(-29, 13, 58, 21, navy)
		case "orbit":
			dot(0, 0, 33, navy)
			vector.StrokeLine(dst, x-43, y+17, x+43, y-17, 8, navy, true)
		default:
			dot(0, 0, 40, navy)
			for _, d := range []float32{-1, 1} {
				dot(26*d, -24, 15, navy)
			}
		}
		return
	}
	switch kind {
	case "pig":
		pig(dst, x, y, 39)
	case "human":
		dot(0, 26, 22, navy)
		rect(-13, 8, 26, 29, white)
		dot(0, -9, 33, gold)
		for _, d := range []float32{-1, 1} {
			dot(d*13, -9, 5, navy)
		}
		rect(-9, 4, 18, 5, navy)
		rect(-32, -34, 64, 13, navy)
		rect(-21, -49, 42, 19, navy)
		rect(-5, 26, 10, 15, rim)
	case "server":
		for _, dy := range []float32{-24, 0, 24} {
			rect(-32, dy-9, 64, 18, white)
			rect(-26, dy-4, 29, 8, navy)
			dot(21, dy, 5, rim)
		}
	case "orbit":
		dot(0, 0, 32, rim)
		dot(-8, -7, 21, gold)
		vector.StrokeLine(dst, x-43, y+17, x+43, y-17, 8, white, true)
		dot(31, 23, 6, gold)
	case "chip":
		for _, d := range []float32{-20, 0, 20} {
			rect(d-3, -40, 6, 80, gold)
			rect(-40, d-3, 80, 6, gold)
		}
		rect(-32, -32, 64, 64, rim)
		rect(-27, -27, 54, 54, navy)
		pig(dst, x, y, 21)
	case "robot":
		rect(-4, -41, 8, 22, rim)
		dot(0, -41, 7, gold)
		rect(-38, -25, 76, 54, rim)
		rect(-31, -17, 62, 22, navy)
		for _, d := range []float32{-1, 1} {
			dot(16*d, -6, 6, mint)
			dot(8*d, 17, 4, navy)
		}
	}
}
