package profile

import "github.com/curiousjc/slopdev/internal/research"

const (
	Minute        = 60 * 60
	MarketingBeat = 10 * 60
	AgentCost     = 1
)

// Keep the income window independent of the bill clock, even during shortages.
// Value fields also let Frame roll a failed purchase back with the player.
type Agents struct {
	Marketers, Spent, Progress, BillTicks              int
	Artists, MeatEngineers, MeatMarketers, MeatArtists int
	Fraction                                           int // hundredths of a marketing tick, including support bonuses
	Clock                                              int
	Income                                             [60]int
}

func (a Agents) valid(p Player, remaining int) bool {
	for id, job := range jobs {
		n := a.Count(id)
		if n < 0 || n > 0 && !p.Research.Owned(id) {
			return false
		}
		if id == "marketing" {
			n-- // first unit included in research
		}
		if n > a.Spent/job.PriceStep {
			return false
		}
	}
	if a.Fraction < 0 || a.Fraction >= 100 || a.Spent < 0 || a.Spent > max(0, remaining) ||
		a.Progress < 0 || a.Progress >= MarketingBeat || a.BillTicks < 0 || a.BillTicks > Minute ||
		a.Clock < 0 || a.Clock >= Minute {
		return false
	}
	for _, amount := range a.Income {
		if amount < 0 {
			return false
		}
	}
	return true
}

func (a Agents) Gross() int {
	sum := 0
	for _, amount := range a.Income {
		sum += amount
	}
	return sum
}

func (a Agents) Paused() bool     { return a.BillTicks == Minute }
func (a Agents) SecondsLeft() int { return (Minute - a.BillTicks + 59) / 60 }

// The opening technology includes a working agent in the purchase price.
func (p *Player) BuyResearch(id string) bool {
	next, ok := p.Research.Buy(id, p.Balance(), p.Vibes())
	if !ok {
		return false
	}
	n, _ := research.Find(id)
	p.VibesSpent += n.Vibes
	p.Research = next
	if id == "marketing" {
		p.Agents.Marketers = 1
	}
	return true
}

func (p *Player) payDue() bool {
	a := &p.Agents
	if !a.Paused() || p.Balance() < a.Bill() {
		return false
	}
	a.Spent += a.Bill()
	a.BillTicks = 0
	return true
}

// Advance one playable tick. Finish funded work before collecting the next
// minute's bill. A missed deadline freezes the team without accumulating debt.
func (p *Player) Advance() (checkpoint bool, payout int) {
	a := &p.Agents
	a.Clock = (a.Clock + 1) % Minute
	if a.Clock%60 == 0 {
		a.Income[a.Clock/60] = 0
	}
	if a.Paused() {
		return p.payDue(), 0
	}
	checkpoint = p.Work()
	if p.Clicks < 2*ClicksPerSale {
		return checkpoint, 0
	}
	a.Fraction += a.Marketers * a.MarketingRate()
	a.Progress += a.Fraction / 100
	a.Fraction %= 100
	for a.Progress >= MarketingBeat {
		a.Progress -= MarketingBeat
		payout += p.Marketing()
	}
	a.BillTicks++
	if a.Paused() {
		p.payDue()
		checkpoint = true
	}
	return checkpoint, payout
}
