//go:build manualvisual

package main

import (
	"image"
	"image/png"
	"os"
	"strconv"
	"testing"

	"github.com/curiousjc/slopdev/internal/game"
	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/research"
	"github.com/curiousjc/slopdev/internal/scenario"
	"github.com/curiousjc/slopdev/internal/screens"
	"github.com/curiousjc/slopdev/internal/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

// Exercise the real layout and input path with a disposable save directory.
type review struct {
	app
	finished bool
	err      error
}

func (r *review) Update() error {
	if r.boot != nil {
		return r.app.Update()
	}
	if r.finished {
		return ebiten.Termination
	}
	return nil
}

func (r *review) Draw(dst *ebiten.Image) {
	if r.boot != nil {
		r.app.Draw(dst)
		return
	}
	if r.finished {
		return
	}
	r.finished = true
	if !r.score.ThemePlaying() {
		panic("splash did not hand off to the theme")
	}

	routes := [][]string{
		{"lang-en"}, {"profiles"}, {"rename-1", "key-p", "key-i", "key-g"}, {"saveName", "delete-1"}, {"back", "1", "language"}, {"lang-en", "settings"},
		{"dev-tools"}, {"animations", "flight"}, {"clip-1", "flight"}, {"clip-2", "anim-bg", "settle"}, {"back", "dev-tools", "tab-controls"}, {"style-1", "confirm"}, {"right-trigger"}, {"reset", "tab-credits"}, {"statement"}, {"back", "quit"}, {"back", "back", "play", "settle"},
		{"sling", "sling"}, {"sling", "flight"}, {"settle"}, {"sling"}, {"sling", "sling", "settle"},
		{"research"}, {"settings", "language", "lang-es"}, {"back", "operations"}, {"positive-balance", "settle"},
		{"research", "tech.marketing"}, {"tree-buy", "burst"}, {"flight"}, {"settings", "language", "lang-en", "dev-tools", "back", "tools", "tree-reveal", "settle", "settle"}, {"hover-cache"}, {"operations", "settle"}, {"research"},
		{"tree-right", "tree-right", "tree-right", "tree-right", "tech.consultants"},
		{"tree-right", "tree-right", "tree-right", "tech.space"},
		{"tree-right", "tree-right", "tree-right", "tech.end"},
		{"pan-board"}, {"operations", "pan-board"}, {"all-roles"}, {"studio-art"}, {"tools"}, {"view-art"}, {"art-prev", "art-step"}, {"art-next", "art-legacy"}, {"back", "role.machine"}, {"role.marketing"}, {"hire-worker", "settle", "settle", "settle", "hover-balance"}, {"shortage"}, {"settings", "dev-tools", "title", "achievements"}, {"back", "language", "lang-en"},
		{"preview", "play"}, {"confirm-end"}, {"convert"}, {"recap"}, {"fault"},
	}
	sheet := ebiten.NewImage(1280, ((len(routes)+1)/2)*360)
	for i, ids := range routes {
		for _, id := range ids {
			switch id {
			case "shortage":
				player := r.frame.Player()
				player.Agents.Spent += player.Balance()
				player.Agents.BillTicks = profile.Minute - 1
				if r.err = r.frame.Step(game.Input{Point: image.Pt(1000, 360)}); r.err != nil {
					return
				}
				continue
			case "studio-art":
				for range 32 {
					if r.err = r.frame.Step(game.Input{Point: image.Pt(1000, 375)}); r.err != nil {
						return
					}
				}
				continue
			case "all-roles":
				player := r.frame.Player()
				player.Clicks = 3000
				player.Built = 100
				for _, n := range research.Tree {
					if !player.Research.Owned(n.ID) {
						player.BuyResearch(n.ID)
					}
				}
				r.frame.Board = ui.BoardView{}.Fit(player.Research)
				for range 20 {
					if r.err = r.frame.Step(game.Input{Point: image.Pt(r.frame.Board.Engineer().X, 605)}); r.err != nil {
						return
					}
				}
				continue
			case "hover-cache", "burst", "hover-balance":
				pt, ticks := image.Pt(725, 312), 30
				if id == "hover-balance" {
					pt = image.Pt(230, 165)
				}
				if id == "burst" {
					pt, ticks = image.Pt(255, 928), 16
				}
				for range ticks {
					if r.err = r.frame.Step(game.Input{Point: pt}); r.err != nil {
						return
					}
				}
				continue
			case "settle", "flight":
				ticks := 125
				if id == "flight" {
					ticks = 34
				}
				for range ticks {
					if r.err = r.frame.Step(game.Input{}); r.err != nil {
						return
					}
				}
				continue
			case "pan-board":
				start := image.Pt(1060, 663)
				if r.frame.Screen == screens.Operations {
					start = image.Pt(1200, 663)
				}
				for _, in := range []game.Input{
					{Click: true, Held: true, Point: start},
					{Held: true, Point: image.Pt(1560, 712)},
					{Point: image.Pt(1560, 712)},
				} {
					if r.err = r.frame.Step(in); r.err != nil {
						return
					}
				}
				continue
			case "positive-balance":
				for range 9 * profile.ClicksPerSale {
					if r.err = r.frame.Step(game.Input{Accept: true}); r.err != nil {
						return
					}
				}
				continue
			case "right-trigger":
				r.err = r.frame.Step(game.Input{Pad: true, Button: profile.RightTrigger + 1})
				if r.err != nil {
					return
				}
				continue
			case "preview":
				ending, err := scenario.Find("last-customer")
				if err != nil {
					panic(err)
				}
				r.frame.Player().Finale = ending.Finale
				continue
			case "fault":
				// Simulate a missing renderer. Recover and draw with the fallback on the next frame.
				r.renderer.Art = nil
				r.app.Draw(dst)
				if r.failure == nil || r.failure.Fault.Path == "" {
					panic("missing draw report")
				}
				continue
			}
			found := false
			for _, b := range r.frame.Page().Buttons {
				if b.ID != id {
					continue
				}
				found = true
				r.err = r.frame.Step(game.Input{Point: b.Rect.Min.Add(b.Rect.Max).Div(2), Click: true})
				if r.err != nil {
					return
				}
				break
			}
			if !found {
				panic(id)
			}
		}
		r.app.Draw(dst)
		if len(ids) == 1 && ids[0] == "settle" {
			if r.err = saveReview(".scratch/first-token.png", dst); r.err != nil {
				return
			}
		}
		if ids[0] == "operations" && ids[1] == "settle" {
			if r.err = saveReview(".scratch/first-agent.png", dst); r.err != nil {
				return
			}
		} else if ids[0] == "shortage" || ids[0] == "role.marketing" || ids[0] == "hire-worker" || ids[0] == "all-roles" || ids[0] == "tree-buy" || ids[0] == "flight" || ids[0] == "hover-cache" {
			if r.err = saveReview(".scratch/"+ids[0]+".png", dst); r.err != nil {
				return
			}
		} else if ids[len(ids)-1] == "pan-board" {
			if r.err = saveReview(".scratch/panned-"+string(r.frame.Screen)+".png", dst); r.err != nil {
				return
			}
		} else if r.frame.Tree.Reveal && r.frame.Screen == screens.Research {
			if r.err = saveReview(".scratch/research-"+strconv.Itoa(r.frame.Tree.Offset/ui.ColumnWidth)+".png", dst); r.err != nil {
				return
			}
		}
		if ids[0] == "studio-art" || ids[0] == "tools" || ids[0] == "view-art" || ids[0] == "art-prev" || ids[0] == "art-next" {
			if r.err = saveReview(".scratch/"+ids[0]+".png", dst); r.err != nil {
				return
			}
		}
		if ids[0] == "animations" {
			if r.err = saveReview(".scratch/animations.png", dst); r.err != nil {
				return
			}
		}
		if ids[0] == "clip-1" || ids[0] == "clip-2" {
			if r.err = saveReview(".scratch/"+ids[0]+".png", dst); r.err != nil {
				return
			}
		}
		if i >= 16 && i <= 21 {
			if r.err = saveReview(".scratch/operations-"+strconv.Itoa(i-16)+".png", dst); r.err != nil {
				return
			}
		}
		if ids[0] == "rename-1" {
			if r.err = saveReview(".scratch/keyboard.png", dst); r.err != nil {
				return
			}
		}
		if ids[0] == "right-trigger" {
			if r.err = saveReview(".scratch/controls.png", dst); r.err != nil {
				return
			}
		}
		if r.failure != nil && ids[0] != "fault" {
			panic("unexpected crash in review")
		}
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(1.0/3, 1.0/3)
		op.GeoM.Translate(float64(i%2*640), float64(i/2*360))
		sheet.DrawImage(dst, op)
	}
	r.err = saveReview(".scratch/screens.png", sheet)
}

func saveReview(path string, src *ebiten.Image) error {
	img := image.NewRGBA(src.Bounds())
	src.ReadPixels(img.Pix)
	if err := os.MkdirAll(".scratch", 0700); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func TestReview(t *testing.T) {
	r := &review{}
	r.root = t.TempDir()
	var err error
	r.frame, err = game.New(profile.Store{Root: r.root})
	if err != nil {
		t.Fatal(err)
	}
	r.start()
	ebiten.SetWindowSize(windowSize())
	if err = ebiten.RunGame(r); err != nil {
		t.Fatal(err)
	}
	if r.err != nil {
		t.Fatal(r.err)
	}
}
