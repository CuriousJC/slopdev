package ui

import (
	"testing"

	"github.com/curiousjc/slopdev/data"
	"github.com/curiousjc/slopdev/internal/research"
)

func TestResearchFeedback(t *testing.T) {
	c, err := data.Load()
	if err != nil {
		t.Fatal(err)
	}
	word := func(key string) string { return c.Word("en", key) }
	var p research.Purchases
	for _, n := range research.Tree {
		if n.ID == "engineering" {
			continue
		}
		preview := effect(n, p, word)
		p, _ = p.Buy(n.ID, n.Cost, n.Vibes)
		if n.ID != "last" && preview != effect(n, p, word) {
			t.Fatal("preview changed on purchase", n.ID)
		}
	}
	var v TreeView
	d := v.Celebrate("marketing", false)
	if d.age != 0 || d.ID != "marketing" {
		t.Fatal("expected coin burst")
	}
	for range burstTicks {
		d.Tick(0, false)
	}
	if d.age != burstTicks || d.ID == "" {
		t.Fatal("missing popup")
	}
	if v.Celebrate("marketing", true) != d {
		t.Fatal("reduced motion should skip to the popup")
	}
	for range 210 {
		d.Tick(0, false)
	}
	if d.ID != "" {
		t.Fatal("popup never cleared")
	}
}
