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
	Version, Volume         int
	Active, Sounds          int
	MusicMuted, SoundsMuted bool
	PadStyle                int
	Fullscreen              bool
	Language                string
}

// Finale is present only once the last consumer is eligible for conversion.
// A zero remaining count is terminal, including after reload.
type Finale struct {
	Consumers              int64
	Games, TokensEarned    int64
	Research, Technologies int
}

type Player struct {
	Finale          *Finale `json:",omitempty"`
	Version, Clicks int
	Confirm, Cancel int // face button indices, zero pair selects the defaults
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
	m := Machine{Sounds: 35}
	path := filepath.Join(s.Root, "machine.json")
	if err := read(path, &m); errors.Is(err, os.ErrNotExist) {
		return Machine{Version: 1, Volume: 35, Sounds: 35}, nil
	} else if err != nil {
		return m, err
	}

	if m.Version != 1 || m.Volume < 0 || m.Volume > 100 || m.Sounds < 0 || m.Sounds > 100 || m.PadStyle < 0 || m.PadStyle > 2 {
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
		return Player{Version: 1, Cancel: 1, Language: lang, Awards: map[string]bool{}}, false, nil
	} else if err != nil {
		return p, false, err
	}
	if p.Version != 1 || p.Clicks < 0 || p.Clicks > DemoGoal {
		return p, false, fmt.Errorf("invalid player record in %s", path)
	}
	if end := p.Finale; end != nil && (end.Consumers < 0 || end.Consumers > 1 || end.Games < 1 || end.TokensEarned < 0 || end.Research < 0 || end.Research > end.Technologies) {
		return p, false, fmt.Errorf("invalid studio ending in %s", path)
	}
	if p.Confirm < 0 || p.Confirm > 3 || p.Cancel < 0 || p.Cancel > 3 || p.Confirm == p.Cancel {
		p.Confirm, p.Cancel = 0, 1
	}
	if p.Awards == nil {
		p.Awards = map[string]bool{}
	}
	return p, true, nil
}

func (s Store) SavePlayer(slot int, p Player) error { return write(s.path(slot), p) }

func (m Machine) MusicLevel() int {
	if m.MusicMuted {
		return 0
	}
	return m.Volume
}
