// Package game owns the shared frame across screens. Only Step changes the demo.
package game

import (
	"fmt"
	"image"
	"log"
	"slices"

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
	under              screens.Screen
	restore            int
	languages          []string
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
		f.languages = append(f.languages, k)
	}
	slices.Sort(f.languages)
	for i := range f.Players {
		f.Players[i], f.Created[i], err = store.Player(i+1, m.Language)
		if err != nil {
			f.Unavailable[i] = true
			log.Print(err)
		}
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
	if s == screens.Title {
		f.Slot, f.toast = 0, 0
	}
}

func (f *Frame) back() {
	switch f.Screen {
	case screens.Settings, screens.Achievements:
		f.enter(f.under)
		f.focus = f.restore
	case screens.Research:
		f.enter(screens.Operations)
	case screens.Operations, screens.Profiles:
		f.enter(screens.Title)
	}
}

func (f *Frame) act(id string) error {
	switch id {
	case "quit":
		return ebiten.Termination
	case "back":
		f.back()
	case "profiles", "operations", "research", "title":
		f.enter(screens.Screen(id))
	case "achievements", "settings":
		f.under, f.restore = f.Screen, f.focus
		f.enter(screens.Screen(id))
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
	case "down", "up", "fullscreen", "language":
		switch id {
		case "down":
			f.Machine.Volume = max(0, f.Machine.Volume-5)
		case "up":
			f.Machine.Volume = min(100, f.Machine.Volume+5)
		case "fullscreen":
			f.Machine.Fullscreen = !f.Machine.Fullscreen
		case "language":
			next := f.languages[(slices.Index(f.languages, f.Language())+1)%len(f.languages)]
			if f.Slot != 0 {
				f.Player().Language = next
				return f.store.SavePlayer(f.Slot, *f.Player())
			}
			f.Machine.Language = next
			for i := range f.Players {
				if !f.Created[i] {
					f.Players[i].Language = next
				}
			}
		}
		return f.store.SaveMachine(f.Machine)
	default:
		for i := range f.Players {
			if id == fmt.Sprint(i+1) && !f.Unavailable[i] {
				f.Slot = i + 1
				f.Created[i] = true
				f.enter(screens.Operations)
				return f.store.SavePlayer(f.Slot, *f.Player())
			}
		}
		return fmt.Errorf("unknown action %q", id)
	}
	return nil
}

func (f *Frame) Step(in Input) error {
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
		f.back()
		return nil
	}
	if f.mouse {
		f.focus = p.Hit(in.Point)
	} else if in.Tab != 0 {
		if f.focus < 0 {
			f.focus = 0
		} else {
			f.focus = (f.focus + in.Tab + len(p.Buttons)) % len(p.Buttons)
		}
	} else if in.DX != 0 || in.DY != 0 {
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
		return f.act(p.Buttons[f.focus].ID)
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
	r.Background(dst, f.Slot > 0 && !p.Modal)
	if f.Slot > 0 && !p.Modal {
		ui.Bar(dst)
	}
	r.Draw(dst, p, f.focus, f.held, f.debug)
	if f.toast > 0 && !p.Modal {
		r.Notice(dst, "+  "+f.Word("first"), 190)
	} else if f.age > 40 && f.focus >= 0 && p.Buttons[f.focus].Tip != "" {
		r.Notice(dst, p.Buttons[f.focus].Tip, 750)
	}
}
