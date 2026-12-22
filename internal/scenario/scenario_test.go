package scenario

import (
	"reflect"
	"strings"
	"testing"

	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/research"
)

func build(t *testing.T, id string) profile.Player {
	t.Helper()
	s, err := Find(id)
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.Player()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestScenariosAreValidSaves(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	for _, s := range All {
		p := build(t, s.ID)
		if err := store.SavePlayer(1, p); err != nil {
			t.Fatal(err)
		}
		loaded, ok, err := store.Player(1, "en")
		if err != nil || !ok || !reflect.DeepEqual(loaded, p) {
			t.Errorf("%s does not survive a reload: %v", s.ID, err)
		}
	}
}

func TestAfterEveryNode(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	for _, n := range research.Tree[1:] {
		s, err := After(n.ID)
		if err != nil {
			t.Fatal(err)
		}
		p, err := s.Player()
		if err != nil || !p.Research.Owned(n.ID) {
			t.Fatal(n.ID, err)
		}
		if err := store.SavePlayer(1, p); err != nil {
			t.Fatal(err)
		}
		if _, _, err := store.Player(1, "en"); err != nil {
			t.Error(n.ID, err)
		}
	}
}

func TestPicks(t *testing.T) {
	p := build(t, "new-studio")
	if !reflect.DeepEqual(p, profile.Fresh("en")) {
		t.Fatal("a new studio is not fresh")
	}
	p = build(t, "first-choices")
	if p.Balance() != 12 || p.Vibes() != 2 || p.Built != 2 || p.Agents.Count("marketing") != 1 || p.Agents.Count("artist") != 0 {
		t.Fatalf("picks were not honored: %+v", p)
	}
	p = build(t, "payday")
	for range 5*60 - 1 {
		p.Advance()
	}
	if p.Agents.Paused() {
		t.Fatal("early bill")
	}
	if p.Advance(); !p.Agents.Paused() {
		t.Fatal("the bill was covered")
	}
	if p = build(t, "shortage"); !p.Agents.Paused() || p.Balance() != 1 {
		t.Fatal("not in a shortage")
	}
	if p = build(t, "full-team"); p.Agents.Count("marketing") != 4 || p.Agents.Count("designer") != 2 || p.Balance() != 200 {
		t.Fatal("wrong team")
	}
}

func TestRefusals(t *testing.T) {
	for _, c := range []struct{ raw, want string }{
		{`[{"id":"a","note":"n","screen":"operations","glod":1}]`, "unknown field"},
		{`[{"id":"a","screen":"operations"}]`, "note"},
		{`[{"id":"a","note":"n","screen":"shop"}]`, "unknown screen"},
		{`[{"id":"a","note":"n","screen":"research","after":"warp"}]`, "unknown research"},
		{`[{"id":"a","note":"n","screen":"research","hired":{"machine":1}}]`, "cannot hire"},
		{`[{"id":"a","note":"n","screen":"research","bill":61}]`, "bill"},
	} {
		if _, err := Parse([]byte(c.raw)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", c.raw, err)
		}
	}
	if _, err := Find("nope"); err == nil || !strings.Contains(err.Error(), "shortage") {
		t.Fatal("a wrong name should list the choices")
	}
}
