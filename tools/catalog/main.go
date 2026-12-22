// Command catalog prints the workers and research the game is built from and
// everything in them that is not implemented yet. A bad record stops it, and
// the game, with every problem listed.
//
//	go run ./tools/catalog            // everything
//	go run ./tools/catalog -pending   // only what is left to build
package main

import (
	"flag"
	"fmt"
	"strings"

	"github.com/curiousjc/slopdev/data"
)

func main() {
	only := flag.Bool("pending", false, "print only what is not implemented")
	flag.Parse()
	if !*only {
		fmt.Printf("%-10s %-7s %-12s %6s %7s %6s %10s\n", "worker", "kind", "research", "price", "upkeep", "build", "marketing")
		for _, w := range data.Workers {
			fmt.Printf("%-10s %-7s %-12s %6s %7d %5d%% %9d%%\n", w.ID, w.Kind, w.Research, fmt.Sprintf("+%d", w.PriceStep), w.Upkeep, w.Build, w.Marketing)
		}
		gold, vibes := 0, 0
		fmt.Printf("\n%-13s %-7s %4s %5s %6s  %-22s %s\n", "research", "kind", "at", "gold", "vibes", "effect", "requires")
		for _, n := range data.Nodes {
			gold += n.Cost
			vibes += n.Vibes
			var does []string
			for _, e := range n.Effects {
				does = append(does, fmt.Sprintf("%s +%d%%", e.Type, e.Amount))
			}
			for _, w := range data.Workers {
				if w.Research == n.ID {
					does = append(does, "unlocks "+w.ID)
				}
			}
			if len(does) == 0 {
				does = []string{"-"}
			}
			fmt.Printf("%-13s %-7s %4s %5d %6d  %-22s %s\n", n.ID, n.Kind, fmt.Sprintf("%d,%d", n.Column, n.Row), n.Cost, n.Vibes, strings.Join(does, ", "), strings.Join(n.Requires, ", "))
		}
		fmt.Printf("\nWhole tree: %d gold, %d vibes\n\n", gold, vibes)
	}
	fmt.Println("Not implemented")
	for _, w := range data.Workers {
		if w.Pending != "" {
			fmt.Printf("  worker    %-13s %s\n", w.ID, w.Pending)
		}
	}
	for _, n := range data.Nodes {
		if n.Pending != "" {
			fmt.Printf("  research  %-13s %s\n", n.ID, n.Pending)
		}
	}
}
