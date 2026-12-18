//go:build review

package main

import (
	"image"
	"image/png"
	"os"
	"testing"

	"github.com/curiousjc/slopdev/internal/game"
	"github.com/curiousjc/slopdev/internal/profile"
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

	routes := [][]string{
		{"lang-en"}, {"profiles"}, {"rename-1", "key-p", "key-i", "key-g"}, {"saveName", "delete-1"}, {"back", "1", "language"}, {"lang-en", "settings"},
		{"dev-tools"}, {"dev-tools", "tab-controls"}, {"style-1", "confirm"}, {"right-trigger"}, {"reset", "tab-credits"}, {"statement"}, {"back", "quit"}, {"back", "back", "play"},
		{"research"}, {"settings", "language", "lang-es"}, {"back", "operations", "sling", "sling", "sling"}, {"achievements"}, {"back", "demo-recap"}, {"back", "title", "language", "lang-en"},
		{"preview", "play"}, {"confirm-end"}, {"convert"}, {"recap"}, {"fault"},
	}
	sheet := ebiten.NewImage(1280, ((len(routes)+1)/2)*360)
	for i, ids := range routes {
		for _, id := range ids {
			switch id {
			case "right-trigger":
				r.err = r.frame.Step(game.Input{Pad: true, Button: profile.RightTrigger + 1})
				if r.err != nil {
					return
				}
				continue
			case "preview":
				r.frame.Player().Finale = previewFinale()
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
	ebiten.SetWindowSize(640, 360)
	if err = ebiten.RunGame(r); err != nil {
		t.Fatal(err)
	}
	if r.err != nil {
		t.Fatal(r.err)
	}
}
