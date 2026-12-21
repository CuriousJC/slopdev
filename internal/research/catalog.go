// Package research owns the prototype tree, provisional prices and purchase rules.
package research

import "maps"

type Node struct {
	ID, Kind                 string
	Column, Row, Cost, Vibes int
	Requires                 []string
}

// Columns run left to right. Every prerequisite must be in an earlier column.
var Tree = []Node{
	{"engineering", "pig", 0, 0, 0, 0, nil},
	{"marketing", "pig", 0, 2, 1, 0, nil},
	{"engineer", "human", 1, 0, 3, 1, []string{"engineering", "marketing"}},
	{"artist", "pig", 1, 1, 2, 0, []string{"engineering", "marketing"}},
	{"marketer", "human", 1, 2, 3, 1, []string{"marketing"}},
	{"cache", "chip", 2, 0, 1, 0, []string{"engineering", "marketing"}},
	{"designer", "human", 2, 1, 3, 1, []string{"artist"}},
	{"cletus", "chip", 2, 2, 1, 1, []string{"marketing"}},
	{"reddit", "pig", 2, 3, 1, 1, []string{"marketing"}},
	{"architecture", "chip", 3, 0, 2, 1, []string{"cache"}},
	{"harness", "chip", 3, 1, 2, 1, []string{"cache", "artist"}},
	{"bistro", "chip", 3, 2, 2, 1, []string{"cletus"}},
	{"tiktok", "pig", 3, 3, 2, 1, []string{"reddit"}},
	{"servers", "server", 4, 0, 3, 1, []string{"architecture"}},
	{"parallel", "chip", 4, 1, 2, 1, []string{"harness"}},
	{"mun", "chip", 4, 2, 3, 1, []string{"bistro"}},
	{"prompt", "human", 4, 3, 3, 1, []string{"bistro"}},
	{"hiring", "human", 5, 0, 3, 1, []string{"servers", "parallel"}},
	{"consultants", "pig", 5, 1, 3, 1, []string{"parallel", "mun"}},
	{"offline", "server", 5, 2, 3, 1, []string{"mun"}},
	{"machine", "robot", 6, 0, 4, 1, []string{"hiring", "engineer"}},
	{"datacenter", "server", 6, 1, 4, 1, []string{"consultants", "engineer", "designer"}},
	{"takeover", "human", 6, 2, 4, 1, []string{"hiring", "marketer"}},
	{"acquire", "robot", 7, 0, 4, 1, []string{"machine"}},
	{"forest", "server", 7, 1, 4, 1, []string{"datacenter"}},
	{"local", "human", 7, 2, 4, 1, []string{"takeover", "datacenter"}},
	{"silicon", "robot", 8, 0, 5, 1, []string{"acquire"}},
	{"lake", "server", 8, 1, 4, 1, []string{"forest", "local"}},
	{"senator", "human", 8, 2, 5, 1, []string{"local"}},
	{"procure", "robot", 9, 0, 5, 1, []string{"silicon"}},
	{"space", "orbit", 9, 1, 5, 1, []string{"silicon", "lake"}},
	{"president", "human", 9, 2, 5, 1, []string{"senator"}},
	{"harvest", "robot", 10, 0, 6, 1, []string{"procure"}},
	{"dyson", "orbit", 10, 1, 6, 1, []string{"space"}},
	{"coup", "human", 10, 2, 6, 1, []string{"president"}},
	{"integrate", "robot", 11, 0, 6, 1, []string{"harvest", "dyson"}},
	{"automation", "robot", 11, 2, 6, 1, []string{"dyson", "coup"}},
	{"last", "orbit", 12, 1, 7, 1, []string{"integrate", "automation"}},
	{"end", "orbit", 13, 1, 8, 1, []string{"last"}},
}

func Find(id string) (Node, bool) {
	for _, n := range Tree {
		if n.ID == id {
			return n, true
		}
	}
	return Node{}, false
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
