package screens

import (
	"fmt"
	"strings"

	"github.com/curiousjc/slopdev/internal/ui"
)

const NameLimit = 8

type NameEditor struct {
	Slot  int
	Draft []rune
	Flash string
	Ticks int
}

func (s *State) playerName(slot int) string {
	if name := s.Players[slot-1].Name; name != "" {
		return name
	}
	return fmt.Sprintf(s.Word("player"), slot)
}

func StartName(slot int, name string) NameEditor {
	e := NameEditor{Slot: slot}
	for _, c := range strings.ToUpper(name) {
		if strings.ContainsRune("ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 ", c) && len(e.Draft) < NameLimit {
			e.Draft = append(e.Draft, c)
		}
	}
	return e
}

func (s *State) keyboard(p *ui.Page) {
	p.Modal = true
	e := s.Editor
	p.Say(fmt.Sprintf(s.Word("editName"), e.Slot), 960, 165, 50, 1050, true)
	for i := range NameLimit {
		cell := ""
		if i < len(e.Draft) {
			cell = string(e.Draft[i])
		}
		p.Cells = append(p.Cells, ui.Cell{Text: cell, X: 652 + i*88, Y: 264, Active: i == len(e.Draft)})
	}
	full := len(e.Draft) >= NameLimit
	key := func(id, label string, x, y, w int, disabled bool) {
		p.Add(id, label, x, y, w, 70, false, "")
		b := &p.Buttons[len(p.Buttons)-1]
		b.Disabled = disabled
		b.Flash = !s.Machine.ReducedMotion && e.Ticks > 0 && e.Flash == id
	}
	for i, row := range []string{"1234567890", "QWERTYUIOP", "ASDFGHJKL", "ZXCVBNM"} {
		for j, c := range row {
			key("key-"+strings.ToLower(string(c)), string(c), 960+(2*j-len(row)+1)*49, 377+90*i, 82, full)
		}
	}
	key("space", s.Word("space"), 823, 748, 384, full || len(e.Draft) == 0)
	key("erase", s.Word("erase"), 1162, 748, 252, len(e.Draft) == 0)
	p.Add("back", s.Word("cancel"), 756, 888, 380, 82, false, "")
	p.Add("saveName", s.Word("saveName"), 1164, 888, 380, 82, true, "")
	p.Buttons[len(p.Buttons)-1].Disabled = strings.TrimSpace(string(e.Draft)) == ""
}
