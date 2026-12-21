package ui

import (
	"bytes"
	"image"
	"image/png"
	"testing"
	"testing/fstest"
)

func TestGallerySequences(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 5, 3))); err != nil {
		t.Fatal(err)
	}
	pic := &fstest.MapFile{Data: buf.Bytes()}
	files := fstest.MapFS{"pulse/02.png": pic, "pulse/01.png": pic, "broken/01.png": {Data: []byte("oops")}, "gold/slop-token-000.png": pic}
	word := func(key string) string { return key }
	g := NewGallery(files, word)
	if len(g.Clips) != 5 || g.Current().Name != "pulse" || g.Current().Frames != 2 {
		t.Fatal("missing sequence or partial set loaded")
	}
	for range 5 {
		g.Tick()
	}
	if g.Frame != 0 {
		t.Fatal("advanced early")
	}
	g.Tick()
	if g.Frame != 1 {
		t.Fatal("source frame held too long")
	}
	g.Control("anim-next")
	if g.Frame != 0 || !g.Paused {
		t.Fatal("step should wrap to frame zero and pause")
	}
	g.Control("anim-rate")
	g.Control("anim-rate")
	g.Control("anim-play")
	for range 24 {
		g.Tick()
	}
	if g.Frame != 1 {
		t.Fatal("quarter speed")
	}
	for _, id := range []string{"anim-larger", "anim-smaller"} {
		start := g.Pixels()
		for range sizes {
			g.Control(id)
		}
		if g.Pixels() != start {
			t.Fatal("size did not wrap")
		}
	}
	for _, suffix := range []string{"030", "060", "090", "120", "150", "tiny", "hero"} {
		files["gold/slop-token-"+suffix+".png"] = pic
	}
	g = NewGallery(files, word)
	if len(g.Clips) != 8 || g.Current().Name != "gold / coinFlip" || g.Current().Frames != 6 {
		t.Fatal("coin set incomplete")
	}
}
