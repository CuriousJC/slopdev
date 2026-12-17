// Package profile keeps installation preferences and player records independent.
package profile

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const (
	Slots = 3
	// DemoGoal belongs only to the temporary three-click save format.
	DemoGoal = 3
)

type Machine struct {
	Version, Volume int
	Fullscreen      bool
	Language        string
}
type Player struct {
	Version, Clicks int
	Language        string
	Awards          map[string]bool
}
type Store struct{ Root string }

func read(path string, dst any) error {
	b, err := os.ReadFile(path)

	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, dst); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func write(path string, v any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "save-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(v)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func (s Store) Machine() (Machine, error) {
	var m Machine
	path := filepath.Join(s.Root, "machine.json")
	if err := read(path, &m); errors.Is(err, os.ErrNotExist) {
		return Machine{1, 35, false, "en"}, nil
	} else if err != nil {
		return m, err
	}

	if m.Version != 1 || m.Volume < 0 || m.Volume > 100 {
		return m, fmt.Errorf("invalid machine settings in %s", path)
	}
	return m, nil
}

func (s Store) SaveMachine(m Machine) error { return write(filepath.Join(s.Root, "machine.json"), m) }

func (s Store) path(slot int) string {
	return filepath.Join(s.Root, "profiles", strconv.Itoa(slot), "profile.json")
}

func (s Store) Player(slot int, lang string) (Player, bool, error) {
	var p Player
	path := s.path(slot)
	if err := read(path, &p); errors.Is(err, os.ErrNotExist) {
		return Player{1, 0, lang, map[string]bool{}}, false, nil
	} else if err != nil {
		return p, false, err
	}
	if p.Version != 1 || p.Clicks < 0 || p.Clicks > DemoGoal {
		return p, false, fmt.Errorf("invalid player record in %s", path)
	}
	if p.Awards == nil {
		p.Awards = map[string]bool{}
	}
	return p, true, nil
}

func (s Store) SavePlayer(slot int, p Player) error { return write(s.path(slot), p) }
