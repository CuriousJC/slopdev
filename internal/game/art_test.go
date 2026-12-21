package game

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/curiousjc/slopdev/data"
	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/research"
	"github.com/curiousjc/slopdev/internal/screens"
)

func TestUnfinishedWorkers(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	f.Player().Clicks = 3000
	f.Player().Built = 100
	for _, node := range research.Tree {
		if node.ID != "engineering" && !f.Player().BuyResearch(node.ID) {
			t.Fatal(node.ID)
		}
	}
	click(t, f, "play")
	balance := f.Player().Balance()
	for _, id := range []string{"builder", "role.machine"} {
		f.toast = 0
		click(t, f, id, id)
		if f.Screen != screens.Operations || f.notice != "unfinished" || f.toast == 0 || f.Player().Balance() != balance {
			t.Fatal(id)
		}
	}
	click(t, f, "role.marketing", "back", "sling")
	if f.Player().Clicks != 3001 {
		t.Fatal("input blocked")
	}
	f = open(t, store)
	click(t, f, "play", "role.artist", "back", "settings", "title", "profiles", "2", "play")
	if f.Player().Balance() != -10 || hasControl(f, "role.artist") {
		t.Fatal("slot leak")
	}
}

func TestArtReview(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPDEV_ART", dir)
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	click(t, f, "play", "settings", "dev-tools", "back", "tools")
	drive(t, f, Input{Click: true, Point: f.Board.Marketing()})
	if f.Screen != screens.Operations || f.Player().Clicks != 0 {
		t.Fatal("click through")
	}
	click(t, f, "tools", "view-art")
	if f.ArtReview.Delivered || hasControl(f, "pick-A") {
		t.Fatal("missing handoff")
	}
	item := data.ArtItems()[0]
	put := func(sub, file string, raw []byte) {
		base := filepath.Join(dir, sub, item.Batch)
		if err := os.MkdirAll(base, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(base, file), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 16, 16))); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"a", "b", "c"} {
		put("returns", item.ID+"-"+label+".png", buf.Bytes())
	}
	put("requests", "REQUEST.md", []byte("---\nstatus: open\n---"))
	click(t, f, "art-reload")
	if hasControl(f, "pick-A") {
		t.Fatal("partial preview")
	}
	put("requests", "REQUEST.md", []byte("\ufeff---\r\nstatus: delivered\r\n---"))
	click(t, f, "art-reload", "pick-A", "pick-B", "pick-C", "art-bg", "art-next", "art-prev", "back", "tools", "view-art")
	if f.ArtReview.Picks[f.ArtReview.Key()] != "C" {
		t.Fatal("lost choice")
	}
	put("returns", item.ID+"-a.png", []byte("broken"))
	click(t, f, "art-reload")
	if hasControl(f, "pick-A") || !hasControl(f, "pick-C") {
		t.Fatal("broken image handling")
	}
	click(t, f, "back", "research", "tools", "animations", "back")
	if f.Screen != screens.Research || f.Page().Buttons[f.focus].ID != "tools" {
		t.Fatal("return path")
	}
}
