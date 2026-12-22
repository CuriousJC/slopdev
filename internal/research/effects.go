package research

import "github.com/curiousjc/slopdev/data"

// Bonus totals completed research in percentage points of base speed.
func (p Purchases) Bonus(kind string) int {
	sum := 0
	for id := range p {
		sum += index[id].Bonus(kind)
	}
	return sum
}

// Roles are the workers research adds to Operations, in board order. The
// starting engineer is always there.
var Roles = func() []string {
	var ids []string
	for _, w := range data.Workers {
		if w.ID != "builder" {
			ids = append(ids, w.ID)
		}
	}
	return ids
}()

func Worker(id string) (data.Worker, bool) {
	for _, w := range data.Workers {
		if w.ID == id {
			return w, true
		}
	}
	return data.Worker{}, false
}

// Unlocks returns the worker a node adds to Operations.
func Unlocks(node string) (data.Worker, bool) {
	for _, w := range data.Workers {
		if w.Research == node {
			return w, true
		}
	}
	return data.Worker{}, false
}

// Unlocked reports whether a worker's research is complete.
func (p Purchases) Unlocked(worker string) bool {
	w, ok := Worker(worker)
	return ok && p.Owned(w.Research)
}
