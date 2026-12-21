// Package screens describes each view. The frame owns input and persistence.
package screens

import (
	"fmt"
	"runtime"

	"github.com/curiousjc/slopdev/data"
	"github.com/curiousjc/slopdev/internal/achieve"
	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/ui"
)

type Screen string

const (
	FinalChoice   Screen = "final-choice"
	ConfirmEnd    Screen = "confirm-end"
	Ending        Screen = "ending"
	Recap         Screen = "recap"
	Statement     Screen = "statement"
	Crashed       Screen = "crashed"
	Languages     Screen = "language"
	DeleteProfile Screen = "delete-profile"
	Hire          Screen = "hire-worker"
	SaveError     Screen = "save-error"
	Exit          Screen = "quit"
	Title         Screen = "title"
	Profiles      Screen = "profiles"
	NameEntry     Screen = "name-entry"
	Tools         Screen = "tools"
	Art           Screen = "art"
	Animations    Screen = "animations"
	Operations    Screen = "operations"
	Research      Screen = "research"
	Settings      Screen = "settings"
	Achievements  Screen = "achievements"
)

type State struct {
	Board                ui.BoardView
	Tree                 ui.TreeView
	Gallery              ui.Gallery
	ArtReview            ui.ArtReview
	Editor               NameEditor
	HireRole             string
	DeleteSlot           int
	DetectedStyle        int
	Version              string
	Fault                Fault
	FirstLanguage        bool
	Screen               Screen
	Machine              profile.Machine
	Players              [profile.Slots]profile.Player
	Created, Unavailable [profile.Slots]bool
	Slot                 int // One-based, zero if every slot is unreadable.
	Languages            []string
	Tab                  string
	InStudio             bool
	Capture              string
	Countdown            int
	Words                data.Catalog
	Pad                  bool
}

func (s *State) Player() *profile.Player { return &s.Players[s.Slot-1] }

