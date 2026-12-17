// Package game owns the shared frame across screens. Only Step changes the demo.
package game

import (
	"fmt"
	"image"
	"log"
	"slices"
	"strings"

	"github.com/curiousjc/slopdev/data"
	"github.com/curiousjc/slopdev/internal/achieve"
	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/screens"
	"github.com/curiousjc/slopdev/internal/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

type Frame struct {
	screens.State
	store              profile.Store
	devices            devices
	focus, age, toast  int
	previous           image.Point
	mouse, held, debug bool
	stack              []location
	drag               string
	openLink           func(string)
	OnSelect           func()
}

type location struct {
	screen screens.Screen
	focus  string
}

func New(store profile.Store) (*Frame, error) {
	m, err := store.Machine()
	if err != nil {
		return nil, err
	}
	c, err := data.Load()
	if err != nil {
		return nil, err
	}
	f := &Frame{store: store, State: screens.State{Machine: m, Words: c, Screen: screens.Title}}
	for k := range c {
		f.Languages = append(f.Languages, k)
	}
	slices.Sort(f.Languages)
	for i := range f.Players {
		f.Players[i], f.Created[i], err = store.Player(i+1, m.Language)
		if err != nil {
			f.Unavailable[i] = true
			log.Print(err)
		}
	}
	f.openLink = openURL
	f.Tab = "settings"
	f.Slot = m.Active
	if f.Slot < 1 || f.Slot > profile.Slots || f.Unavailable[f.Slot-1] {
		f.Slot = 0
		for i, bad := range f.Unavailable {
			if !bad {
				f.Slot = i + 1
				break
			}
		}
	}
	f.enter(screens.Title)
	if m.Language == "" && len(f.Languages) > 1 && !slices.Contains(f.Created[:], true) && f.Slot != 0 {
		f.FirstLanguage = true
		f.enter(screens.Languages)
	}
	return f, nil
}

func (f *Frame) enter(s screens.Screen) {
	f.Screen = s
	f.age, f.focus = 0, 0
	for i, b := range f.Page().Buttons {
		if b.Primary {
			f.focus = i
			break
		}
	}
	f.drag = ""
}

func (f *Frame) focusID(id string) {
	for i, b := range f.Page().Buttons {
		if b.ID == id {
			f.focus = i
			return
		}
	}
}

func (f *Frame) push(s screens.Screen) {
	id := ""
	if f.focus >= 0 {
		id = f.Page().Buttons[f.focus].ID
	}
	f.stack = append(f.stack, location{f.Screen, id})
	f.enter(s)
}

func (f *Frame) back() {
	if n := len(f.stack); n > 0 {
		last := f.stack[n-1]
		f.stack = f.stack[:n-1]
		f.enter(last.screen)
		f.focusID(last.focus)
		return
	}
	switch f.Screen {
	case screens.FinalChoice:
		f.title()
	case screens.Ending:
		f.enter(screens.Recap)
	case screens.Recap:
		f.title()
	case screens.Research:
		f.enter(screens.Operations)
	case screens.Operations:
		f.title()
	}
}

func (f *Frame) title() {
	f.stack = nil
	f.InStudio = false
	f.toast = 0
	f.enter(screens.Title)
}

func (f *Frame) savePlayer() error {
	if err := f.store.SavePlayer(f.Slot, *f.Player()); err != nil {
		return err
	}
	f.Created[f.Slot-1] = true
	if f.Machine.Active != f.Slot {
		f.Machine.Active = f.Slot
		return f.store.SaveMachine(f.Machine)
	}
	return nil
}

var links = map[string]string{
	"discord": "https://discord.gg/gMS2MqQkPN",
	"youtube": "https://www.youtube.com/@ambivalent.systems",
	"website": "https://ambivalent.systems/",
}

func (f *Frame) act(id string) error {
	if url := links[id]; url != "" {
		f.openLink(url)
		return nil
	}
	switch id {
	case "report":
		return f.reveal()
	case "exit":
		return ebiten.Termination
	case "back":
		f.back()
	case "statement":
		f.push(screens.Statement)
	case "demo-recap":
		f.push(screens.Recap)
	case "confirm-end":
		f.push(screens.ConfirmEnd)
	case "convert":
		if f.Screen != screens.ConfirmEnd || f.Player().Finale == nil || f.Player().Finale.Consumers != 1 {
			return fmt.Errorf("invalid final conversion")
		}
		next := *f.Player()
		end := *next.Finale
		end.Consumers = 0
		next.Finale = &end
		if err := f.store.SavePlayer(f.Slot, next); err != nil {
			return err
		}
		*f.Player() = next
		f.stack = nil
		f.enter(screens.Ending)
	case "recap":
		f.enter(screens.Recap)
	case "play":
		if end := f.Player().Finale; end != nil {
			if end.Consumers == 0 {
				f.enter(screens.Recap)
			} else {
				f.enter(screens.FinalChoice)
			}
			return nil
		}
		if err := f.savePlayer(); err != nil {
			return err
		}
		f.InStudio = true
		f.enter(screens.Operations)
	case "title":
		f.title()
	case "operations", "research":
		f.enter(screens.Screen(id))
	case "settings", "achievements", "language", "profiles", "quit":
		if id == "settings" {
			f.Tab = "settings"
		}
		f.push(screens.Screen(id))
	case "tab-settings", "tab-controls", "tab-credits":
		f.Tab = strings.TrimPrefix(id, "tab-")
		f.focusID(id)
	case "toggle-music":
		f.Machine.MusicMuted = !f.Machine.MusicMuted
		return f.store.SaveMachine(f.Machine)
	case "toggle-sounds":
		f.Machine.SoundsMuted = !f.Machine.SoundsMuted
		return f.store.SaveMachine(f.Machine)
	case "fullscreen":
		f.Machine.Fullscreen = !f.Machine.Fullscreen
		return f.store.SaveMachine(f.Machine)
	case "music", "sounds":
		return f.act("toggle-" + id)
	case "style-0", "style-1", "style-2":
		f.Machine.PadStyle = int(id[len(id)-1] - '0')
		return f.store.SaveMachine(f.Machine)
	case "confirm", "cancel":
		f.Capture = id
		f.Countdown = 300
	case "reset":
		f.Player().Confirm, f.Player().Cancel = 0, 1
		return f.savePlayer()
	case "sling":
		p := f.Player()
		if p.Clicks >= profile.DemoGoal {
			return nil
		}
		p.Clicks++
		if p.Clicks == profile.DemoGoal {
			if achieve.Award(p.Awards, achieve.FirstToken) {
				f.toast = 160
			}
			f.focus = 0
		}
		return f.store.SavePlayer(f.Slot, *p)
	default:
		if lang, ok := strings.CutPrefix(id, "lang-"); ok && slices.Contains(f.Languages, lang) {
			if f.FirstLanguage {
				f.FirstLanguage = false
				f.Machine.Language = lang
				for i := range f.Players {
					if !f.Created[i] {
						f.Players[i].Language = lang
					}
				}
				f.title()
				return f.savePlayer()
			}
			f.back()
			if f.Slot > 0 {
				f.Player().Language = lang
				return f.savePlayer()
			}
			f.Machine.Language = lang
			return f.store.SaveMachine(f.Machine)
		}
		for i := range f.Players {
			if id == fmt.Sprint(i+1) && !f.Unavailable[i] {
				f.Slot = i + 1
				f.back()
				return f.savePlayer()
			}
		}
		return fmt.Errorf("unknown action %q", id)
	}
	return nil
}

func (f *Frame) volume(id string, v int) error {
	v = max(0, min(100, v))
	old := f.Machine
	if id == "music" {
		f.Machine.Volume = v
		f.Machine.MusicMuted = false
	} else {
		f.Machine.Sounds = v
		f.Machine.SoundsMuted = false
	}
	if old == f.Machine {
		return nil
	}
	return f.store.SaveMachine(f.Machine)
}

func (f *Frame) Step(in Input) error {
	if f.Capture != "" {
		f.Countdown--
		if in.Face > 0 && in.Face <= 4 {
			p := f.Player()
			target, other := &p.Confirm, &p.Cancel
			if f.Capture == "cancel" {
				target, other = other, target
			}
			if *other == in.Face-1 {
				*other = *target
			}
			*target = in.Face - 1
			f.Capture = ""
			return f.savePlayer()
		}
		if f.Countdown <= 0 {
			f.Capture = ""
		}
		return nil
	}
	if in.Face > 0 && f.Slot > 0 {
		in.Accept = in.Face == f.Player().Confirm+1
		in.Back = in.Face == f.Player().Cancel+1
	}

	p := f.Page()
	if f.toast > 0 && !p.Modal {
		f.toast--
	}
	if in.Debug {
		f.debug = !f.debug
	}
	old := f.focus
	f.held = in.Held
	if in.Point != f.previous || in.Click {
		f.mouse = true
		f.Pad = false
		f.previous = in.Point
	}
	if !in.Click && (in.Accept || in.Back || in.Tab != 0 || in.DX != 0 || in.DY != 0) {
		f.mouse = false
		f.Pad = in.Pad
	}
	if in.Back {
		if f.Screen == screens.Crashed {
			return ebiten.Termination
		}
		f.back()
		return nil
	}
	if !in.Held || in.Click {
		f.drag = ""
	}
	if f.mouse {
		if f.drag == "" {
			f.focus = p.Hit(in.Point)
		}
		if f.focus >= 0 {
			b := p.Buttons[f.focus]
			if b.Kind == "slider" && (in.Click || f.drag == b.ID) {
				f.drag = b.ID
				return f.volume(b.ID, ((in.Point.X-b.Rect.Min.X)*100+b.Rect.Dx()/2)/b.Rect.Dx())
			}
		}
	} else if in.Tab != 0 {
		if f.focus < 0 {
			f.focus = 0
		} else {
			f.focus = (f.focus + in.Tab + len(p.Buttons)) % len(p.Buttons)
		}
	} else if in.DX != 0 || in.DY != 0 {
		if f.focus >= 0 && in.DX != 0 && p.Buttons[f.focus].Kind == "slider" {
			b := p.Buttons[f.focus]
			return f.volume(b.ID, b.Value+5*in.DX)
		}
		f.focus = p.Move(f.focus, in.DX, in.DY)
	}
	if f.focus != old {
		f.age = 0
	} else {
		f.age++
	}
	if in.Click || in.Accept {
		if f.focus < 0 {
			if !in.Accept || in.Click {
				return nil
			}
			f.enter(f.Screen)
		}
		err := f.act(p.Buttons[f.focus].ID)
		if err == nil && f.OnSelect != nil {
			f.OnSelect()
		}
		return err
	}
	return nil
}

func (f *Frame) Update() error {
	err := f.Step(f.devices.poll())
	shape := ebiten.CursorShapeDefault
	if f.mouse && f.focus >= 0 {
		shape = ebiten.CursorShapePointer
	}
	ebiten.SetCursorShape(shape)
	return err
}

func (f *Frame) Draw(dst *ebiten.Image, r ui.Renderer) {
	p := f.Page()
	if f.Screen == screens.Crashed {
		r.DrawFault(dst, p, f.focus)
		return
	}
	r.Background(dst, f.InStudio && !p.Modal, p.Front)
	if f.InStudio && !p.Modal {
		ui.Bar(dst)
	}
	r.Draw(dst, p, f.focus, f.held, f.debug)
	if f.toast > 0 && !p.Modal {
		r.Notice(dst, "+  "+f.Word("first"), 190)
	} else if f.age > 40 && f.focus >= 0 && p.Buttons[f.focus].Tip != "" {
		y := 750
		if p.Front {
			y = 921
		}
		r.Notice(dst, p.Buttons[f.focus].Tip, y)
	}
}
