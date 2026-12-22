// Command playthrough plays the game's economy from beginning to end without a
// window and reports how long it takes and what the player waits for.
//
//	go run ./tools/playthrough                     // three click rates, then the fastest route found
//	go run ./tools/playthrough -goal servers       // stop at one node
//	go run ./tools/playthrough -clicks 2 -idle 0   // one player who stops clicking after the first agent
//	go run ./tools/playthrough -from shortage      // begin from a scenario
//
// The fastest route is the best a search found. It is not proof of an optimum.
// Raise -rounds to look harder.
package main

import (
	"flag"
	"fmt"
	"log"
	"strings"

	"github.com/curiousjc/slopdev/data"
	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/research"
	"github.com/curiousjc/slopdev/internal/scenario"
	"github.com/curiousjc/slopdev/internal/sim"
)

func minutes(ticks int) string { return fmt.Sprintf("%.1f", float64(ticks)/profile.Minute) }

func main() {
	log.SetFlags(0)
	goal := flag.String("goal", "end", "research to reach, or all")
	clicks := flag.Float64("clicks", 0, "Marketing clicks per second (default compares 0.2, 1 and 3)")
	idle := flag.Float64("idle", -1, "clicks per second once a Marketing Agent works (default same as -clicks)")
	from := flag.String("from", "", "scenario to start from (default a new studio)")
	rounds := flag.Int("rounds", 60, "search effort")
	seed := flag.Uint64("seed", 1, "search seed")
	hours := flag.Int("hours", 6, "give up after this many hours of play")
	flag.Parse()

	goals := []string{*goal}
	if *goal == "all" {
		goals = nil
		for _, n := range research.Tree[1:] {
			goals = append(goals, n.ID)
		}
	} else if _, ok := research.Find(*goal); !ok {
		log.Fatalf("no research called %q", *goal)
	}
	start := profile.Fresh("en")
	if *from != "" {
		s, err := scenario.Find(*from)
		if err != nil {
			log.Fatal(err)
		}
		if start, err = s.Player(); err != nil {
			log.Fatal(err)
		}
	}
	if len(sim.Cheapest(start, goals...).Steps) == 0 {
		log.Fatal("the starting studio already owns that")
	}
	rates := []float64{.2, 1, 3}
	if *clicks > 0 {
		rates = []float64{*clicks}
	}
	limit := *hours * 60 * profile.Minute

	fmt.Printf("Minutes of play to reach %s\n\n", *goal)
	fmt.Printf("%-7s %-18s %8s %11s %11s %7s %6s %6s %6s\n", "clicks", "strategy", "minutes", "short gold", "short vibes", "paused", "hires", "gold", "games")
	var fastest sim.Result
	for i, rate := range rates {
		hands := sim.Hands{Clicks: rate, Idle: rate}
		if *idle >= 0 {
			hands.Idle = *idle
		}
		line := func(name string, r sim.Result) {
			hires := 0
			for _, e := range r.Events {
				if e.Hire {
					hires++
				}
			}
			total := minutes(r.Ticks)
			if !r.Done {
				total = "stalled"
			}
			fmt.Printf("%-7.1f %-18s %8s %11s %11s %7s %6d %6d %6d\n", rate, name, total, minutes(r.ShortGold), minutes(r.ShortVibe), minutes(r.Paused), hires, r.Player.Balance(), r.Player.Built+1)
		}
		line("research only", sim.Run(start, sim.Cheapest(start, goals...), hands, limit))
		line("steady hiring", sim.Run(start, sim.Steady(start, goals...), hands, limit))
		_, best := sim.Search(start, hands, limit, *rounds, *seed, goals...)
		line("fastest found", best)
		if i == len(rates)/2 {
			fastest = best
		}
	}
	fmt.Printf("\nFastest found at %.1f clicks per second\n\n", rates[len(rates)/2])
	fmt.Printf("%7s  %-14s %11s %11s %6s %6s %6s %7s %5s  %s\n", "minute", "research", "short gold", "short vibes", "gold", "vibes", "games", "income", "bill", "hired since the last research")
	hired := map[string]int{}
	gold, vibes := 0, 0
	for _, e := range fastest.Events {
		gold += e.ShortGold
		vibes += e.ShortVibe
		if e.Hire {
			hired[e.ID]++
			continue
		}
		var team []string
		for _, w := range data.Workers {
			if n := hired[w.ID]; n > 0 {
				team = append(team, fmt.Sprintf("%d %s", n, w.ID))
			}
		}
		fmt.Printf("%7s  %-14s %11s %11s %6d %6d %6d %7d %5d  %s\n", minutes(e.Tick), e.ID, minutes(gold), minutes(vibes), e.Gold, e.Vibes, e.Games, e.Gross, e.Bill, strings.Join(team, ", "))
		clear(hired)
		gold, vibes = 0, 0
	}
}
