package profile

import (
	"maps"

	"github.com/curiousjc/slopdev/data"
	"github.com/curiousjc/slopdev/internal/research"
)

// The same per-unit terms drive previews, hiring, production and payroll.
type Job = data.Worker

// JobFor finds a worker the player can hire. Pending workers have no job yet.
func JobFor(id string) (Job, bool) {
	w, ok := research.Worker(id)
	return w, ok && w.Pending == ""
}

func mustWorker(id string) data.Worker {
	w, ok := research.Worker(id)
	if !ok {
		panic("workers.json: missing " + id)
	}
	return w
}

// Count includes the starting engineer, who belongs to every studio.
func (a Agents) Count(id string) int {
	if id == "builder" {
		return Builder.Included + a.Hired[id]
	}
	return a.Hired[id]
}

// hire copies the map so a failed save can restore the previous player.
func (a *Agents) hire(id string, n int) {
	next := make(map[string]int, len(a.Hired)+1)
	maps.Copy(next, a.Hired)
	next[id] += n
	a.Hired = next
}

// Units supplied with research never raise the price of the next one.
func (a Agents) HirePrice(id string) int {
	w, _ := research.Worker(id)
	return w.PriceStep * (1 + max(0, a.Count(id)-w.Included))
}

func (a Agents) Bill() int {
	bill := 0
	for _, w := range data.Workers {
		bill += a.Count(w.ID) * w.Upkeep
	}
	return bill
}

func (p *Player) Hire(id string) bool {
	a := &p.Agents
	if _, ok := JobFor(id); !ok || !p.Research.Unlocked(id) || a.Paused() {
		return false
	}
	price := a.HirePrice(id)
	if p.Balance() < price {
		return false
	}
	a.Spent += price
	a.hire(id, 1)
	return true
}

// BuildRate and MarketingRate are percentages of base speed.
func (p *Player) BuildRate() int {
	rate := 100 + p.Research.Bonus(data.Build)
	for _, w := range data.Workers {
		rate += p.Agents.Count(w.ID) * w.Build
	}
	return rate
}

func (p *Player) MarketingRate() int {
	rate := 100 + p.Research.Bonus(data.Marketing)
	for _, w := range data.Workers {
		rate += p.Agents.Count(w.ID) * w.Marketing
	}
	return rate
}

func (p *Player) BeatSeconds() int {
	a := p.Agents
	rate := max(1, a.Count("marketing")) * p.MarketingRate() * 60
	return ((MarketingBeat-a.Progress)*100 - a.Fraction + rate - 1) / rate
}
