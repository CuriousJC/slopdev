package profile

import "github.com/curiousjc/slopdev/internal/research"

const Minute = 60 * 60

var (
	Builder  = mustWorker("builder")
	Marketer = mustWorker("marketing")

	// MarketingBeat is ticks per automated click before bonuses.
	MarketingBeat = Marketer.Seconds * 60
)

// Keep the income window independent of the bill clock, even during shortages.
// Hired is keyed by worker ID and replaced on every hire, so Frame can roll a
// failed purchase back with the player.
type Agents struct {
	Hired                      map[string]int `json:",omitempty"`
	Spent, Progress, BillTicks int
	Fraction                   int // hundredths of a marketing tick, including support bonuses
	Clock                      int
	Income                     [60]int
}

func (a Agents) valid(p Player, remaining int) bool {
	for id, n := range a.Hired {
		job, ok := JobFor(id)
		if !ok || n < 0 || n > 0 && !p.Research.Unlocked(id) {
			return false
		}
		if n-job.Included > a.Spent/job.PriceStep {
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

// Some research includes working units in the purchase price.
func (p *Player) BuyResearch(id string) bool {
	next, ok := p.Research.Buy(id, p.Balance(), p.Vibes())
	if !ok {
		return false
	}
	n, _ := research.Find(id)
	p.VibesSpent += n.Vibes
	p.Research = next
	p.supplyIncluded()
	return true
}

func (p *Player) supplyIncluded() {
	for _, id := range research.Roles {
		if w, ok := JobFor(id); ok && p.Research.Unlocked(id) && p.Agents.Count(id) < w.Included {
			p.Agents.hire(id, w.Included-p.Agents.Count(id))
		}
	}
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
func (p *Player) Advance() (checkpoint bool, payout int) { return p.AdvanceAt(p.Rates()) }

// Rates only change on a purchase. The simulator keeps them between purchases
// so it can run the same tick many times faster.
type Rates struct{ Build, Marketing int }

func (p *Player) Rates() Rates {
	return Rates{p.BuildRate(), p.Agents.Count("marketing") * p.MarketingRate()}
}

func (p *Player) AdvanceAt(r Rates) (checkpoint bool, payout int) {
	a := &p.Agents
	a.Clock = (a.Clock + 1) % Minute
	if a.Clock%60 == 0 {
		a.Income[a.Clock/60] = 0
	}
	if a.Paused() {
		return p.payDue(), 0
	}
	checkpoint = p.Work(r.Build)
	if p.Clicks < 2*ClicksPerSale {
		return checkpoint, 0
	}
	a.Fraction += r.Marketing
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
