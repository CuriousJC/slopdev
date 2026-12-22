// Package scenario builds studios at any point in the game, for looking at and
// testing something without playing up to it. See scenarios.json.
package scenario

import (
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/curiousjc/slopdev/data"
	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/research"
	"github.com/curiousjc/slopdev/internal/sim"
)

//go:embed scenarios.json
var raw []byte

// Scenario starts from a new studio, or from a simulated playthrough that has
// just bought After. Everything else is then set on top. Grants are free, and
// a pointer left out keeps whatever the studio had.
type Scenario struct {
	ID, Note string
	Screen   string         // operations or research
	After    string         // play steadily until this node is bought
	Research []string       // prerequisites come along
	Hired    map[string]int // total owned, unlocking the role if needed
	Clicks   *int           // lifetime Marketing steps. Three make a sale
	Gold     *int
	Vibes    *int
	Games    *int // completed games, including the first
	Bill     *int // seconds until payroll. 0 has already missed it
	Finale   *profile.Finale
}

// All is checked at startup like the catalogs.
var All = func() []Scenario {
	list, err := Parse(raw)
	if err != nil {
		panic(err)
	}
	return list
}()

func Parse(raw []byte) ([]Scenario, error) {
	var list []Scenario
	if err := data.Strict("scenarios.json", raw, &list); err != nil {
		return nil, err
	}
	var errs []error
	seen := map[string]bool{}
	for _, s := range list {
		if s.ID == "" || s.Note == "" || seen[s.ID] {
			errs = append(errs, fmt.Errorf("scenarios.json: %q needs a unique id and a note", s.ID))
		}
		seen[s.ID] = true
		if err := s.check(); err != nil {
			errs = append(errs, fmt.Errorf("scenarios.json: %q: %w", s.ID, err))
		}
	}
	return list, errors.Join(errs...)
}

func (s Scenario) check() error {
	if s.Screen != "operations" && s.Screen != "research" {
		return fmt.Errorf("unknown screen %q", s.Screen)
	}
	ids := s.Research
	if s.After != "" {
		ids = append(slices.Clone(ids), s.After)
	}
	for _, id := range ids {
		if _, ok := research.Find(id); !ok || id == "engineering" {
			return fmt.Errorf("unknown research %q", id)
		}
	}
	for id, n := range s.Hired {
		if _, ok := profile.JobFor(id); !ok || n < 0 {
			return fmt.Errorf("cannot hire %d of %q", n, id)
		}
	}
	if s.Bill != nil && (*s.Bill < 0 || *s.Bill > 60) {
		return errors.New("bill must be 0 to 60 seconds")
	}
	return nil
}

func Find(id string) (Scenario, error) {
	var ids []string
	for _, s := range All {
		if s.ID == id {
			return s, nil
		}
		ids = append(ids, s.ID)
	}
	return Scenario{}, fmt.Errorf("no scenario called %q. Choose from %s", id, strings.Join(ids, ", "))
}

// After is a studio that has just bought any one node.
func After(id string) (Scenario, error) {
	s := Scenario{ID: "after-" + id, Note: "A steady playthrough that just bought " + id + ".", Screen: "operations", After: id}
	return s, s.check()
}

// Player builds the studio. It satisfies the same checks as a loaded save.
func (s Scenario) Player() (profile.Player, error) {
	p := profile.Fresh("en")
	if s.After != "" {
		var err error
		if p, err = played(s.After); err != nil {
			return p, err
		}
	}
	gold, vibes := p.Balance(), p.Vibes()

	// Grant through the real rules, with borrowed money, then settle up below.
	const loan = 1 << 30
	p.ExtraEarnings += loan
	p.Built += loan
	bill := p.Agents.BillTicks
	p.Agents.BillTicks = 0
	want := slices.Clone(s.Research)
	for id, n := range s.Hired {
		if w, _ := research.Worker(id); n > 0 {
			want = append(want, w.Research)
		}
	}
	for _, id := range research.Closure(want...) {
		if !p.Research.Owned(id) && !p.BuyResearch(id) {
			return p, fmt.Errorf("could not research %q", id)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(s.Hired)) {
		if have := p.Agents.Count(id); have > s.Hired[id] {
			return p, fmt.Errorf("already employs %d of %q", have, id)
		}
		for p.Agents.Count(id) < s.Hired[id] {
			if !p.Hire(id) {
				return p, fmt.Errorf("could not hire %q", id)
			}
		}
	}
	p.Agents.BillTicks = bill
	p.Built -= loan

	if s.Clicks != nil {
		gold += *s.Clicks/profile.ClicksPerSale - p.Clicks/profile.ClicksPerSale
		p.Clicks = *s.Clicks
	} else if len(p.Research) > 0 {
		p.Clicks = max(p.Clicks, 2*profile.ClicksPerSale) // past the opening
	}
	if s.Gold != nil {
		gold = *s.Gold
	}
	if s.Vibes != nil {
		vibes = *s.Vibes
	}
	if s.Games != nil {
		p.Built = *s.Games - 1
	} else {
		p.Built = max(p.Built, vibes)
	}
	p.VibesSpent = p.Built - vibes
	p.ExtraEarnings = 0
	p.ExtraEarnings = gold - p.Balance()
	if vibes < 0 || p.VibesSpent < 0 {
		return p, fmt.Errorf("%d vibes need at least %d games", vibes, vibes+1)
	}
	if p.ExtraEarnings < 0 {
		return p, fmt.Errorf("%d clicks already earn more than %d gold", p.Clicks, gold)
	}
	if s.Bill != nil {
		p.Agents.BillTicks = profile.Minute - *s.Bill*60
	}
	p.Finale = s.Finale
	return p, nil
}

// One click a second, taking in the whole tree rather than rushing the goal.
func played(id string) (profile.Player, error) {
	var all []string
	for _, n := range research.Tree[1:] {
		all = append(all, n.ID)
	}
	start := profile.Fresh("en")
	plan := sim.Steady(start, all...)
	at := slices.Index(plan.Steps, sim.Step{ID: id})
	if at < 0 {
		return start, fmt.Errorf("unknown research %q", id)
	}
	plan.Steps = plan.Steps[:at+1]
	r := sim.Run(start, plan, sim.Hands{Clicks: 1, Idle: 1}, 24*60*profile.Minute)
	if !r.Done {
		return start, fmt.Errorf("the playthrough stalled before %q", id)
	}
	return r.Player, nil
}
