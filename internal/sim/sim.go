// Package sim plays whole studios without a window, using the game's own rules.
package sim

import (
	"cmp"
	"slices"

	"github.com/curiousjc/slopdev/data"
	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/research"
)

// Step is one purchase, either a research node or another unit of a worker.
type Step struct {
	Hire bool
	ID   string
}

// Plan is a shopping list. The player buys the next step as soon as it is
// affordable with Reserve upcoming bills left in the bank.
type Plan struct {
	Steps   []Step
	Reserve int
}

// Hands is how hard the player clicks Marketing, per second. Idle takes over
// once the first Marketing Agent is working. A shortage returns to Clicks.
type Hands struct {
	Clicks, Idle float64
}

// Event records one purchase and what the player was waiting for.
type Event struct {
	Step
	Tick                 int
	ShortGold, ShortVibe int // ticks spent short of each since the last purchase
	Gold, Vibes, Games   int // after paying
	Gross, Bill          int // slop per minute
}

type Result struct {
	Player               profile.Player
	Done                 bool // bought everything on the list
	Ticks, Paused        int
	ShortGold, ShortVibe int
	Events               []Event
}

// Run plays until the list is finished or the limit in ticks is reached.
func Run(start profile.Player, plan Plan, hands Hands, limit int) Result {
	r := Result{Player: start}
	p := &r.Player
	var clicks float64
	var gold, vibe int
	next := 0
	rates, staffed, keep := p.Rates(), false, 0
	settle := func() {
		rates = p.Rates()
		staffed = p.Agents.Count("marketing") > 0
		if p.Research.Unlocked("marketing") {
			keep = plan.Reserve * p.Agents.Bill()
		}
	}
	settle()
	for next < len(plan.Steps) && r.Ticks < limit {
		r.Ticks++
		p.AdvanceAt(rates) // the same order as a game tick: production, then input
		rate := hands.Clicks
		if p.Agents.Paused() {
			r.Paused++
		} else if staffed {
			rate = hands.Idle
		}
		for clicks += rate / 60; clicks >= 1; clicks-- {
			p.Marketing()
		}
		for next < len(plan.Steps) {
			s := plan.Steps[next]
			cost, vibes := price(p, s)
			spare := p.Balance() - keep
			if spare < cost || p.Vibes() < vibes {
				if spare < cost {
					gold++
				}
				if p.Vibes() < vibes {
					vibe++
				}
				break
			}
			if !buy(p, s) {
				break // hiring waits for a shortage to clear
			}
			settle()
			r.Events = append(r.Events, Event{s, r.Ticks, gold, vibe, p.Balance(), p.Vibes(), p.Built + 1, p.Agents.Gross(), p.Agents.Bill()})
			r.ShortGold += gold
			r.ShortVibe += vibe
			gold, vibe = 0, 0
			next++
		}
	}
	r.ShortGold += gold
	r.ShortVibe += vibe
	r.Done = next == len(plan.Steps)
	return r
}

func price(p *profile.Player, s Step) (gold, vibes int) {
	if s.Hire {
		return p.Agents.HirePrice(s.ID), 0
	}
	n, _ := research.Find(s.ID)
	return n.Cost, n.Vibes
}

func buy(p *profile.Player, s Step) bool {
	if s.Hire {
		return p.Hire(s.ID)
	}
	return p.BuyResearch(s.ID)
}

// Legal checks order only: prerequisites first, no repeats, unlocked hires.
func Legal(start profile.Player, steps []Step) bool {
	owned := research.Purchases{}
	for id := range start.Research {
		owned[id] = 0
	}
	for _, s := range steps {
		if s.Hire {
			if _, ok := profile.JobFor(s.ID); !ok || !owned.Unlocked(s.ID) {
				return false
			}
			continue
		}
		n, ok := research.Find(s.ID)
		if !ok || owned.Owned(s.ID) || !owned.Ready(n) {
			return false
		}
		owned[s.ID] = 0
	}
	return true
}

// Cheapest researches the goals and their prerequisites, always taking the
// least expensive available node. It never hires.
func Cheapest(start profile.Player, goals ...string) Plan {
	need := research.Closure(goals...)
	owned := research.Purchases{}
	for id := range start.Research {
		owned[id] = 0
	}
	plan := Plan{Reserve: 1}
	for {
		var ready []research.Node
		for _, id := range need {
			if n, _ := research.Find(id); !owned.Owned(id) && owned.Ready(n) {
				ready = append(ready, n)
			}
		}
		if len(ready) == 0 {
			return plan
		}
		n := slices.MinFunc(ready, func(a, b research.Node) int { return cmp.Compare(a.Cost+a.Vibes, b.Cost+b.Vibes) })
		owned[n.ID] = 0
		plan.Steps = append(plan.Steps, Step{ID: n.ID})
	}
}

// Steady stands in for a sensible player: cheapest research first, with one
// hire after every second purchase, rotating through the unlocked roles.
func Steady(start profile.Player, goals ...string) Plan {
	base := Cheapest(start, goals...)
	owned := research.Purchases{}
	for id := range start.Research {
		owned[id] = 0
	}
	plan := Plan{Reserve: base.Reserve}
	turn := 0
	for i, s := range base.Steps {
		plan.Steps = append(plan.Steps, s)
		owned[s.ID] = 0
		if i%2 == 0 {
			continue
		}
		if roles := hireable(owned); len(roles) > 0 {
			plan.Steps = append(plan.Steps, Step{true, roles[turn%len(roles)]})
			turn++
		}
	}
	return plan
}

func hireable(owned research.Purchases) []string {
	var ids []string
	for _, w := range data.Workers {
		if _, ok := profile.JobFor(w.ID); ok && owned.Unlocked(w.ID) {
			ids = append(ids, w.ID)
		}
	}
	return ids
}
