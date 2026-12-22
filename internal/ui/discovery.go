package ui

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"

	"github.com/curiousjc/slopdev/data"
	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/research"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Discovery struct {
	ID     string
	origin image.Point
	age    float64
}

const burstTicks = 32

func (v TreeView) Celebrate(id string, reduced bool) Discovery {
	n, _ := research.Find(id)
	x, y := v.center(n)
	d := Discovery{ID: id, origin: image.Pt(x, y)}
	if reduced {
		d.age = burstTicks
	}
	return d
}

func (d *Discovery) Tick(speed int, reduced bool) {
	if d.ID == "" {
		return
	}
	if reduced {
		d.age = max(d.age, burstTicks)
	}
	d.age++
	if d.age < burstTicks {
		d.age += float64(speed) / 2
	}
	if d.age >= burstTicks+210 {
		*d = Discovery{}
	}
}

func JobEffect(id string, w func(string) string) string {
	job, _ := profile.JobFor(id)
	if id == "marketing" {
		return fmt.Sprintf(w("beat"), profile.MarketingBeat/60)
	}
	return bonus(job.Build, job.Marketing, w)
}

func bonus(build, marketing int, w func(string) string) string {
	if build == 0 {
		return fmt.Sprintf(w("marketBonus"), marketing)
	}
	if marketing == 0 {
		return fmt.Sprintf(w("buildBonus"), build)
	}
	return fmt.Sprintf(w("hybridBonus"), build, marketing)
}

// Both previews and receipts describe the same applied rules.
func effect(n research.Node, owned research.Purchases, w func(string) string) string {
	if n.ID == "engineering" {
		return w("builderTip")
	}
	if n.ID == "marketing" {
		return fmt.Sprintf(w("hireTip"), profile.MarketingBeat/60, profile.Marketer.Upkeep)
	}
	if role, ok := research.Unlocks(n.ID); ok {
		if role.Pending != "" {
			return fmt.Sprintf(w("addsRole"), w("role."+role.ID))
		}
		return fmt.Sprintf(w("hireRole"), w("role."+role.ID), JobEffect(role.ID, w))
	}
	if len(n.Effects) > 0 {
		return bonus(n.Bonus(data.Build), n.Bonus(data.Marketing), w)
	}
	if n.ID == "end" {
		return w("endEffect")
	}
	var opens []string
	hasChild := false
	for _, child := range research.Tree {
		if !slices.Contains(child.Requires, n.ID) {
			continue
		}
		hasChild = true
		ready := true
		for _, req := range child.Requires {
			if req != n.ID && !owned.Owned(req) {
				ready = false
			}
		}
		if child.ID == "end" && !owned.Owned(n.ID) {
			return w("finalBranch")
		}
		if ready {
			opens = append(opens, w("tech."+child.ID))
		}
	}
	if len(opens) > 0 {
		return fmt.Sprintf(w("opens"), strings.Join(opens, " + "))
	}
	if !hasChild {
		return w("optionalEffect")
	}
	return w("branchProgress")
}

func (r Renderer) card(dst *ebiten.Image, c image.Point, lines []string) {
	h := len(lines)*42 + 32
	box := image.Rect(c.X-370, c.Y-h/2, c.X+370, c.Y+h/2)
	vector.FillRect(dst, float32(box.Min.X-4), float32(box.Min.Y-4), 748, float32(h+8), gold, false)
	vector.FillRect(dst, float32(box.Min.X), float32(box.Min.Y), 740, float32(h), navy, false)
	for i, line := range lines {
		ink, size := white, 30
		if i == 0 {
			ink, size = gold, 36
		} else if i == 1 {
			ink = mint
		}
		r.print(dst, Label{line, c.X, box.Min.Y + 36 + 42*i, size, 694, false}, ink)
	}
}

func (r Renderer) Discovery(dst *ebiten.Image, d Discovery, owned research.Purchases, w func(string) string) {
	if d.ID == "" {
		return
	}
	n, _ := research.Find(d.ID)
	if d.age < burstTicks {
		t := float32(d.age) / burstTicks
		for i := range 18 {
			a := float64(i) * 2.4
			distance := float32(145+i%5*28) * t
			x := float32(d.origin.X) + float32(math.Cos(a))*distance
			y := float32(d.origin.Y) + float32(math.Sin(a))*distance - 195*t + 240*t*t
			metal := "slop-token"
			if n.Vibes > 0 && i%2 == 1 {
				metal = "vibe-token"
			}
			sprite(dst, r.Spins[metal][(i+int(d.age/4))%6], float64(x), float64(y), 2*float64(1-t*t)*float64(17+i%3*6)/footprint, 0)
		}
		return
	}
	r.card(dst, image.Pt(960, 169), []string{w("treeOwned") + "  •  " + w("tech."+n.ID), effect(n, owned, w)})
}

