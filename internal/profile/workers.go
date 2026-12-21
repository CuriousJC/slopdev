package profile

// The same per-unit terms drive previews, hiring, production and payroll.
// Build and Marketing are additive percentage points of base output.
type Job struct {
	PriceStep, Upkeep, Build, Marketing int
}

var jobs = map[string]Job{
	"marketing": {2, AgentCost, 0, 0},
	"artist":    {2, AgentCost, 10, 10},
	"engineer":  {4, 2, 25, 0},
	"marketer":  {4, 2, 0, 25},
	"designer":  {4, 2, 15, 15},
}

func JobFor(id string) (Job, bool) {
	j, ok := jobs[id]
	return j, ok
}

func (a *Agents) headcount(id string) *int {
	switch id {
	case "marketing":
		return &a.Marketers
	case "artist":
		return &a.Artists
	case "engineer":
		return &a.MeatEngineers
	case "marketer":
		return &a.MeatMarketers
	case "designer":
		return &a.MeatArtists
	}
	return nil
}

func (a Agents) Count(id string) int {
	if n := a.headcount(id); n != nil {
		return *n
	}
	return 0
}

func (a Agents) HirePrice(id string) int {
	paid := a.Count(id)
	if id == "marketing" {
		paid-- // first unit was included in research
	}
	return jobs[id].PriceStep * (1 + max(0, paid))
}

func (a Agents) Bill() int {
	bill := AgentCost // starter engineer
	for id, j := range jobs {
		bill += a.Count(id) * j.Upkeep
	}
	return bill
}

func (p *Player) Hire(id string) bool {
	a := &p.Agents
	count := a.headcount(id)
	if count == nil || !p.Research.Owned(id) || a.Paused() {
		return false
	}
	price := a.HirePrice(id)
	if p.Balance() < price {
		return false
	}
	a.Spent += price
	*count++
	return true
}

func (p *Player) BuildRate() int {
	a := &p.Agents
	return p.Research.BuildRate() + a.Artists*jobs["artist"].Build + a.MeatArtists*jobs["designer"].Build + a.MeatEngineers*jobs["engineer"].Build
}

func (a *Agents) MarketingRate() int {
	return 100 + a.Artists*jobs["artist"].Marketing + a.MeatArtists*jobs["designer"].Marketing + a.MeatMarketers*jobs["marketer"].Marketing
}

func (a *Agents) BeatSeconds() int {
	rate := max(1, a.Marketers) * a.MarketingRate() * 60
	return ((MarketingBeat-a.Progress)*100 - a.Fraction + rate - 1) / rate
}
