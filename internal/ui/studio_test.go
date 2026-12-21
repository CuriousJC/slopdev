package ui

import "testing"

func TestOverlappingSales(t *testing.T) {
	o := NewOpening(5)
	o.Click(6, 1)
	for i := 7; i <= 9; i++ {
		o.Tick(0)
		o.Click(i, 1)
	}
	if len(o.flights) != 2 {
		t.Fatal("new payment interrupted previous one")
	}
	for range arrival - 20 - 3 {
		o.Tick(0)
	}
	if len(o.flights) != 1 || o.flights[0].age != arrival-3 {
		t.Fatal("wrong arrival", o.flights)
	}
	o.SettleSale()
	if len(o.flights) != 0 || o.sale < arrival {
		t.Fatal("stale balance when switching tabs")
	}
}
