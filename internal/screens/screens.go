// Package screens describes each view. The frame owns input and persistence.
package screens

import (
	"fmt"

	"github.com/curiousjc/slopdev/data"
	"github.com/curiousjc/slopdev/internal/achieve"
	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/ui"
)

type Screen string

const (
	Title        Screen = "title"
	Profiles     Screen = "profiles"
	Operations   Screen = "operations"
	Research     Screen = "research"
	Settings     Screen = "settings"
	Achievements Screen = "achievements"
)

type State struct {
	Screen               Screen
	Machine              profile.Machine
	Players              [profile.Slots]profile.Player
	Created, Unavailable [profile.Slots]bool
	Slot                 int // 0 at the title screen, otherwise one-based
	Words                data.Catalog
	Pad                  bool
}

func (s *State) Player() *profile.Player { return &s.Players[s.Slot-1] }

func (s *State) Language() string {
	if s.Slot > 0 {
		return s.Player().Language
	}
	return s.Machine.Language
}

func (s *State) Word(key string) string { return s.Words.Word(s.Language(), key) }

func (s *State) Page() ui.Page {
	var p ui.Page
	w := s.Word
	hint := "hint"
	if s.Pad {
		hint = "pad"
	}
	switch s.Screen {
	case Title:
		p.Add("profiles", w("play"), 630, 925, 540, 120, true, w("playTip"))
		p.Add("settings", w("settings"), 1140, 925, 400, 120, false, "")
		p.Add("quit", w("quit"), 1510, 925, 260, 120, false, "")
	case Profiles:
		p.Modal = true
		p.Say(w("profiles"), 960, 205, 74, 1110, true)
		for i, player := range s.Players {
			action, detail := w("start"), w("new")
			if s.Unavailable[i] {
				p.Say(fmt.Sprintf(w("player"), i+1)+"   •   "+w("unavailable"), 960, 365+154*i, 44, 1000, false)
				continue
			}
			if s.Created[i] {
				action, detail = w("resume"), fmt.Sprintf(w("progress"), player.Clicks, profile.DemoGoal)
			}
			if player.Clicks == profile.DemoGoal {
				detail = w("earned")
			}
			p.Add(fmt.Sprint(i+1), fmt.Sprintf(w("player"), i+1)+"   •   "+detail+"   •   "+action, 960, 365+154*i, 990, 112, true, "")
		}
		p.Add("back", w("back"), 960, 853, 380, 94, false, "")
	case Operations, Research:
		p.Say(fmt.Sprintf(w("player"), s.Slot), 151, 68, 38, 235, true)
		other, tip := "research", w("researchTip")
		if s.Screen == Research {
			other, tip = "operations", ""
		}
		for i, id := range []string{other, "achievements", "settings", "title"} {
			p.Add(id, w(id), 490+389*i, 65, 357, 78, false, tip)
			tip = ""
		}
		if s.Screen == Research {
			p.Say(w("research"), 960, 900, 62, 1440, true)
			p.Say(w("empty"), 960, 977, 38, 1600, false)
		} else if s.Player().Clicks == profile.DemoGoal {
			p.Say(w("reward"), 960, 920, 66, 1740, true)
		} else {
			p.Add("sling", w("button")+"    "+fmt.Sprintf(w("progress"), s.Player().Clicks, profile.DemoGoal), 960, 920, 720, 120, true, w("buttonTip"))
		}
	case Settings:
		p.Modal = true
		p.Say(w("settings"), 960, 208, 74, 1100, true)
		p.Add("down", "−", 575, 368, 118, 96, false, "")
		p.Say(fmt.Sprintf("%s   %d%%", w("music"), s.Machine.Volume), 960, 368, 48, 570, false)
		p.Add("up", "+", 1345, 368, 118, 96, false, "")
		mode := "window"
		if s.Machine.Fullscreen {
			mode = "full"
		}
		p.Add("fullscreen", w(mode), 960, 522, 890, 104, false, "")
		p.Add("language", w("language"), 960, 672, 890, 104, false, "")
		p.Add("back", w("done"), 960, 845, 410, 100, true, "")
	case Achievements:
		p.Modal = true
		p.Say(w("achievements"), 960, 208, 74, 1100, true)
		if s.Player().Awards[achieve.FirstToken] {
			p.Say(w("first"), 960, 490, 70, 1100, true)
			p.Say("1 / 1", 960, 590, 48, 1100, false)
		} else {
			p.Say(w("locked"), 960, 485, 62, 1100, false)
			p.Say(w("lockedTip"), 960, 590, 40, 1100, false)
		}
		p.Add("back", w("close"), 960, 845, 410, 100, true, "")
	}
	p.Say(w(hint), 960, 1043, 27, 1750, false)
	return p
}
