package screens

import (
	"fmt"

	"github.com/curiousjc/slopdev/internal/ui"
)

const ClipsPerPage = 6

func (s *State) animations(p *ui.Page) {
	w, g := s.Word, s.Gallery
	p.Say(w("animations"), 255, 76, 52, 440, true)
	start := g.Index / ClipsPerPage * ClipsPerPage
	for i := start; i < min(start+ClipsPerPage, len(g.Clips)); i++ {
		p.Add(fmt.Sprintf("clip-%d", i), g.Clips[i].Name, 255, 180+(i-start)*100, 426, 72, false, "")
		p.Buttons[len(p.Buttons)-1].Selected = i == g.Index
	}
	if len(g.Clips) > ClipsPerPage {
		p.Add("anim-page", w("moreClips"), 255, 790, 426, 68, false, "")
	}
	p.Add("back", w("back"), 255, 941, 426, 78, false, "")
	c := g.Current()
	p.Say(c.Name, 885, 39, 48, 645, false)
	p.Say(fmt.Sprintf(w("animFrame"), g.Frame+1, c.Frames), 1610, 39, 35, 485, true)
	play := "pause"
	if g.Paused {
		play = "play"
	}
	for i, b := range []struct{ id, label string }{
		{"anim-prev", w("prevFrame")}, {"anim-play", w(play)}, {"anim-next", w("nextFrame")}, {"anim-replay", w("replay")}, {"anim-rate", w("rate") + "  " + g.Rate()},
	} {
		p.Add(b.id, b.label, 685+i*262, 883, 240, 66, i == 1, "")
	}
	p.Add("anim-smaller", "−", 620, 977, 110, 62, false, "")
	p.Say(fmt.Sprintf("%d px", g.Pixels()), 823, 977, 36, 220, false)
	p.Add("anim-larger", "+", 1026, 977, 110, 62, false, "")
	p.Add("anim-bg", w("background")+"   "+w(g.Background()), 1492, 977, 732, 62, false, "")
}
