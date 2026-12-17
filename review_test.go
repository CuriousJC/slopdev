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
	sheet := ebiten.NewImage(1280, 1440)
	for i, ids := range [][]string{nil, {"profiles"}, {"1"}, {"research"}, {"settings", "language"}, {"back", "operations", "sling", "sling"}, {"sling"}, {"achievements"}} {
		for _, id := range ids {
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
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(1.0/3, 1.0/3)
		op.GeoM.Translate(float64(i%2*640), float64(i/2*360))
		sheet.DrawImage(dst, op)
	}
	img := image.NewRGBA(sheet.Bounds())
	sheet.ReadPixels(img.Pix)
	if r.err = os.MkdirAll(".scratch", 0700); r.err != nil {
		return
	}
	f, err := os.Create(".scratch/screens.png")
	if err != nil {
		r.err = err
		return
	}
	defer f.Close()
	r.err = png.Encode(f, img)
}

func TestReview(t *testing.T) {
	r := &review{}
	var err error
	r.frame, err = game.New(profile.Store{Root: t.TempDir()})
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