func (r Renderer) GameplayTip(dst *ebiten.Image, b Button, p profile.Player, tree TreeView, w func(string) string) {
	var lines []string
	switch {
	case strings.HasPrefix(b.ID, "tech.") || b.ID == "tree-buy":
		id := strings.TrimPrefix(b.ID, "tech.")
		if b.ID == "tree-buy" {
			id = tree.Selected
		}
		n, ok := research.Find(id)
		if !ok {
			return
		}
		ready := p.Research.Ready(n)
		if !ready && !tree.Reveal {
			lines = []string{w("treeUnknown"), w("treeLocked")}
		} else {
			lines = []string{w("tech." + id), effect(n, p.Research, w), w("about." + id)}
			switch {
			case p.Research.Owned(id):
				lines = append(lines, w("treeOwned"))
			case !ready:
				lines = append(lines, w("treeLocked"))
			case n.Vibes > 0 && (p.Balance() < n.Cost || p.Vibes() < n.Vibes):
				lines = append(lines, fmt.Sprintf(w("needBoth"), max(0, n.Cost-p.Balance()), max(0, n.Vibes-p.Vibes())))
			case p.Balance() < n.Cost:
				lines = append(lines, fmt.Sprintf(w("treeShort"), n.Cost-p.Balance()))
			case b.ID == "tree-buy":
				lines = append(lines, w("buyTip"))
			default:
				lines = append(lines, w("selectTech"))
			}
		}
		if !ready {
			var missing []string
			for _, req := range n.Requires {
				if !p.Research.Owned(req) {
					missing = append(missing, w("tech."+req))
				}
			}
			lines = append(lines, fmt.Sprintf(w("treeRequires"), strings.Join(missing, " + ")))
		}
		// Developers see what a revealed node is still missing.
		if tree.Reveal && n.Pending != "" {
			lines = append(lines, w("unfinished")+": "+n.Pending)
		}
	case b.ID == "balance":
		a := p.Agents
		lines = []string{w("balanceTip"), fmt.Sprintf(w("gross"), a.Gross()), fmt.Sprintf(w("engineerCost"), a.Count("builder")*profile.Builder.Upkeep)}
		for _, id := range research.Roles {
			if count := a.Count(id); count > 0 {
				job, _ := profile.JobFor(id)
				lines = append(lines, fmt.Sprintf(w("workerCost"), w("role."+id), count, count*job.Upkeep))
			}
		}
		status := fmt.Sprintf(w("billTime"), a.SecondsLeft())
		if p.Clicks < 2*profile.ClicksPerSale {
			status = w("grace")
		}
		if a.Paused() {
			status = fmt.Sprintf(w("recover"), a.Bill()-p.Balance())
		}
		lines = append(lines, fmt.Sprintf(w("netRate"), a.Gross()-a.Bill()), status)
	case strings.HasPrefix(b.ID, "role."):
		id := strings.TrimPrefix(b.ID, "role.")
		lines = []string{b.Label, w("roleTip")}
		if job, ok := profile.JobFor(id); ok {
			lines = []string{b.Label, JobEffect(id, w), fmt.Sprintf(w("agentPrice"), p.Agents.HirePrice(id), job.Upkeep)}
			if id == "marketing" {
				lines = append(lines, fmt.Sprintf(w("marketSpeed"), p.MarketingRate()))
			}
		}
	case b.ID == "builder":
		rate := p.BuildRate()
		seconds := (profile.BuildTarget - p.BuildWork + 60*rate - 1) / (60 * rate)
		lines = []string{b.Label, w("builderTip"), fmt.Sprintf(w("buildTime"), p.Built+2, seconds, rate)}
	case b.ID == "sling":
		lines = []string{w("button"), w("manualTip"), fmt.Sprintf(w("payout"), p.Built+1, p.NextPayout())}
	case b.Tip != "":
		lines = []string{b.Tip}
	default:
		return
	}
	if p.Agents.Paused() && (b.ID == "builder" || p.Agents.Count(strings.TrimPrefix(b.ID, "role.")) > 0) {
		lines = append(lines, fmt.Sprintf(w("recover"), p.Agents.Bill()-p.Balance()))
	}
	at := b.Rect.Min.Add(b.Rect.Max).Div(2)
	x := max(384, min(Width-384, at.X))
	h := len(lines)*21 + 16
	y := b.Rect.Max.Y + 20 + h
	if b.Kind == "worker" || b.ID == "sling" {
		y = b.Rect.Max.Y + 105 + h
	}
	if y+h > 1028 {
		y = max(h+8, b.Rect.Min.Y-20-h)
	}
	r.card(dst, image.Pt(x, y), lines)
}

// These counters and bars are informational. They don't intercept drags.
func MeterTip(pt image.Point, board BoardView, ops bool, p profile.Player, w func(string) string) Button {
	regions := []Button{{ID: "balance", Rect: image.Rect(26, 110, 375, 251), Tip: w("balanceTip")}, {Rect: image.Rect(1600, 110, 1895, 251), Tip: w("countTip")}}
	if ops {
		tile := board.Marketing()
		regions = append(regions, Button{Rect: image.Rect(730, 155, 1190, 278), Tip: fmt.Sprintf(w("payout"), p.Built+1, p.NextPayout())},

			Button{ID: "sling", Rect: image.Rect(-180, 205, 180, 257).Add(tile)},
			Button{ID: "builder", Label: w("builder"), Rect: image.Rect(-180, 168, 180, 257).Add(board.Engineer())})
		if board.staffed {
			regions = append(regions, Button{ID: "role.marketing", Label: w("role.marketing"), Rect: image.Rect(-180, 168, 180, 257).Add(board.Marketer())})
		}
	}
	for _, b := range regions {
		if pt.In(b.Rect) {
			return b
		}
	}
	return Button{}
}
