package ui

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	TileX       = 685
	TileY       = 620
	TileSize    = 330
	firstSale   = profile.ClicksPerSale
	saleArrival = 42
	arrival     = 64
)

// Opening holds presentation clocks only. The profile owns earnings and purchases.
type Opening struct {
	bloom, sale, spin                float64
	VibeAge                          int
	punchline                        int
	bill, billAge, income, incomeAge int
	flights                          []flight
	payout                           int
}

func NewOpening(clicks int) Opening {
	o := Opening{sale: 120}
	if clicks > 0 {
		o.bloom = 30
	}
	return o
}

type flight struct {
	age    float64
	payout int
}

func (o *Opening) Click(clicks, payout int) {
	o.bloom = 30
	switch {
	case clicks%firstSale == 0:
		o.Sale(clicks == firstSale, payout)
	case clicks == firstSale+1:
		o.punchline = 120
		o.SettleSale()
	}
}
func (o *Opening) Sale(first bool, payout int) {
	o.sale = 20
	if first {
		o.sale = 0
	}
	o.payout = payout
	o.flights = append(o.flights, flight{o.sale, payout})
}

func (o *Opening) SettleSale() {
	o.sale = max(arrival, o.sale)
	o.flights = nil
}

func (o *Opening) Payment(amount int) {
	o.bill, o.billAge = amount, 100
	o.SettleSale()
}
func (o *Opening) ResearchIncome(amount int) {
	o.income, o.incomeAge = amount, 90
}

func (o *Opening) Tick(speed int) {
	o.VibeAge = max(0, o.VibeAge-1)
	o.billAge = max(0, o.billAge-1)
	o.incomeAge = max(0, o.incomeAge-1)
	step := 1 + float64(speed)/2
	o.spin = math.Mod(o.spin+step, 180)
	o.bloom = min(30, o.bloom+step)
	o.sale = min(120, o.sale+step)
	active := o.flights[:0]
	for _, f := range o.flights {
		f.age += step
		if f.age < arrival {
			active = append(active, f)
		}
	}
	o.flights = active
	o.punchline = max(0, o.punchline-1)
}

func pop(t float64) float32 {
	t = min(1, max(0, t)) - 1
	return float32(1 + 2.7*t*t*t + 1.7*t*t)
}

