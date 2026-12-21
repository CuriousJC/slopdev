// Package profile keeps installation preferences and player records independent.
package profile

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/curiousjc/slopdev/internal/research"
)

const (
	Slots         = 3
	ClicksPerSale = 3
)

type Machine struct {
	DevTools                bool `json:"devTools"`
	Version, Volume         int
	Active, Sounds          int
	MusicMuted, SoundsMuted bool
	PadStyle                int
	ManualLabels            bool
	ReducedMotion           bool
	AnimationSpeed          int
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
	VibesSpent      int                `json:",omitempty"`
	Agents          Agents             `json:",omitzero"`
	BuildWork       int                `json:",omitempty"`
	Built           int                `json:",omitempty"`
	ExtraEarnings   int                `json:",omitempty"`
	Research        research.Purchases `json:",omitempty"`
	Name            string             `json:",omitempty"`
	Finale          *Finale            `json:",omitempty"`
	Version, Clicks int
	Bindings        Bindings
	Language        string
	Awards          map[string]bool
}

// Each game after the starting title earns a vibe. Old purchases stay paid.
func (p Player) Vibes() int { return p.Built - p.VibesSpent }

func (p Player) Balance() int {
	balance := p.Clicks/ClicksPerSale - 10 + p.ExtraEarnings
	for _, paid := range p.Research {
		balance -= paid
	}
	return balance - p.Agents.Spent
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
	old, err := os.ReadFile(path)
	if err == nil {
		if !json.Valid(old) {
			return &os.PathError{Op: "protect", Path: path, Err: errors.New("invalid save")}
		}
		if err = replace(path+".bak", json.RawMessage(old)); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return replace(path, v)
}

func replace(path string, v any) error {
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

func (s Store) Machine() (Machine, error) { return loadMachine(filepath.Join(s.Root, "machine.json")) }
func loadMachine(path string) (Machine, error) {
	m := Machine{Sounds: 35}
	if err := read(path, &m); errors.Is(err, os.ErrNotExist) {
		return Machine{Version: 1, Volume: 35, Sounds: 35}, nil
	} else if err != nil {
		return m, err
	}

	if m.PadStyle != 0 {
		m.ManualLabels = true
	}
	if m.AnimationSpeed < 0 || m.AnimationSpeed > 2 {
		m.AnimationSpeed = 0
	}
	if m.Version != 1 || m.Volume < 0 || m.Volume > 100 || m.Sounds < 0 || m.Sounds > 100 || m.PadStyle < 0 || m.PadStyle > 2 {
		return m, fmt.Errorf("invalid machine settings in %s", path)
	}
	return m, nil
}

func (s Store) ArtPicks() (map[string]string, error) {
	picks := map[string]string{}
	err := read(filepath.Join(s.Root, "art-picks.json"), &picks)
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	if picks == nil {
		picks = map[string]string{}
	}
	return picks, err
}

func (s Store) SaveArtPicks(picks map[string]string) error {
	return write(filepath.Join(s.Root, "art-picks.json"), picks)
}

func (s Store) SaveMachine(m Machine) error { return write(filepath.Join(s.Root, "machine.json"), m) }

func (s Store) path(slot int) string {
	return filepath.Join(s.Root, "profiles", strconv.Itoa(slot), "profile.json")
}

func (s Store) Player(slot int, lang string) (Player, bool, error) {
	return loadPlayer(s.path(slot), lang)
}

func loadPlayer(path, lang string) (Player, bool, error) {
	// Older version 1 slots stored only the two face button assignments.
	var record struct {
		Player
		Confirm, Cancel int
	}
	if err := read(path, &record); errors.Is(err, os.ErrNotExist) {
		return Player{Version: 1, Bindings: Defaults(), Language: lang, Awards: map[string]bool{}}, false, nil
	} else if err != nil {
		return Player{}, false, err
	}
	p := record.Player
	if p.Version != 1 || p.Clicks < 0 {
		return p, false, fmt.Errorf("invalid player record in %s", path)
	}
	if p.BuildWork < 0 || p.BuildWork >= BuildTarget || p.Built < 0 || p.VibesSpent < 0 || p.VibesSpent > p.Built || p.ExtraEarnings < 0 {
		return p, false, fmt.Errorf("invalid production in %s", path)
	}
	remaining := p.Clicks/ClicksPerSale - 10 + p.ExtraEarnings
	for id, paid := range p.Research {
		n, ok := research.Find(id)
		if !ok || id == "engineering" || paid < 0 || paid > remaining || (!p.Research.Ready(n) && id != "cache") {
			return p, false, fmt.Errorf("invalid research in %s", path)
		}
		remaining -= paid
	}
	// Old studios could research Cache first or own Marketing without a hire.
	if p.Research.Owned("marketing") && p.Agents.Marketers == 0 {
		p.Agents.Marketers = 1
	}
	if !p.Agents.valid(p, remaining) {
		return p, false, fmt.Errorf("invalid agent record in %s", path)
	}
	if end := p.Finale; end != nil && (end.Consumers < 0 || end.Consumers > 1 || end.Games < 1 || end.TokensEarned < 0 || end.Research < 0 || end.Research > end.Technologies) {
		return p, false, fmt.Errorf("invalid studio ending in %s", path)
	}
	if !p.Bindings.valid() {
		p.Bindings = Defaults()
		if a, b := record.Confirm, record.Cancel; a != b && a >= South && a <= North && b >= South && b <= North {
			p.Bindings.Bind(Select, a)
			p.Bindings.Bind(Back, b)
		}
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

// Recover only torn JSON. A readable newer version must never be downgraded.
func (s Store) Recover(slot int) (bool, error) {
	path := s.path(slot)
	if slot == 0 {
		path = filepath.Join(s.Root, "machine.json")
	}
	raw, err := os.ReadFile(path)
	if err != nil || json.Valid(raw) {
		return false, nil
	}
	backup := path + ".bak"
	if slot == 0 {
		if _, err := loadMachine(backup); err != nil {
			return false, err
		}
	} else if _, exists, err := loadPlayer(backup, ""); err != nil || !exists {
		return false, err
	}
	good, err := os.ReadFile(backup)
	if err != nil {
		return false, err
	}
	damaged, err := os.CreateTemp(filepath.Dir(path), "damaged-*")
	if err != nil {
		return false, err
	}
	_, err = damaged.Write(raw)
	closeErr := damaged.Close()
	if err != nil {
		return false, err
	}
	if closeErr != nil {
		return false, closeErr
	}
	if err = replace(path, json.RawMessage(good)); err != nil {
		return false, err
	}
	return true, nil
}

func (s Store) DeletePlayer(slot int) error {
	if slot < 1 || slot > Slots {
		return fmt.Errorf("invalid slot %d", slot)
	}
	path := s.path(slot)
	if _, exists, err := s.Player(slot, ""); err != nil || !exists {
		return err
	}
	if err := os.Remove(path + ".bak"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.Remove(path)
}
