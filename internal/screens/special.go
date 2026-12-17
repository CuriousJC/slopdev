package screens

import (
	"fmt"
	"runtime/debug"

	"github.com/curiousjc/slopdev/internal/ui"
)

var engineVersion = func() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, m := range info.Deps {
			if m.Path == "github.com/hajimehoshi/ebiten/v2" {
				return " " + m.Version
			}
		}
	}
	return ""
}()

func (s *State) credits(p *ui.Page) {
	w := s.Word
	p.Credits = true
	p.Say(w("madeBy"), 1270, 170, 30, 1000, true)
	p.Say("Ambivalent Systems", 1270, 212, 35, 1000, false)
	for i, name := range []string{w("dad"), w("kid")} {
		x := 1010 + i*520
		p.Say(name, x, 269, 32, 450, true)
		roles := []string{"design", "art", "code", "intro", "music", "testing"}
		if i == 0 {
			roles = roles[:3]
		}
		for j, role := range roles {
			p.Say("•  "+w(role), x, 311+32*j, 26, 430, false)
		}
	}
	p.Say(w("builtWith"), 1270, 542, 32, 900, true)
	for i, line := range []string{"Ebitengine" + engineVersion + "  ·  Apache-2.0", w("engineBy"), "ebitengine.org", "Oto  ·  Apache-2.0", "Go Bold  ·  BSD-3-Clause"} {
		p.Say(line, 1270, 588+i*34, 27, 1050, false)
	}
	p.Say(w("statement"), 1270, 784, 31, 1050, true)
	p.Add("statement", w("read"), 1270, 848, 620, 62, false, "")
	p.Say(w("license"), 1270, 930, 30, 1000, true)
	p.Say("PolyForm Noncommercial 1.0.0", 1270, 973, 29, 1000, false)
}

func (s *State) special(p *ui.Page) {
	w := s.Word
	p.Modal = true
	switch s.Screen {
	case Statement:
		p.Say(w("statement"), 960, 205, 48, 1140, true)
		for i, key := range []string{"ai1", "ai2", "ai3", "ai4", "ai5", "ai6"} {
			p.Say(w(key), 960, 326+i*66, 34, 1110, false)
		}
		p.Say("CuriousJC  •  KingSherman1820", 960, 758, 34, 1100, true)
		p.Add("back", w("back"), 960, 875, 440, 80, true, "")
	case FinalChoice:
		p.Say(w("lastConsumer"), 960, 245, 60, 1120, true)
		p.Say(w("population"), 960, 385, 43, 1110, false)
		p.Say(w("lastWarning"), 960, 491, 39, 1100, false)
		p.Add("title", w("title"), 960, 852, 510, 76, true, "")
		p.Add("confirm-end", w("convert"), 960, 666, 900, 90, false, "")
	case ConfirmEnd:
		p.Say(w("confirmEnd"), 960, 293, 52, 1110, true)
		p.Say(w("irreversible"), 960, 437, 39, 1110, false)
		p.Add("back", w("cancel"), 690, 779, 430, 86, true, "")
		p.Add("convert", w("convert"), 1220, 779, 550, 86, false, "")
	case Ending:
		p.Say(w("end"), 960, 245, 92, 1100, true)
		p.Say(w("consequence"), 960, 401, 43, 1110, false)
		p.Say(w("nobody"), 960, 473, 43, 1110, false)
		p.Say(w("zero"), 960, 645, 47, 1110, true)
		p.Add("recap", w("recap"), 960, 846, 620, 86, true, "")
	case Recap:
		p.Say(w("recap"), 960, 207, 60, 1120, true)
		if end := s.Player().Finale; end != nil {
			for i, line := range []string{fmt.Sprintf(w("games"), end.Games), fmt.Sprintf(w("lifetime"), end.TokensEarned), fmt.Sprintf(w("tech"), end.Research, end.Technologies), w("zero")} {
				p.Say(line, 960, 345+i*87, 44, 1100, i == 3)
			}
			p.Add("title", w("title"), 960, 847, 550, 86, true, "")
		} else {
			p.Say(w("demoComplete"), 960, 390, 56, 1100, false)
			p.Say(w("first"), 960, 525, 50, 1100, true)
			p.Add("back", w("back"), 960, 845, 510, 86, true, "")
		}
	}
}
