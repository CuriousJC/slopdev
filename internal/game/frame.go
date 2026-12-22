// Package game owns the shared frame across screens. Only Step changes the demo.
package game

import (
	"errors"
	"fmt"
	"image"
	"log"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/curiousjc/slopdev/data"
	"github.com/curiousjc/slopdev/internal/achieve"
	"github.com/curiousjc/slopdev/internal/crashlog"
	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/screens"
	"github.com/curiousjc/slopdev/internal/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

type Frame struct {
	screens.State
	opening            ui.Opening
	award              ui.Discovery
	unsavedTicks       int
	store              profile.Store
	devices            devices
	focus, age, toast  int
	notice             string
	previous           image.Point
	mouse, held, debug bool
	stack              []location
	drag               string
	pan                panGesture
	openLink           func(string)
	OnSelect           func()
}

type location struct {
	screen screens.Screen
	focus  string
}

func New(store profile.Store) (*Frame, error) {
	recovered, _ := store.Recover(0)
	m, err := store.Machine()
	if err != nil {
		return nil, err
	}
	c, err := data.Load()
	if err != nil {
		return nil, err
	}
	f := &Frame{store: store, State: screens.State{Version: crashlog.Version(), Machine: m, Words: c, Screen: screens.Title}}
	for k := range c {
		f.Languages = append(f.Languages, k)
	}
	slices.Sort(f.Languages)
	for i := range f.Players {
		if ok, _ := store.Recover(i + 1); ok {
			recovered = true
		}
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
	if recovered {
		f.notify("recovered")
	}
	return f, nil
}

func (f *Frame) enter(s screens.Screen) {
	if f.notice == "unfinished" {
		f.toast = 0
	}
	f.Screen = s
	f.age, f.focus = 0, 0
	for i, b := range f.Page().Buttons {
		if b.Primary {
			f.focus = i
			break
		}
	}
	f.drag = ""
	f.pan = panGesture{}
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
	if f.Screen == screens.Art {
		f.ArtReview = ui.ArtReview{}
	}
	if f.Screen == screens.Animations {
		f.Gallery = ui.Gallery{}
	}
	if f.Screen == screens.NameEntry {
		f.Editor = screens.NameEditor{}
	}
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
	case screens.Operations, screens.Research:
		f.focusID("settings")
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
	f.unsavedTicks = 0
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

// OpenAnimations uses the same return path for a direct developer launch
// and the Settings button. Only the temporary launch starts from Title.
func (f *Frame) OpenAnimations() {
	if !f.Machine.DevTools || (f.Screen != screens.Title && f.Screen != screens.Settings && f.Screen != screens.Operations && f.Screen != screens.Research) {
		return
	}
	f.Gallery = ui.NewGallery(os.DirFS(".scratch/animations"), f.Word)
	f.Gallery.Paused = f.Machine.ReducedMotion
	f.push(screens.Animations)
}

// OpenStudio goes straight to a gameplay tab. A studio at its ending opens
// there instead, as it does from the title.
func (f *Frame) OpenStudio(tab screens.Screen) error {
	if err := f.act("play"); err != nil {
		return err
	}
	if f.InStudio && tab == screens.Research {
		return f.act("research")
	}
	return nil
}

func (f *Frame) act(id string) error {
	if f.Screen == screens.Art && id != "back" {
		return f.artAction(id)
	}
	if f.Screen == screens.NameEntry {
		return f.editName(id)
	}
	if f.Screen == screens.Animations {
		g := &f.Gallery
		if g.Control(id) {
			return nil
		}
		if id == "anim-page" {
			first := (g.Index/screens.ClipsPerPage + 1) * screens.ClipsPerPage
			if first >= len(g.Clips) {
				first = 0
			}
			g.Select(first)
			f.focusID(id)
			return nil
		}
		if strings.HasPrefix(id, "clip-") {
			for i := range g.Clips {
				if id == fmt.Sprintf("clip-%d", i) {
					g.Select(i)
					return nil
				}
			}
		}
	}
	if url := links[id]; url != "" {
		f.openLink(url)
		return nil
	}
	switch id {
	case "delete":
		slot := f.DeleteSlot
		if f.Screen != screens.DeleteProfile || slot < 1 || slot > profile.Slots || !f.Created[slot-1] || f.Unavailable[slot-1] {
			return fmt.Errorf("invalid profile deletion")
		}
		if err := f.store.DeletePlayer(slot); err != nil {
			return err
		}
		f.Players[slot-1] = profile.Fresh(f.Machine.Language)
		f.Created[slot-1] = false
		f.back()
		f.focusID(fmt.Sprint(slot))
		f.notify("deleted")
	case "report":
		return f.reveal()
	case "exit":
		if f.InStudio && f.unsavedTicks > 0 {
			if err := f.savePlayer(); err != nil {
				return err
			}
		}
		return ebiten.Termination
	case "back":
		f.back()
	case "tools":
		if f.Machine.DevTools {
			f.push(screens.Tools)
		}
	case "view-art":
		if f.Screen != screens.Tools || !f.Machine.DevTools {
			return nil
		}
		items := data.ArtItems()
		picks, err := f.store.ArtPicks()
		if err != nil || len(items) == 0 {
			f.back()
			f.notify("artError")
			return nil
		}
		f.back()
		f.ArtReview = ui.ArtReview{Items: items, Picks: picks, Paused: f.Machine.ReducedMotion}
		f.ArtReview.Refresh()
		f.push(screens.Art)
	case "animations":
		if f.Screen == screens.Tools {
			f.back()
		}
		f.OpenAnimations()
	case "statement":
		f.push(screens.Statement)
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
		f.unsavedTicks = 0
		f.award = ui.Discovery{}
		f.Board = (ui.BoardView{}).Fit(f.Player().Research)
		f.Tree = ui.TreeView{}
		f.opening = ui.NewOpening(f.Player().Clicks)
		f.enter(screens.Operations)
	case "title":
		if f.InStudio && f.unsavedTicks > 0 {
			if err := f.savePlayer(); err != nil {
				return err
			}
		}
		f.title()
	case "operations", "research":
		if id == "operations" {
			f.award = ui.Discovery{}
		}
		if id == "research" {
			f.opening.SettleSale()
		}
		f.enter(screens.Screen(id))
	case "settings", "achievements", "language", "profiles", "quit":
		if id == "settings" && f.InStudio && f.unsavedTicks > 0 {
			if err := f.savePlayer(); err != nil {
				return err
			}
		}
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
	case "motion":
		f.Machine.ReducedMotion = !f.Machine.ReducedMotion
		return f.store.SaveMachine(f.Machine)
	case "speed":
		f.Machine.AnimationSpeed = (f.Machine.AnimationSpeed + 1) % 3
		return f.store.SaveMachine(f.Machine)
	case "fullscreen":
		f.Machine.Fullscreen = !f.Machine.Fullscreen
		return f.store.SaveMachine(f.Machine)
	case "dev-tools":
		f.Tree = ui.TreeView{}
		f.Machine.DevTools = !f.Machine.DevTools
		f.focusID("dev-tools")
		f.debug = false
		return f.store.SaveMachine(f.Machine)
	case "music", "sounds":
		return f.act("toggle-" + id)
	case "style-3":
		f.Machine.ManualLabels = false
		f.Machine.PadStyle = 0
		return f.store.SaveMachine(f.Machine)
	case "style-0", "style-1", "style-2":
		f.Machine.ManualLabels = true
		f.Machine.PadStyle = int(id[len(id)-1] - '0')
		return f.store.SaveMachine(f.Machine)
	case "reset":
		f.Player().Bindings = profile.Defaults()
		return f.savePlayer()
	case "tree-left", "tree-right":
		delta := 1
		if id == "tree-left" {
			delta = -1
		}
		f.scrollTree(delta)
	case "tree-reveal":
		if f.Machine.DevTools {
			if f.Screen == screens.Tools {
				f.back()
			}
			f.Tree = ui.TreeView{Reveal: !f.Tree.Reveal}
			f.focusID("tools")
		}
	case "tree-buy":
		p := f.Player()
		if p.BuyResearch(f.Tree.Selected) {
			f.Board = f.Board.Fit(p.Research)
			f.award = f.Tree.Celebrate(f.Tree.Selected, f.Machine.ReducedMotion)
			f.focusID("research")
			f.focusID("tech." + f.Tree.Selected)
			return f.savePlayer()
		}
	case "hire-worker":
		if f.Screen == screens.Hire && f.Player().Hire(f.HireRole) {
			if err := f.savePlayer(); err != nil {
				return err
			}
			f.back()
		}
	case "sling":
		p := f.Player()
		paused := p.Agents.Paused()
		payout := p.Marketing()
		f.opening.Click(p.Clicks, payout)
		if paused && !p.Agents.Paused() {
			f.opening.Payment(p.Agents.Bill())
		}
		if p.Clicks == profile.ClicksPerSale {
			p.Awards = maps.Clone(p.Awards)
			achieve.Award(p.Awards, achieve.FirstToken)
		}
		f.focusID("sling")
		return f.savePlayer()
	default:
		if key, ok := strings.CutPrefix(id, "tech."); ok && f.Screen == screens.Research {
			f.Tree.Selected = key
			if f.focus >= 0 {
				f.Tree.Show(f.Page().Buttons[f.focus], f.Player().Research)
			}
			f.focusID(id)
			if !f.mouse {
				f.focusID("tree-buy")
			}
			return nil
		}
		if role, ok := strings.CutPrefix(id, "role."); ok {
			if _, hireable := profile.JobFor(role); hireable {
				f.HireRole = role
				f.opening.SettleSale()
				f.push(screens.Hire)
				return nil
			}
		}
		if slices.Contains(screens.BindingIDs[:], id) {
			f.Capture = id
			f.Countdown = 300
			return nil
		}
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
			if id == fmt.Sprintf("delete-%d", i+1) && f.Created[i] && !f.Unavailable[i] {
				f.DeleteSlot = i + 1
				f.push(screens.DeleteProfile)
				return nil
			}
			if id == fmt.Sprintf("rename-%d", i+1) && !f.Unavailable[i] {
				f.Editor = screens.StartName(i+1, f.Players[i].Name)
				f.push(screens.NameEntry)
				f.focusID("key-q")
				return nil
			}
			if id == fmt.Sprint(i+1) && !f.Unavailable[i] {
				f.Slot = i + 1
				f.back()
				return f.savePlayer()
			}
		}
		if f.Screen == screens.Operations && (id == "builder" || strings.HasPrefix(id, "role.")) {
			f.notify("unfinished")
			f.toast = 90
			return nil
		}
		return fmt.Errorf("unknown action %q", id)
	}
	return nil
}

func (f *Frame) artAction(id string) error {
	a := &f.ArtReview
	switch id {
	case "art-prev", "art-next":
		delta := 1
		if id == "art-prev" {
			delta = -1
		}
		a.Index = (a.Index + delta + len(a.Items)) % len(a.Items)
		a.Legacy = false
	case "art-play":
		a.Paused = !a.Paused
		return nil
	case "art-step":
		a.Paused = true
		a.Tick = (a.Tick/10 + 1) * 10 % 60
		return nil
	case "art-bg":
		a.Ground = (a.Ground + 1) % 4
		return nil
	case "art-legacy":
		a.Legacy = !a.Legacy
	case "art-reload":
	default:
		if label, ok := strings.CutPrefix(id, "pick-"); ok && !a.Legacy {
			i := strings.Index("ABC", label)
			if len(label) != 1 || i < 0 || a.Images[i] == nil {
				return nil
			}
			next := maps.Clone(a.Picks)
			if next[a.Key()] == label {
				delete(next, a.Key())
			} else {
				next[a.Key()] = label
			}
			if err := f.store.SaveArtPicks(next); err != nil {
				return err
			}
			a.Picks = next
		}
		return nil
	}
	a.Refresh()
	f.focusID(id)
	return nil
}

func (f *Frame) editName(id string) error {
	e := &f.Editor
	switch id {
	case "back":
		f.back()
	case "saveName":
		i := e.Slot - 1
		next := f.Players[i]
		next.Name = strings.TrimSpace(string(e.Draft))
		if next.Name == "" {
			return nil
		}
		if next.Name != f.Players[i].Name {
			if err := f.store.SavePlayer(e.Slot, next); err != nil {
				return err
			}
			f.Players[i], f.Created[i] = next, true
		}
		f.back()

	case "erase":
		if n := len(e.Draft); n > 0 {
			e.Draft = e.Draft[:n-1]
			e.Flash, e.Ticks = id, 10
		}
	default:
		key, ok := strings.CutPrefix(id, "key-")
		if id == "space" {
			if len(e.Draft) == 0 {
				return nil
			}
			key = " "
		} else if !ok {
			return fmt.Errorf("unknown keyboard action %q", id)
		} else {
			key = strings.ToUpper(key)
		}
		if len(e.Draft) < screens.NameLimit {
			e.Draft = append(e.Draft, []rune(key)...)
			e.Flash, e.Ticks = id, 10
		}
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
	if f.Editor.Ticks > 0 {
		f.Editor.Ticks -= f.Machine.AnimationSpeed + 1
	}
	if f.Machine.ReducedMotion {
		f.Editor.Ticks = 0
	}
	if f.Screen == screens.Art && !f.ArtReview.Paused {
		f.ArtReview.Tick = (f.ArtReview.Tick + 1) % 60
	}
	if f.Screen == screens.Animations && !in.Click && !in.Accept && in.Button == 0 {
		f.Gallery.Tick()
	}
	before := *f
	checkpoint := false
	if f.Screen == screens.Operations || f.Screen == screens.Research {
		f.opening.Tick(f.Machine.AnimationSpeed)
		if f.Screen == screens.Research {
			f.award.Tick(f.Machine.AnimationSpeed, f.Machine.ReducedMotion)
		}
		var earned int
		checkpoint, earned = f.Player().Advance()
		if f.Player().Built > before.Player().Built {
			f.opening.VibeAge = 90
		}
		if earned > 0 && f.Screen == screens.Operations {
			f.opening.Sale(false, earned)
		} else if earned > 0 {
			f.opening.ResearchIncome(earned)
		}
		if f.Player().Agents.Spent != before.Player().Agents.Spent {
			f.opening.Payment(f.Player().Agents.Bill())
			// Upkeep can remove the focused buy button before input runs.
			if f.Screen == screens.Research && f.focus >= len(f.Page().Buttons) {
				f.focus = -1
				f.focusID("tech." + f.Tree.Selected)
			}
		}
		f.unsavedTicks++
	}
	err := f.step(in)
	if err == nil && f.InStudio && f.unsavedTicks > 0 && (checkpoint || f.unsavedTicks >= 300) {
		err = f.savePlayer()
	}

	var disk *os.PathError
	var rename *os.LinkError
	if errors.As(err, &disk) || errors.As(err, &rename) {
		log.Print(err)
		*f = before
		f.Capture = ""
		f.drag = ""
		f.push(screens.SaveError)
		return nil
	}
	return err
}

func (f *Frame) scrollTree(delta int) {
	next := max(0, min(f.Tree.Limit(f.Player().Research), f.Tree.Offset+delta*ui.ColumnWidth))
	if next != f.Tree.Offset {
		f.Tree.Offset = next
	}
	f.focusID("tree-right")
	if delta < 0 {
		f.focusID("tree-left")
	}
}

func (f *Frame) step(in Input) error {
	if f.Capture != "" {
		f.Countdown--
		if in.Button > 0 && in.Button <= profile.ButtonCount {
			f.Player().Bindings.Bind(slices.Index(screens.BindingIDs[:], f.Capture), in.Button-1)
			f.mouse, f.Pad, f.previous = false, true, in.Point
			f.Capture = ""
			return f.savePlayer()
		}
		if f.Countdown <= 0 || in.Click || in.Back {
			f.Capture = ""
		}
		return nil
	}
	if in.Wheel != 0 {
		in.Tab = in.Wheel
	}
	shortcut := ""
	if in.Button > 0 && !in.Click {
		bindings := f.Bindings()
		action := slices.Index(bindings[:], in.Button-1)
		in.Pad = true
		in.Accept = action == profile.Select
		in.Back = action == profile.Back
		switch action {
		case profile.Previous:
			in.Tab = -1
		case profile.Next:
			in.Tab = 1
		case profile.Options:
			switch f.Screen {
			case screens.Title, screens.Operations, screens.Research:
				shortcut = "settings"
			case screens.Settings:
				in.Back = true
			}
		case profile.Delete, profile.Space:
			if f.Screen == screens.NameEntry {
				shortcut = "erase"
				if action == profile.Space {
					shortcut = "space"
				}
			}
		}
	}

	if !in.Held || in.Click || in.Back || in.Accept || in.Button != 0 || in.Tab != 0 || in.DX != 0 || in.DY != 0 {
		f.pan = panGesture{}
	}
	if f.Screen == screens.Research && in.Tab != 0 && (in.Wheel != 0 || in.Pad) {
		f.mouse, f.Pad = in.Wheel != 0, in.Pad
		f.scrollTree(in.Tab)
		if f.mouse {
			f.previous = in.Point
			f.focus = f.Page().Hit(in.Point)
			f.age = 0
		}
		return nil
	}
	p := f.Page()
	if f.Screen == screens.Tools && in.Click && p.Hit(in.Point) < 0 {
		f.back()
		return nil
	}
	if f.toast > 0 && (!p.Modal || f.notice != "first") {
		f.toast--
	}
	if in.Debug && f.Machine.DevTools {
		f.debug = !f.debug
	}
	old := f.focus
	f.held = in.Held
	if in.Point != f.previous || in.Click {
		f.mouse = true
		f.Pad = false
		f.previous = in.Point
	}
	if !in.Click && (in.Button > 0 || in.Accept || in.Back || in.Tab != 0 || in.DX != 0 || in.DY != 0) {
		f.mouse = false
		f.Pad = in.Pad
		f.drag = ""
		if f.focus < 0 && in.Button > 0 && !in.Accept && in.Tab == 0 {
			f.focus = 0
		}
	}
	if shortcut != "" {
		return f.activate(shortcut)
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
		if f.panBoard(p, in) {
			return nil
		}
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
	if !f.mouse && f.Screen == screens.Research && f.focus >= 0 && (in.Tab != 0 || in.DX != 0 || in.DY != 0) {
		if b := p.Buttons[f.focus]; b.Kind == "technology" && f.Tree.Show(b, f.Player().Research) {
			p = f.Page()
			f.focusID(b.ID)
		}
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
		if p.Buttons[f.focus].Disabled {
			return nil
		}
		return f.activate(p.Buttons[f.focus].ID)
	}
	return nil
}

func (f *Frame) activate(id string) error {
	err := f.act(id)
	if err == nil && f.OnSelect != nil {
		f.OnSelect()
	}
	return err
}

// Window close and the Quit button use the same safe default.
func (f *Frame) RequestClose() {
	if f.Screen == screens.Exit {
		return
	}
	f.Capture = ""
	f.push(screens.Exit)
}
func (f *Frame) Update() error {
	in := f.devices.poll()
	f.DetectedStyle = f.devices.style
	err := f.Step(in)
	mode := ebiten.CursorModeVisible
	if f.Pad {
		mode = ebiten.CursorModeHidden
	}
	if ebiten.CursorMode() != mode {
		ebiten.SetCursorMode(mode)
	}
	shape := ebiten.CursorShapeDefault
	if f.pan.active {
		shape = ebiten.CursorShapeMove
		if f.pan.thumb || f.Screen == screens.Research {
			shape = ebiten.CursorShapeEWResize
		}
	} else if f.mouse && f.focus >= 0 && !f.Page().Buttons[f.focus].Disabled {
		shape = ebiten.CursorShapePointer
	}
	ebiten.SetCursorShape(shape)
	return err
}

func (f *Frame) notify(key string) { f.notice = key; f.toast = 160 }

func (f *Frame) Draw(dst *ebiten.Image, r ui.Renderer) {
	p := f.Page()
	if f.Screen == screens.Crashed {
		r.DrawFault(dst, p, f.focus)
		return
	}
	if f.Screen == screens.Art {
		r.DrawArt(dst, f.ArtReview)
	} else if f.Screen == screens.Tools {
		studio := f.State
		studio.Screen = screens.Operations
		if len(f.stack) > 0 && f.stack[len(f.stack)-1].screen == screens.Research {
			studio.Screen = screens.Research
		}
		background := studio.Page()
		r.Studio(dst, background, f.opening, f.Board, *f.Player(), studio.Screen == screens.Operations, f.Machine.ReducedMotion, -1, false, f.Word)
		if studio.Screen == screens.Research {
			r.DrawTree(dst, background, f.Tree, f.Player().Research, -1)
		}
		r.Draw(dst, background, -1, false, false)
		ui.DrawTools(dst)
	} else if f.Screen == screens.Animations {
		r.DrawGallery(dst, f.Gallery)
	} else if f.Screen == screens.Hire {
		studio := f.State
		studio.Screen = screens.Operations
		background := studio.Page()
		r.Studio(dst, background, f.opening, f.Board, *f.Player(), true, f.Machine.ReducedMotion, -1, false, f.Word)
		r.Draw(dst, background, -1, false, false)
	} else if f.Screen == screens.Operations || f.Screen == screens.Research {
		board := f.Board
		if f.Screen == screens.Research {
			board.X = f.Tree.Offset
			board.Y = 0
		}
		r.Studio(dst, p, f.opening, board, *f.Player(), f.Screen == screens.Operations, f.Machine.ReducedMotion, f.focus, f.held, f.Word)
		if f.Screen == screens.Research {
			r.DrawTree(dst, p, f.Tree, f.Player().Research, f.focus)
		}
	} else {
		r.Background(dst, f.InStudio && !p.Modal, p.Front)
		if f.InStudio && !p.Modal {
			ui.Bar(dst)
		}
	}
	r.Draw(dst, p, f.focus, f.held && !f.Machine.ReducedMotion, f.debug)
	if f.toast > 0 && (!p.Modal || f.notice != "first") {
		y := 190
		if f.notice == "unfinished" {
			y = 343
		}
		if p.Modal || p.Front {
			y = 90
		}
		r.Notice(dst, f.Word(f.notice), y)
	} else if f.Screen == screens.Operations || f.Screen == screens.Research {
		if f.award.ID != "" && f.Screen == screens.Research {
			r.Discovery(dst, f.award, f.Player().Research, f.Word)
		}
		if !f.pan.active && (f.Screen == screens.Research || f.Player().Clicks != profile.ClicksPerSale) {
			var b ui.Button
			if f.focus >= 0 {
				b = p.Buttons[f.focus]
			} else if f.mouse {
				b = ui.MeterTip(f.previous, f.Board, f.Screen == screens.Operations, *f.Player(), f.Word)
			}
			if (f.award.ID == "" || b.ID != "tech."+f.award.ID) && (f.age > 12 || f.Pad) && !f.held {
				r.GameplayTip(dst, b, *f.Player(), f.Tree, f.Word)
			}
		}
	} else if f.age > 40 && f.focus >= 0 && p.Buttons[f.focus].Tip != "" {
		y := 750
		if p.Front {
			y = 935
		}
		r.Tooltip(dst, p.Buttons[f.focus], y)
	}
}
