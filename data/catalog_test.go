package data

import (
	"strings"
	"testing"
)

// Each edit is a mistake an author could make. The shipped files load at
// package init, so reaching this test already proves they are valid.
func TestCatalogRefusals(t *testing.T) {
	for _, c := range []struct{ name, old, new, want string }{
		{"misspelled field", `"cost": 1, "vibes": 0, "requires": ["engineering", "marketing"]`, `"cots": 1`, "unknown field"},
		{"duplicate id", `"id": "bistro"`, `"id": "cletus"`, "duplicate id"},
		{"unknown kind", `"id": "cache", "kind": "chip"`, `"id": "cache", "kind": "chop"`, "unknown kind"},
		{"missing parent", `"requires": ["cletus"]`, `"requires": ["cletsu"]`, "missing or later"},
		{"backward parent", `"requires": ["cletus"]`, `"requires": ["tiktok"]`, "missing or later"},
		{"occupied position", `"id": "cletus", "kind": "chip", "column": 2, "row": 2`, `"id": "cletus", "kind": "chip", "column": 2, "row": 1`, "shares its position"},
		{"free node", `"row": 2, "cost": 1, "vibes": 0`, `"row": 2, "cost": 0, "vibes": 0`, "invalid price"},
		{"unknown effect", `"type": "build", "amount": 5`, `"type": "bulid", "amount": 5`, "unknown effect"},
		{"empty effect", `"type": "build", "amount": 5`, `"type": "build"`, "positive amount"},
		{"silent node", `, "pending": "Offline earnings."`, ``, "no pending note"},
		{"unlinked worker", `"id": "artist"`, `"id": "painter"`, "missing research"},
		{"trailing content", "\n]\n", "\n]\n[]", "after the list"},
	} {
		raw := strings.Replace(string(researchJSON), c.old, c.new, 1)
		if raw == string(researchJSON) {
			t.Errorf("%s: the edit no longer applies", c.name)
			continue
		}
		if _, err := ParseResearch([]byte(raw), Workers); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	for _, c := range []struct{ name, old, new, want string }{
		{"unpriced", `"priceStep": 2, "upkeep": 1, "build": 10`, `"upkeep": 1, "build": 10`, "priceStep"},
		{"no output", `"build": 25`, `"build": 0`, "does nothing"},
		{"no line speed", `"seconds": 45, `, ``, "needs seconds"},
		{"unknown anchor", `"near": "support"`, `"near": "suport"`, "unknown place"},
		{"negative", `"upkeep": 2`, `"upkeep": -2`, "negative"},
		{"missing line", `"id": "builder"`, `"id": "founder"`, "missing production line"},
	} {
		raw := strings.Replace(string(workersJSON), c.old, c.new, 1)
		if raw == string(workersJSON) {
			t.Errorf("%s: the edit no longer applies", c.name)
			continue
		}
		if _, err := ParseWorkers([]byte(raw)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}

func TestCatalogWords(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for lang, words := range c {
		need := []string{"builder"}
		for _, n := range Nodes {
			need = append(need, "tech."+n.ID, "about."+n.ID)
		}
		for _, w := range Workers {
			if w.ID != "builder" {
				need = append(need, "role."+w.ID)
			}
		}
		for _, key := range need {
			if words[key] == "" {
				t.Errorf("%s: missing %s", lang, key)
			}
		}
	}
}
