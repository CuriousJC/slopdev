// Package research owns the purchase rules for the tree in data/research.json.
package research

import (
	"maps"

	"github.com/curiousjc/slopdev/data"
)

type Node = data.Node

// Tree is data/research.json in file order, which is also a legal purchase order.
var Tree = data.Nodes

var index = func() map[string]Node {
	m := map[string]Node{}
	for _, n := range Tree {
		m[n.ID] = n
	}
	return m
}()

func Find(id string) (Node, bool) {
	n, ok := index[id]
	return n, ok
}

// Closure lists every purchase needed to own the given nodes, in file order.
func Closure(ids ...string) []string {
	need := map[string]bool{}
	var visit func(string)
	visit = func(id string) {
		if need[id] || id == "engineering" {
			return
		}
		need[id] = true
		for _, req := range index[id].Requires {
			visit(req)
		}
	}
	for _, id := range ids {
		visit(id)
	}
	var out []string
	for _, n := range Tree {
		if need[n.ID] {
			out = append(out, n.ID)
		}
	}
	return out
}

// Purchases record the actual price paid so tuning changes never reprice a save.
// Engineering is free in every studio, including saves from before the tree.
type Purchases map[string]int

func (p Purchases) Owned(id string) bool {
	_, ok := p[id]
	return id == "engineering" || ok
}

func (p Purchases) Ready(n Node) bool {
	for _, id := range n.Requires {
		if !p.Owned(id) {
			return false
		}
	}
	return true
}

func (p Purchases) Visible(n Node) bool {
	if p.Owned(n.ID) || p.Ready(n) {
		return true
	}
	if n.ID == "end" {
		return false
	}
	for _, id := range n.Requires {
		parent, _ := Find(id)
		if !p.Owned(id) && !p.Ready(parent) {
			return false
		}
	}
	return true
}

func (p Purchases) Buy(id string, balance, vibes int) (Purchases, bool) {
	n, ok := Find(id)
	if !ok || p.Owned(id) || !p.Ready(n) || balance < n.Cost || vibes < n.Vibes {
		return p, false
	}
	next := make(Purchases, len(p)+1)
	maps.Copy(next, p)
	next[id] = n.Cost
	return next, true
}