func (r Renderer) Studio(dst *ebiten.Image, p Page, o Opening, board BoardView, player profile.Player, operations, reduced bool, focus int, held bool, w func(string) string) {
	dst.Fill(navy)
	for y := 90; y < Height; y += 4 {
		t := float64(y-90) / (Height - 90)
		vector.FillRect(dst, 0, float32(y), Width, 4, color.RGBA{14, uint8(153 - 57*t), uint8(250 - 43*t), 255}, false)
	}
	for y := 92 + (24-board.Y%56+56)%56; y < Height; y += 56 {
		for x := (28 - board.X%56 + 56) % 56; x < Width; x += 56 {
			vector.FillCircle(dst, float32(x), float32(y), 2.5, color.RGBA{62, 143, 208, 255}, true)
		}
	}
	if reduced {
		o.bloom = 30
		o.SettleSale()
	}
	tile := board.Marketing()
	tx, ty := float32(tile.X), float32(tile.Y)
	clicks := player.Clicks
	sales, balance := clicks/firstSale, player.Balance()
	elapsed := o.sale
	if operations && sales > 0 {
		// Only the first sale draws the routes. Later sales can overlap.
		growth := float64(arrival)
		if sales == 1 {
			growth = elapsed
		}
		wire(dst, tx, ty, 960, 263, 1, growth)
		wire(dst, 735, 215, 98, 215, 1, growth-22)
		for _, f := range o.flights {
			age := f.age
			balance -= f.payout
			if age < saleArrival {
				sales--
				r.delivery(dst, tx, ty, 960, 263, 1, age)
			} else {
				r.delivery(dst, 735, 215, 98, 215, 1, age-22)
			}
		}
	}
	ink := white
	if balance < 0 {
		ink = color.RGBA{255, 110, 118, 255}
	}
	// Leave the payment route below the number.
	r.print(dst, Label{strconv.Itoa(balance), 253, 166, 70, 190, false}, navy)
	r.print(dst, Label{strconv.Itoa(balance), 253, 161, 70, 190, false}, ink)
	r.spinCoin(dst, "slop-token", 98, 189, o.spin, reduced)
	if o.billAge > 0 {
		r.print(dst, Label{"−" + strconv.Itoa(o.bill), 252, 265, 48, 160, false}, color.RGBA{255, 130, 132, 255})
	}
	if !operations && o.incomeAge > 0 {
		r.print(dst, Label{"+" + strconv.Itoa(o.income), 390, 164, 46, 110, false}, mint)
	}
	r.spinCoin(dst, "vibe-token", 1822, 189, o.spin, reduced)
	r.print(dst, Label{strconv.Itoa(player.Vibes()), 1680, 189, 70, 140, false}, white)
	if o.VibeAge > 0 {
		r.print(dst, Label{"+1", 1540, 160, 44, 80, false}, mint)
	}
	if !operations {
		return
	}
	{
		x := 960
		box := image.Rect(x-230, 158, x+230, 272)
		pill(dst, box.Add(image.Pt(0, 8)), color.RGBA{7, 68, 142, 255})
		pill(dst, box.Inset(-4), color.RGBA{97, 214, 255, 255})
		pill(dst, box, navy)
		r.print(dst, Label{w("sales"), x - 70, 215, 43, 250, false}, white)
		r.print(dst, Label{strconv.Itoa(sales), x + 135, 213, 68, 135, false}, gold)
	}
	if clicks == firstSale {
		board.Workers(&p, player, w)
	}
	r.workers(dst, p, player, focus, board, o.spin, reduced, w)
	if o.billAge > 0 {
		charge := func(at image.Point, cost int) {
			pill(dst, image.Rect(-54, -240, 54, -180).Add(at), color.RGBA{206, 34, 58, 255})
			r.print(dst, Label{"−" + strconv.Itoa(cost), at.X, at.Y - 211, 37, 95, false}, white)
		}
		charge(board.Engineer(), player.Agents.Count("builder")*profile.Builder.Upkeep)
		if n := player.Agents.Count("marketing"); n > 0 {
			charge(board.Marketer(), n*profile.Marketer.Upkeep)
		}
		for _, b := range p.Buttons {
			id := strings.TrimPrefix(b.ID, "role.")
			if job, ok := profile.JobFor(id); ok && id != "marketing" && player.Agents.Count(id) > 0 {
				charge(board.Support(id).Add(image.Pt(0, 99)), player.Agents.Count(id)*job.Upkeep)
			}
		}
	}
	active := focus >= 0 && p.Buttons[focus].ID == "sling"
	scale := pop(o.bloom / 24)
	if held && active && !reduced {
		scale *= .95
	}
	r.medallion(dst, tx, ty, scale, active && clicks != firstSale, w("button"))
	if scale > .2 {
		count := clicks % firstSale
		if clicks > 0 && count == 0 && (player.Agents.Count("marketing") == 0 || elapsed < saleArrival) {
			count = firstSale
		}
		pill(dst, image.Rect(-180, 206, 180, 256).Add(tile), navy)
		track := image.Rect(-171, 216, 171, 246).Add(tile)
		pill(dst, track, panel)
		if count > 0 {
			track.Max.X = track.Min.X + track.Dx()*count/firstSale
			pill(dst, track, mint)
		}
	}
	if clicks != firstSale {
		board.Scrollbar().Draw(dst)
	}
	if clicks < firstSale {
		cx := 1650
		if tile.X > TileX {
			cx = 270
		}
		r.icon(dst, "guide", float32(cx), 720, 230)
		bubble := image.Rect(cx-248, 344, cx+248, 550)
		pill(dst, bubble, navy)
		pill(dst, bubble.Inset(7), white)
		vector.FillCircle(dst, float32(cx+35), 547, 19, white, true)
		vector.FillCircle(dst, float32(cx+13), 581, 10, white, true)
		for i, line := range strings.Split(w("greeting"), "\n") {
			r.print(dst, Label{line, cx, 422 + i*50, 34, 455, false}, navy)
		}
	} else if clicks == firstSale && elapsed >= arrival {
		t := pop((elapsed - arrival) / 25)
		if reduced {
			t = 1
		}
		vector.FillRect(dst, 0, 90, Width, Height-90, color.NRGBA{5, 21, 57, uint8(205 * t)}, false)
		x, y, radius := float32(98)+(TileX-98)*t, float32(195)+(602-195)*t, 60+178*t
		r.icon(dst, "slop-token", x, y, 2*radius)
		if t >= .98 {
			pill(dst, image.Rect(921, 364, 1839, 858), navy)
			r.print(dst, Label{w("reward"), 1380, 437, 48, 810, false}, gold)
			for i, line := range strings.Split(w("debt"), "\n") {
				r.print(dst, Label{line, 1380, 531 + i*54, 40, 825, false}, white)
			}
			pill(dst, image.Rect(1140, 735, 1620, 819), gold)
			r.print(dst, Label{w("again"), 1380, 777, 37, 430, false}, navy)
		}
	} else if o.punchline > 0 {
		alpha := uint8(255 * o.punchline / 120)
		x := 1390
		if tile.X > TileX {
			x = 510
		}
		r.print(dst, Label{w("puppet"), x, 337, 39, 640, false}, color.RGBA{alpha, alpha, alpha, alpha})
	}
	if sales > 0 && elapsed >= arrival && elapsed < arrival+55 {
		y := 322
		if !reduced {
			y -= int(elapsed - arrival)
		}
		r.print(dst, Label{"+" + strconv.Itoa(o.payout), 104, y + 4, 57, 150, false}, navy)
		r.print(dst, Label{"+" + strconv.Itoa(o.payout), 104, y, 57, 150, false}, color.RGBA{69, 239, 114, 255})
	}
}

