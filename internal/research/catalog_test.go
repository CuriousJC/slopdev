package research

import (
	"testing"

	"github.com/curiousjc/slopdev/data"
)

func TestTree(t *testing.T) {
	words, err := data.Load()
	if err != nil {
		t.Fatal(err)
	}
	var owned Purchases
	places := map[[2]int]bool{}
	for _, n := range Tree {
		pos := [2]int{n.Column, n.Row}
		if places[pos] || n.ID == "" {
			t.Fatal("duplicate position or missing ID", n)
		}
		places[pos] = true
		for lang, c := range words {
			if c["tech."+n.ID] == "" || c["about."+n.ID] == "" {
				t.Fatal("missing copy", lang, n.ID)
			}
		}
		for _, id := range n.Requires {
			parent, ok := Find(id)
			if !ok || parent.Column >= n.Column {
				t.Fatal("invalid dependency", n.ID, id)
			}
		}
		if n.ID == "engineering" {
			continue
		}
		if n.Cost < 1 || !owned.Ready(n) {
			t.Fatal("invalid cost or ordering", n)
		}
		if _, ok := owned.Buy(n.ID, n.Cost-1, n.Vibes); ok {
			t.Fatal("underpaid", n.ID)
		}
		if n.Vibes > 0 {
			if _, ok := owned.Buy(n.ID, n.Cost, n.Vibes-1); ok {
				t.Fatal("skipped vibes", n.ID)
			}
		}
		next, ok := owned.Buy(n.ID, n.Cost, n.Vibes)
		if !ok || owned.Owned(n.ID) || !next.Owned(n.ID) {
			t.Fatal("invalid purchase", n.ID)
		}
		if _, ok := next.Buy(n.ID, n.Cost, n.Vibes); ok {
			t.Fatal("bought twice", n.ID)
		}
		owned = next
	}
}

func TestPrerequisitesAndFog(t *testing.T) {
	var p Purchases
	artist, _ := Find("artist")
	end, _ := Find("end")
	if p.Ready(artist) || !p.Visible(artist) || p.Visible(end) {
		t.Fatal("opening fog")
	}
	if _, ok := p.Buy("artist", 1000, 1000); ok {
		t.Fatal("skipped Marketing")
	}
	p, _ = p.Buy("marketing", 1, 0)
	if !p.Ready(artist) {
		t.Fatal("artist requires more than research")
	}
	if _, ok := p.Buy("end", 1000, 1000); ok {
		t.Fatal("skipped final branch")
	}
}