func (s *State) Language() string {
	if s.Slot > 0 && s.Player().Language != "" {
		return s.Player().Language
	}
	if s.Machine.Language == "" {
		return "en"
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
	case Art:
		s.ArtReview.Controls(&p, w)
		return p
	case Tools:
		p.Add("back", w("devTools"), 778, 51, 350, 62, false, "")
		p.Add("animations", w("animations"), 778, 153, 350, 70, true, "")
		p.Add("view-art", w("viewArt"), 778, 255, 350, 70, false, "")
		key := "treeReveal"
		if s.Tree.Reveal {
			key = "treeHide"
		}
		p.Add("tree-reveal", w(key), 778, 357, 350, 70, false, "")
		return p
	case Animations:
		s.animations(&p)
	case Crashed:
		return s.crashPage()
	case Statement, FinalChoice, ConfirmEnd, Ending, Recap:
		s.special(&p)
	case Title:
		p.Front = true
		p.Say(s.Version, 1680, 1018, 26, 400, false)
		if s.Slot != 0 {
			label := w("play")
			if s.Player().Clicks > 0 {
				label = w("resume")
			}
			if end := s.Player().Finale; end != nil {
				label = w("resume")
				if end.Consumers == 0 {
					label = w("recap")
				}
			}
			p.Add("play", label, 960, 514, 460, 80, true, "")
			p.Add("achievements", w("achievements"), 960, 610, 460, 80, false, "")
		}
		p.Add("settings", w("options"), 960, 706, 460, 80, false, "")
		if runtime.GOOS != "js" {
			p.Add("quit", w("quit"), 960, 802, 460, 80, false, "")
		}
		name := w("unavailable")
		if s.Slot > 0 {
			name = s.playerName(s.Slot)
		}
		p.Add("profiles", fmt.Sprintf(w("profileLabel"), name), 732, 1018, 420, 44, false, "")
		p.Add("language", fmt.Sprintf(w("languageLabel"), w("language")), 1188, 1018, 420, 44, false, "")
		for i, id := range []string{"discord", "youtube", "website"} {
			p.Add(id, "", 74+i*84, 1006, 68, 68, false, w(id))
		}
	case Languages:
		p.Modal = true
		if !s.FirstLanguage {
			p.Say(w("languages"), 960, 230, 62, 1100, true)
		}
		for i, lang := range s.Languages {
			p.Add("lang-"+lang, s.Words.Word(lang, "language"), 960, 420+i*126, 600, 86, s.Language() == lang, "")
		}
		if !s.FirstLanguage {
			p.Add("back", w("back"), 960, 850, 420, 80, false, "")
		}
	case Exit:
		confirm(&p, w("exitQuestion"), "", w("cancel"), "exit", w("quit"))
	case DeleteProfile:
		confirm(&p, fmt.Sprintf(w("deleteQuestion"), s.playerName(s.DeleteSlot)), w("deleteWarning"), w("cancel"), "delete", w("delete"))
	case Hire:
		p.Modal = true
		player := s.Player()
		a := player.Agents
		job, _ := profile.JobFor(s.HireRole)
		price := a.HirePrice(s.HireRole)
		p.Say(fmt.Sprintf("%s  ×%d", w("role."+s.HireRole), a.Count(s.HireRole)), 960, 263, 64, 1120, true)
		p.Say(ui.JobEffect(s.HireRole, w), 960, 390, 40, 1150, false)
		p.Say(fmt.Sprintf(w("billChange"), a.Bill(), a.Bill()+job.Upkeep), 960, 463, 37, 1150, false)
		p.Say(fmt.Sprintf(w("hireFunds"), player.Balance(), price), 960, 550, 40, 1150, false)
		status := fmt.Sprintf(w("billTime"), a.SecondsLeft())
		if a.Paused() {
			status = fmt.Sprintf(w("recover"), a.Bill()-player.Balance())
		} else if player.Balance() < price {
			status = fmt.Sprintf(w("treeShort"), price-player.Balance())
		} else {
			p.Add("hire-worker", fmt.Sprintf(w("hire"), price), 960, 744, 680, 85, true, "")
		}
		p.Say(status, 960, 625, 34, 1150, false)
		p.Add("back", w("cancel"), 960, 850, 420, 80, false, "")
		return p
	case SaveError:
		p.Modal = true
		p.Say(w("saveError"), 960, 358, 58, 1150, true)
		p.Say(w("saveAdvice"), 960, 493, 36, 1130, false)
		p.Add("back", w("close"), 960, 708, 410, 80, true, "")
	case NameEntry:
		s.keyboard(&p)
		if !s.Pad {
			hint = "nameHint"
		}
	case Profiles:
		p.Modal = true
		p.Say(w("profiles"), 960, 205, 74, 1110, true)
		for i, player := range s.Players {
			detail := w("new")
			if s.Unavailable[i] {
				p.Say(fmt.Sprintf(w("player"), i+1)+"   •   "+w("unavailable"), 960, 365+154*i, 44, 1000, false)
				continue
			}
			if s.Created[i] {
				detail = fmt.Sprintf("%s %d", w("sales"), player.Clicks/profile.ClicksPerSale)
			}
			if end := player.Finale; end != nil {
				detail = w("lastConsumer")
				if end.Consumers == 0 {
					detail = w("recap")
				}
			}
			y := 365 + 154*i
			p.Add(fmt.Sprint(i+1), s.playerName(i+1)+"   •   "+detail, 693, y, 626, 104, i+1 == s.Slot, "")
			p.Add(fmt.Sprintf("rename-%d", i+1), w("rename"), 1168, y, 274, 88, false, "")
			if s.Created[i] {
				p.Add(fmt.Sprintf("delete-%d", i+1), w("delete"), 1431, y, 208, 88, false, "")
			}
		}
		p.Add("back", w("back"), 960, 853, 380, 94, false, "")
	case Operations, Research:
		for i, tab := range []Screen{Operations, Research} {
			id := string(tab)
			p.Add(id, w(id), 154+i*264, 55, 256, 70, s.Screen == Research && tab == Operations, w(id+"Tip"))
			b := &p.Buttons[len(p.Buttons)-1]
			b.Kind, b.Selected = "studio-tab", s.Screen == tab
		}
		if s.Machine.DevTools {
			p.Add("tools", w("devTools"), 778, 51, 350, 62, false, "")
		}
		p.Say(s.playerName(s.Slot), 1700, 45, 34, 360, true)
		p.Add("settings", "", 1852, 1012, 88, 88, false, w("options"))
		p.Buttons[len(p.Buttons)-1].Kind = "gear"
		if s.Screen == Research {
			s.Tree.Controls(&p, *s.Player(), w)
		} else if s.Player().Clicks == profile.ClicksPerSale {
			// Leave the tabs and gear usable during the coin reveal.
			p.Add("sling", "", 960, 528, 1920, 876, true, "")
		} else {
			tile := s.Board.Marketing()
			p.Add("sling", w("button"), tile.X, tile.Y, ui.TileSize, ui.TileSize, true, w("manualTip"))
			s.Board.Workers(&p, *s.Player(), w)
		}
		return p
	case Settings:
		s.options(&p)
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
	if s.Pad && s.Screen == Title {
		p.Say(fmt.Sprintf(w("padTitle"), s.actionLabel(profile.Select), s.actionLabel(profile.Options)), 960, 873, 27, 1650, false)
	} else if s.Pad && s.Screen == Languages && s.FirstLanguage {
		p.Say(fmt.Sprintf(w("padStart"), s.actionLabel(profile.Select)), 960, 1043, 27, 1750, false)
	} else if s.Pad && s.Screen == Settings && s.Tab != "controls" {
		p.Say(s.hint("pad"), 960, 1056, 26, 1750, false)
	} else if s.Screen != Title && s.Screen != Settings && (s.Screen != Languages || s.Pad) {
		p.Say(s.hint(hint), 960, 1043, 27, 1750, false)
	}
	return p
}

func (s *State) Bindings() profile.Bindings {
	if s.Slot == 0 {
		return profile.Defaults()
	}
	return s.Player().Bindings
}

func (s *State) actionLabel(action int) string {
	labels := [3][profile.ButtonCount]string{
		{"A", "B", "X", "Y", "Menu", "LB", "RB", "LT", "RT"},
		{"Cross", "Circle", "Square", "Triangle", "Options", "L1", "R1", "L2", "R2"},
		{"B", "A", "Y", "X", "+", "L", "R", "ZL", "ZR"},
	}
	style := s.Machine.PadStyle
	if !s.Machine.ManualLabels {
		style = s.DetectedStyle
	}
	return labels[style][s.Bindings()[action]]
}

func (s *State) hint(key string) string {
	if key == "pad" {
		hint := fmt.Sprintf(s.Word(key), s.actionLabel(profile.Select), s.actionLabel(profile.Back))
		if s.Screen == NameEntry {
			hint += fmt.Sprintf(s.Word("padEdit"), s.actionLabel(profile.Delete), s.actionLabel(profile.Space))
		}
		return hint
	}
	return s.Word(key)
}

// IDs for the rebind controls, in profile action order.
var BindingIDs = [profile.ActionCount]string{"confirm", "cancel", "padOptions", "padPrevious", "padNext", "padDelete", "padSpace"}

func (s *State) options(p *ui.Page) {
	p.Modal, p.Wide = true, true
	w := s.Word
	p.Say(w("options"), 340, 108, 52, 540, true)
	for i, id := range []string{"settings", "controls", "credits"} {
		p.Add("tab-"+id, w(id), 340, 216+i*80, 560, 68, s.Tab == id, "")
	}
	if s.InStudio {
		p.Add("title", w("title"), 340, 496, 560, 68, false, "")
	}
	if runtime.GOOS != "js" {
		p.Add("quit", w("quit"), 340, 576, 560, 68, false, "")
	}
	if s.Machine.DevTools && runtime.GOOS != "js" {
		p.Add("animations", w("animations"), 340, 705, 560, 68, false, "")
	}
	p.Add("back", w("back"), 340, 972, 560, 68, false, "")
	p.Say(w(s.Tab), 1270, 108, 52, 1050, true)
	switch s.Tab {
	case "settings":
		for i, row := range []struct {
			id    string
			value int
			muted bool
		}{{"music", s.Machine.Volume, s.Machine.MusicMuted}, {"sounds", s.Machine.Sounds, s.Machine.SoundsMuted}} {
			y := 246 + i*144
			p.Say(fmt.Sprintf("%s   %d%%", w(row.id), row.value), 1270, y-54, 34, 700, false)
			p.Toggle("toggle-"+row.id, 970, y, !row.muted)
			p.Slider(row.id, 1270, y, row.value, row.muted)
		}
		p.Toggle("fullscreen", 970, 490, s.Machine.Fullscreen)
		p.Say(w("full"), 1270, 490, 38, 450, false)
		p.Toggle("motion", 970, 570, s.Machine.ReducedMotion)
		p.Say(w("reduceMotion"), 1270, 570, 38, 488, false)
		speed := []string{"1×", "1.5×", "2×"}[s.Machine.AnimationSpeed]
		p.Add("speed", w("speed")+"   "+speed, 1270, 667, 680, 68, false, "")
		p.Add("language", fmt.Sprintf(w("languageLabel"), w("language")), 1270, 758, 680, 68, false, "")
		if runtime.GOOS != "js" {
			p.Toggle("dev-tools", 970, 856, s.Machine.DevTools)
			p.Say(w("devTools"), 1270, 856, 38, 450, false)
		}
		p.Say(w("sliderHint"), 1270, 962, 30, 1060, false)
	case "controls":
		p.Say(w("labels"), 1270, 200, 34, 900, false)
		for i, label := range []string{"Xbox", "PlayStation", "Nintendo", w("auto")} {
			p.Add(fmt.Sprintf("style-%d", i), label, 865+i*270, 276, 248, 64, false, "")
			p.Buttons[len(p.Buttons)-1].Selected = (i == 3 && !s.Machine.ManualLabels) || (i == s.Machine.PadStyle && s.Machine.ManualLabels)
		}
		if s.Slot != 0 {
			for i, action := range []int{profile.Select, profile.Back, profile.Previous, profile.Next, profile.Delete, profile.Space, profile.Options} {
				id := BindingIDs[action]
				name := w(id)
				if action == profile.Back {
					name = w("back")
				}
				label := name + "   •   " + s.actionLabel(action)
				if s.Capture == id {
					label = fmt.Sprintf(w("listening"), (s.Countdown+59)/60)
				}
				p.Add(id, label, 995+550*(i%2), 386+88*(i/2), 516, 66, false, "")
			}
			p.Add("reset", w("reset"), 1545, 650, 516, 66, false, "")
		}
		if s.Capture != "" {
			p.Say(w("captureHelp"), 1270, 748, 30, 1100, true)
			break
		}
		for i, line := range []string{w("bindHelp"), s.hint("pad"), w("hint"), w("cycle")} {
			p.Say(line, 1270, 748+i*63, 30, 1100, i == 0)
		}
	case "credits":
		s.credits(p)
	}
}

func confirm(p *ui.Page, title, detail, cancel, id, accept string) {
	p.Modal = true
	p.Say(title, 960, 337, 60, 1130, true)
	if detail != "" {
		p.Say(detail, 960, 475, 38, 1120, false)
	}
	p.Add("back", cancel, 690, 812, 430, 86, true, "")
	p.Add(id, accept, 1220, 812, 550, 86, false, "")
}
