package sim

import (
	"math/rand/v2"
	"runtime"
	"slices"
	"sync"

	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/research"
)

const batch = 24

// Search looks for the fastest way to own the goals by repeatedly changing the
// best list found so far. The result is the best it found, not a proof that
// nothing is faster. The same seed gives the same answer on any machine.
func Search(start profile.Player, hands Hands, limit, rounds int, seed uint64, goals ...string) (Plan, Result) {
	need := map[string]bool{}
	for _, id := range research.Closure(goals...) {
		need[id] = true
	}
	plans := []Plan{Cheapest(start, goals...), Steady(start, goals...)}
	best, result := plans[0], Result{Ticks: limit}
	pick := func(plans []Plan) {
		for i, r := range runAll(start, plans, hands, result.Ticks) {
			if r.Done && (!result.Done || r.Ticks < result.Ticks) {
				best, result = plans[i], r
			}
		}
	}
	pick(plans)
	rng := rand.New(rand.NewPCG(seed, 0))
	for range rounds {
		plans = plans[:0]
		for tries := 0; len(plans) < batch && tries < 100*batch; tries++ {
			next := best
			next.Steps = slices.Clone(best.Steps)
			for range 1 + rng.IntN(3) {
				change(&next, need, rng)
			}
			if Legal(start, next.Steps) {
				plans = append(plans, next)
			}
		}
		pick(plans)
	}
	return best, result
}

func change(p *Plan, need map[string]bool, rng *rand.Rand) {
	at := rng.IntN(len(p.Steps) + 1)
	switch rng.IntN(8) {
	case 0, 1, 2: // hire someone
		id := research.Roles[rng.IntN(len(research.Roles))]
		p.Steps = slices.Insert(p.Steps, at, Step{true, id})
	case 3: // optional research, perhaps for its bonus
		n := research.Tree[rng.IntN(len(research.Tree))]
		if !need[n.ID] {
			p.Steps = slices.Insert(p.Steps, at, Step{ID: n.ID})
		}
	case 4: // skip something optional
		if at < len(p.Steps) && (p.Steps[at].Hire || !need[p.Steps[at].ID]) {
			p.Steps = slices.Delete(p.Steps, at, at+1)
		}
	case 5, 6: // buy something earlier or later
		if at < len(p.Steps) {
			s := p.Steps[at]
			p.Steps = slices.Delete(p.Steps, at, at+1)
			p.Steps = slices.Insert(p.Steps, rng.IntN(len(p.Steps)+1), s)
		}
	case 7:
		p.Reserve = rng.IntN(3)
	}
}

// runAll leaves half the processors free. A run that cannot beat the limit
// stops there, which is what keeps a long search short.
func runAll(start profile.Player, plans []Plan, hands Hands, limit int) []Result {
	out := make([]Result, len(plans))
	slots := make(chan struct{}, max(1, runtime.NumCPU()/2))
	var wg sync.WaitGroup
	for i, plan := range plans {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			out[i] = Run(start, plan, hands, limit)
		})
	}
	wg.Wait()
	return out
}