func (r Renderer) studioControl(dst *ebiten.Image, b Button, focus bool) {
	box := b.Rect
	c := box.Min.Add(box.Max).Div(2)
	x, y := float32(c.X), float32(c.Y)
	if b.Kind == "gear" {
		if focus {
			vector.FillCircle(dst, x, y, 49, white, true)
		}
		vector.FillCircle(dst, x, y, 44, navy, true)
		r.icon(dst, "options", x, y, 88)
		return
	}
	fill := panel
	if b.Selected {
		fill = color.RGBA{14, 153, 250, 255}
	}
	left, top, width := float32(box.Min.X), float32(box.Min.Y), float32(box.Dx())
	for _, edge := range []float32{left + 18, left + width - 18} {
		vector.FillCircle(dst, edge, top+18, 18, fill, true)
	}
	vector.FillRect(dst, left+18, top, width-36, 18, fill, false)
	vector.FillRect(dst, left, top+18, width, float32(box.Dy()-18), fill, false)
	if focus {
		pill(dst, image.Rect(c.X-78, box.Max.Y-9, c.X+78, box.Max.Y-3), gold)
	}
	r.print(dst, Label{b.Label, c.X, c.Y, 34, box.Dx() - 30, false}, white)
}

func bloomPose(t, cx, cy, scale float32) (float32, float32, float32) {
	return cx - 448*(1-t)*scale, cy - 370*(1-t)*scale, (42 + 196*t) * scale
}

func wire(dst *ebiten.Image, sx, sy, x, y, scale float32, age float64) {
	if age < 0 {
		return
	}
	point := func(t float32) (float32, float32) { return sx + (x-sx)*t, sy + (y-sy)*t }
	ex, ey := point(float32(min(1, age/20)))
	vector.StrokeLine(dst, sx, sy, ex, ey, 24*scale, navy, true)
	vector.StrokeLine(dst, sx, sy, ex, ey, 10*scale, color.RGBA{89, 244, 255, 255}, true)
}
func (r Renderer) delivery(dst *ebiten.Image, sx, sy, x, y, scale float32, age float64) {
	if age >= 20 && age < saleArrival {
		t := float32((age - 20) / (saleArrival - 20))
		bx, by := sx+(x-sx)*t, sy+(y-sy)*t
		vector.FillCircle(dst, bx, by, 34*scale, color.NRGBA{255, 231, 61, 110}, true)
		r.icon(dst, "slop-token", bx, by, 56*scale)
	}
}

func (r Renderer) medallion(dst *ebiten.Image, cx, cy, s float32, focus bool, label string) {
	if s <= 0 {
		return
	}
	if focus {
		vector.FillCircle(dst, cx, cy, 176*s, white, true)
	}
	r.icon(dst, "marketing", cx, cy, 330*s)
	r.nodeLabel(dst, cx, cy, s, label)
}

func (r Renderer) nodeLabel(dst *ebiten.Image, x, y, s float32, label string) {
	if s < .2 {
		return
	}
	c := image.Pt(int(x), int(y+140*s))
	pill(dst, image.Rect(-int(137*s), -int(24*s), int(137*s), int(24*s)).Add(c), navy)
	r.print(dst, Label{label, c.X, c.Y, int(32 * s), int(244 * s), false}, white)
}

func pig(dst *ebiten.Image, x, y, r float32) {
	pink, light, dark, ink := color.RGBA{255, 139, 177, 255}, color.RGBA{255, 196, 209, 255}, color.RGBA{234, 66, 117, 255}, navy
	dot := func(dx, dy, size float32, c color.RGBA) { vector.FillCircle(dst, x+dx*r, y+dy*r, size*r, c, true) }
	for _, d := range []float32{-1, 1} {
		dot(.69*d, -.64, .4, ink)
		dot(.69*d, -.64, .34, pink)
		dot(.69*d, -.64, .23, dark)
	}
	dot(0, 0, 1, ink)
	dot(0, 0, .94, dark)
	dot(0, -.055, .91, pink)
	dot(0, .32, .41, ink)
	dot(0, .53, .17, dark)
	for _, d := range []float32{-1, 1} {
		dot(.46*d, -.23, .155, ink)
		dot(.46*d-.04, -.286, .055, white)
		dot(.69*d, .105, .102, dark)
	}
	dot(0, .09, .395, ink)
	dot(0, .09, .35, light)
	for _, d := range []float32{-1, 1} {
		dot(.145*d, .09, .084, ink)
	}
	dot(-.25, -.69, .083, light)
}
