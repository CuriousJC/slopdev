package data

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
)

//go:embed research.json
var researchJSON []byte

//go:embed workers.json
var workersJSON []byte

// Effect is one permanent bonus from a completed node, in percentage points of
// base speed. The vocabulary is closed: a new type needs code that applies it.
type Effect struct {
	Type   string
	Amount int
}

const (
	Build     = "build"     // faster games
	Marketing = "marketing" // faster automated Marketing, never manual clicks
)

// Node is one research purchase. A node that changes nothing yet says what is
// missing in Pending, so unfinished work is listed by go run ./tools/catalog.
type Node struct {
	ID, Kind                 string
	Column, Row, Cost, Vibes int
	Requires                 []string
	Effects                  []Effect
	Pending                  string
}

// Bonus totals one type of effect.
func (n Node) Bonus(kind string) int {
	sum := 0
	for _, e := range n.Effects {
		if e.Type == kind {
			sum += e.Amount
		}
	}
	return sum
}

// Worker is a role on the Operations board, unlocked by the node in Research.
// Builder and marketing are the two production lines and take Seconds per unit
// of work. Everyone else adds Build and Marketing percentage points per head.
// A Pending worker appears on the board but cannot be hired.
type Worker struct {
	ID, Kind, Research, Art string
	Seconds                 int
	Included                int // units supplied with the research
	PriceStep, Upkeep       int // the nth paid unit costs n price steps
	Build, Marketing        int
	Place                   Place
	Pending                 string
}

// Place puts a support tile relative to an anchor on the Operations board.
type Place struct {
	Near string
	X, Y int
}

// Nodes and Workers keep file order. Workers sets the order of board controls.
var (
	Workers = must(ParseWorkers(workersJSON))
	Nodes   = must(ParseResearch(researchJSON, Workers))
)

var (
	safeID  = regexp.MustCompile("^[a-z][a-z0-9-]*$")
	kinds   = []string{"pig", "human", "robot", "chip", "server", "orbit"}
	anchors = []string{"manual", "marketing", "builder", "support"}
)

// The files are embedded, so a bad record is an authoring mistake. Refuse to
// start rather than run a game that is quietly missing something.
func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// Strict refuses unknown fields and trailing content.
func Strict(file string, raw []byte, into any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return fmt.Errorf("%s: content after the list", file)
	}
	return nil
}

// ParseWorkers reports every problem at once.
func ParseWorkers(raw []byte) ([]Worker, error) {
	const file = "workers.json"
	var list []Worker
	if err := Strict(file, raw, &list); err != nil {
		return nil, err
	}
	var errs []error
	seen := map[string]bool{}
	for _, w := range list {
		bad := func(format string, args ...any) {
			errs = append(errs, fmt.Errorf("%s: %q: %s", file, w.ID, fmt.Sprintf(format, args...)))
		}
		if !safeID.MatchString(w.ID) {
			bad("invalid id")
		}
		if seen[w.ID] {
			bad("duplicate id")
		}
		seen[w.ID] = true
		if !slices.Contains(kinds, w.Kind) {
			bad("unknown kind %q", w.Kind)
		}
		if w.Research == "" {
			bad("names no research")
		}
		if min(w.Included, w.PriceStep, w.Upkeep, w.Build, w.Marketing, w.Seconds) < 0 {
			bad("negative number")
		}
		line := w.ID == "builder" || w.ID == "marketing"
		switch {
		case line && w.Seconds == 0:
			bad("a production line needs seconds")
		case line && (w.Included == 0 || w.Build+w.Marketing > 0 || w.Place != Place{}):
			bad("a production line includes a unit and takes no bonus or place")
		case !line && w.Seconds > 0:
			bad("only builder and marketing take seconds")
		case !line && !slices.Contains(anchors, w.Place.Near):
			bad("unknown place %q", w.Place.Near)
		}
		if w.Pending == "" {
			if w.PriceStep == 0 {
				bad("needs a priceStep to be hired, or a pending note")
			}
			if !line && w.Build+w.Marketing == 0 {
				bad("does nothing and has no pending note")
			}
		}
	}
	for _, id := range []string{"builder", "marketing"} {
		if !seen[id] {
			errs = append(errs, fmt.Errorf("%s: missing production line %q", file, id))
		}
	}
	return list, errors.Join(errs...)
}

// ParseResearch checks the graph and its links to workers.
func ParseResearch(raw []byte, workers []Worker) ([]Node, error) {
	const file = "research.json"
	var list []Node
	if err := Strict(file, raw, &list); err != nil {
		return nil, err
	}
	var errs []error
	seen := map[string]Node{}
	places := map[[2]int]string{}
	for i, n := range list {
		bad := func(format string, args ...any) {
			errs = append(errs, fmt.Errorf("%s: %q: %s", file, n.ID, fmt.Sprintf(format, args...)))
		}
		if !safeID.MatchString(n.ID) {
			bad("invalid id")
		}
		if _, ok := seen[n.ID]; ok {
			bad("duplicate id")
		}
		if !slices.Contains(kinds, n.Kind) {
			bad("unknown kind %q", n.Kind)
		}
		if n.Column < 0 || n.Row < 0 || n.Row > 3 {
			bad("column or row off the tree")
		}
		at := [2]int{n.Column, n.Row}
		if other, ok := places[at]; ok {
			bad("shares its position with %q", other)
		}
		places[at] = n.ID
		// Engineering is owned by every new studio.
		if i == 0 {
			if n.ID != "engineering" || n.Cost+n.Vibes+len(n.Requires) != 0 {
				bad("the first node must be engineering, free with no requirements")
			}
		} else if n.Cost < 1 || n.Vibes < 0 {
			bad("invalid price")
		}
		for j, id := range n.Requires {
			parent, ok := seen[id]
			if !ok {
				bad("requires %q, which is missing or later in the file", id)
			} else if parent.Column >= n.Column {
				bad("requires %q, which is not in an earlier column", id)
			}
			if slices.Contains(n.Requires[:j], id) {
				bad("requires %q twice", id)
			}
		}
		for _, e := range n.Effects {
			if e.Type != Build && e.Type != Marketing {
				bad("unknown effect %q", e.Type)
			}
			if e.Amount < 1 {
				bad("effect %q needs a positive amount", e.Type)
			}
		}
		unlocks := slices.ContainsFunc(workers, func(w Worker) bool { return w.Research == n.ID })
		if len(n.Effects) == 0 && !unlocks && n.Pending == "" {
			bad("does nothing and has no pending note")
		}
		seen[n.ID] = n
	}
	for _, id := range []string{"engineering", "marketing", "end"} {
		if _, ok := seen[id]; !ok {
			errs = append(errs, fmt.Errorf("%s: missing node %q", file, id))
		}
	}
	for _, w := range workers {
		if _, ok := seen[w.Research]; !ok {
			errs = append(errs, fmt.Errorf("workers.json: %q: unlocked by missing research %q", w.ID, w.Research))
		}
	}
	return list, errors.Join(errs...)
}
