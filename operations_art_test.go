package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"testing"

	"github.com/curiousjc/slopdev/data"
)

func TestWorkerArt(t *testing.T) {
	for _, w := range data.Workers {
		if w.Art == "" {
			continue
		}
		if _, err := files.ReadFile("assets/operations/" + w.Art + ".png"); err != nil {
			t.Errorf("%s: %v", w.ID, err)
		}
	}
}

func TestMatchedTokens(t *testing.T) {
	decode := func(path string, size int) image.Image {
		t.Helper()
		im, err := png.Decode(bytes.NewReader(read("assets/operations/" + path + ".png")))
		if err != nil || im.Bounds() != image.Rect(0, 0, size, size) {
			t.Fatalf("%s: expected %d square PNG (%v)", path, size, err)
		}
		return im
	}
	var gold [6]image.Rectangle
	for _, id := range []string{"slop-token", "vibe-token"} {
		master := decode(id, 1024)
		for i := range 6 {
			path := fmt.Sprintf("spins/%s-%03d", id, i*30)
			frame := decode(path, 256)
			var box image.Rectangle
			var difference float64
			for y := range 256 {
				for x := range 256 {
					r, g, b, a := frame.At(x, y).RGBA()
					if a >= 32768 {
						box = box.Union(image.Rect(x, y, x+1, y+1))
					}
					if i == 0 {
						mr, mg, mb, _ := master.At(x*4+2, y*4+2).RGBA()
						difference += math.Abs(float64(mr)-float64(r)) + math.Abs(float64(mg)-float64(g)) + math.Abs(float64(mb)-float64(b))
					}
				}
			}
			if difference/(256*256*3*65535) > .035 {
				t.Errorf("%s differs from the chosen master", path)
			}
			if box.Dy() < 228 || box.Dy() > 232 || box.Min.X+box.Max.X != 256 || box.Min.Y+box.Max.Y != 256 {
				t.Errorf("%s registration %v", path, box)
			}
			if id == "slop-token" {
				gold[i] = box
			} else if gold[i] != box {
				t.Errorf("unmatched rims at %d: %v %v", 30*i, gold[i], box)
			}
		}
	}
}
