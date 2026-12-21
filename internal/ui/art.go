package ui

import (
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"os"
	"strings"

	"github.com/curiousjc/slopdev/data"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type ArtReview struct {
	Items             []data.ArtItem
	Index, Ground     int
	Images            [3]*ebiten.Image
	Spins             [3][]*ebiten.Image
	Tick              int
	Paused            bool
	Picks             map[string]string
	Delivered, Legacy bool
}

func (a ArtReview) Item() data.ArtItem { return a.Items[a.Index] }
func (a ArtReview) Key() string        { return a.Item().Batch + "/" + a.Item().ID }

func (a *ArtReview) Refresh() {
	dir := os.Getenv("SLOPDEV_ART")
	if dir == "" {
		dir = "D:/temp/slopdev-art"
	}
	a.load(os.DirFS(dir))
}

func (a *ArtReview) load(root fs.FS) {
	a.Images = [3]*ebiten.Image{}
	a.Spins = [3][]*ebiten.Image{}
	a.Tick = 0
	batch := a.Item().Batch
	if a.Legacy {
		batch = "207-slopdev-token"
	}
	raw, _ := fs.ReadFile(root, "requests/"+batch+"/REQUEST.md")
	header := strings.Split(strings.ReplaceAll(strings.TrimPrefix(string(raw), "\ufeff"), "\r", ""), "\n---")
	a.Delivered = strings.Contains("\n"+header[0]+"\n", "\nstatus: delivered\n")
	if !a.Delivered {
		return
	}
	for i, letter := range "abc" {
		if a.Item().Family == "spin" {
			var paths []string
			for _, coin := range []string{"slop-token", "vibe-token"} {
				for angle := 0; angle < 180; angle += 30 {
					paths = append(paths, fmt.Sprintf("returns/%s/%s-%c-%03d.png", batch, coin, letter, angle))
				}
			}
			if frames, err := readFrames(root, paths); err == nil {
				a.Spins[i] = frames
				a.Images[i] = frames[0]
			}
			continue
		}
		file := fmt.Sprintf("%s-%c.png", a.Item().ID, letter)
		if a.Legacy {
			file = []string{"slop-token-hero.png", "slop-token-000.png", "slop-token-tiny.png"}[i]
		}
		path := "returns/" + batch + "/" + file
		if info, err := fs.Stat(root, path); err != nil || info.Size() > 24<<20 {
			continue
		}
		if frames, err := readFrames(root, []string{path}); err == nil {
			a.Images[i] = frames[0]
		}
	}
}

func (a ArtReview) Controls(p *Page, w func(string) string) {
	item := a.Item()
	title := item.ID
	if a.Legacy {
		title = w("artLegacy")
	}
	p.Say(title, 960, 75, 56, 950, true)
	p.Say(fmt.Sprintf("%d / %d     •     %s px", a.Index+1, len(a.Items), item.Display), 960, 138, 30, 1000, false)
	p.Add("art-prev", "<", 104, 98, 112, 78, false, "")
	p.Add("art-next", ">", 1816, 98, 112, 78, false, "")
	for i, img := range a.Images {
		x := 350 + 610*i
		label := string("ABC"[i])
		if a.Legacy {
			label = []string{"1024", "256", "64"}[i] + " px"
		}
		if img == nil {
			key := "artWaiting"
			if a.Delivered {
				key = "artMissing"
			}
			p.Say(w(key), x, 469, 34, 500, false)
		}
		if a.Legacy || img == nil {
			p.Say(label, x, 848, 44, 430, true)
			continue
		}
		selected := a.Picks[a.Key()] == label
		text := fmt.Sprintf(w("artPick"), label)
		if selected {
			text = fmt.Sprintf(w("artPicked"), label)
		}
		p.Add("pick-"+label, text, x, 848, 420, 76, selected, "")
	}
	p.Add("back", w("back"), 215, 985, 300, 76, false, "")
	p.Add("art-bg", w(grounds[a.Ground]), 665, 985, 440, 76, false, "")
	p.Add("art-reload", w("artReload"), 1125, 985, 380, 76, false, "")
	if item.Family == "spin" {
		key := "pause"
		if a.Paused {
			key = "play"
		}
		p.Add("art-play", w(key), 1460, 985, 220, 76, false, "")
		p.Add("art-step", w("nextFrame"), 1730, 985, 240, 76, false, "")
	}
	if item.ID == "slop-token" {
		key := "artLegacy"
		if a.Legacy {
			key = "artOptions"
		}
		p.Add("art-legacy", w(key), 1600, 985, 460, 76, false, "")
	}
}

func (r Renderer) DrawArt(dst *ebiten.Image, a ArtReview) {
	dst.Fill(navy)
	for i, img := range a.Images {
		x := 350 + 610*i
		box := image.Rect(x-284, 186, x+284, 774)
		area := dst.SubImage(box).(*ebiten.Image)
		previewGround(area, box, a.Ground)
		edge := panel
		if !a.Legacy && a.Picks[a.Key()] == string("ABC"[i]) {
			edge = gold
		}
		vector.StrokeRect(dst, float32(box.Min.X), 186, 568, 588, 6, edge, false)
		if img == nil {
			pill(dst, image.Rect(x-243, 428, x+243, 510), navy)
		}
		if frames := a.Spins[i]; len(frames) == 12 {
			for j := range 2 {
				face := frames[j*6+a.Tick/10%6]
				cx := float64(x - 135 + 270*j)
				sprite(dst, face, cx, 366, 256, 0)
				sprite(dst, face, cx, 582, 120/footprint, 0)
				sprite(dst, face, cx-25, 708, 48/footprint, 0)
				sprite(dst, face, cx+35, 708, 24/footprint, 0)
			}
		} else if img != nil {
			sprite(dst, img, float64(x), 437, 480, 0)
			for j, size := range []float64{24, 48, 120} {
				sprite(dst, img, float64(x-135+j*120), 700, size, 0)
			}
		}
	}
}

func DrawTools(dst *ebiten.Image) {
	vector.FillRect(dst, 0, 90, Width, Height-90, color.RGBA{4, 17, 48, 125}, false)
	vector.FillRect(dst, 568, 90, 420, 332, blue, false)
	vector.FillRect(dst, 574, 90, 408, 326, navy, false)
}
