package screens

import (
	"path/filepath"

	"github.com/curiousjc/slopdev/internal/ui"
)

type Fault struct {
	Screen, Phase, Path string
	RevealFailed        bool
}

func (s *State) crashPage() ui.Page {
	var p ui.Page
	w := s.Word
	p.Say(w("fault"), 960, 192, 70, 1640, true)
	p.Say(w("stopped"), 960, 305, 39, 1600, false)
	p.Say(s.Fault.Screen+"   •   "+s.Fault.Phase, 960, 414, 40, 1650, true)
	if s.Fault.Path != "" {
		p.Say(w("localReport"), 960, 530, 34, 1590, false)
		name := filepath.Base(s.Fault.Path)
		if s.Fault.RevealFailed {
			name = s.Fault.Path
		}
		p.Say(name, 960, 605, 31, 1710, false)
		if s.Fault.RevealFailed {
			p.Say(w("revealFailed"), 960, 694, 32, 1600, true)
		}
		p.Add("report", w("showReport"), 690, 836, 480, 86, false, "")
		p.Add("exit", w("quit"), 1230, 836, 480, 86, true, "")
	} else {
		p.Say(w("noReport"), 960, 584, 38, 1600, false)
		p.Add("exit", w("quit"), 960, 836, 480, 86, true, "")
	}
	return p
}
