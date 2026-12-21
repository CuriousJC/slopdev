package ui

import (
	"bytes"
	"errors"
	"fmt"
	"image/png"
	"io/fs"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

// NewGallery reads optional, unfiled art only when the developer opens the
// viewer. Missing or incomplete sets must never prevent normal play.
func NewGallery(root fs.FS, word func(string) string) Gallery {
	var clips []Clip
	dirs, err := fs.ReadDir(root, ".")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Print(err)
	}
	for _, dir := range dirs {
		if !dir.IsDir() {
			continue
		}
		name := dir.Name()
		files, err := fs.Glob(root, name+"/*.png")
		if err != nil || len(files) == 0 {
			continue
		}
		if name == "gold" {
			files = nil
			for _, suffix := range []string{"000", "030", "060", "090", "120", "150", "hero", "tiny"} {
				files = append(files, "gold/slop-token-"+suffix+".png")
			}
		}
		frames, err := readFrames(root, files)
		if err != nil {
			log.Printf("animation %s: %v", name, err)
			continue
		}
		if name == "gold" {
			clips = append(clips, sequence(name+" / "+word("coinFlip"), frames[:6]), tokenBloom(name+" / "+word("coinBloom"), frames[6], frames[7]), rain(name+" / "+word("coinRain"), frames[:6], frames[7]))
		} else {
			clips = append(clips, sequence(name, frames))
		}
	}
	clips = append(clips,
		Clip{word("tileBloom"), 80, 1, 330, func(r Renderer, dst *ebiten.Image, i, size int) {
			x, y := center(dst)
			if i > 0 {
				r.medallion(dst, x, y, pop(float64(i)/24)*float32(size)/TileSize, false, word("button"))
			}
		}},
		Clip{word("saleWires"), 75, 1, 476, func(r Renderer, dst *ebiten.Image, i, size int) {
			x, y := center(dst)
			s := float32(size) / 476
			wire(dst, x+155*s, y+167*s, x+155*s, y-145*s, s, float64(i))
			wire(dst, x+155*s, y-145*s, x-230*s, y-145*s, s, float64(i)-22)
			r.delivery(dst, x+155*s, y+167*s, x+155*s, y-145*s, s, float64(i))
			r.delivery(dst, x+155*s, y-145*s, x-230*s, y-145*s, s, float64(i)-22)
		}},
		tokenBloom(word("demoCoin"), nil, nil),
		Clip{word("pairedSpin"), 6, 6, 120, func(r Renderer, dst *ebiten.Image, i, size int) {
			x, y := center(dst)
			for j, id := range []string{"slop-token", "vibe-token"} {
				sprite(dst, r.Spins[id][i], float64(x)+float64(2*j-1)*float64(size)*.62, float64(y), float64(size)/footprint, 0)
			}
		}})
	return Gallery{Clips: clips}
}

func readFrames(root fs.FS, files []string) ([]*ebiten.Image, error) {
	var frames []*ebiten.Image
	pixels := 0
	for _, path := range files {
		raw, err := fs.ReadFile(root, path)
		if err != nil {
			return nil, err
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(raw))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if cfg.Width > 4096 || cfg.Height > 4096 || pixels+cfg.Width*cfg.Height > 32<<20 {
			return nil, fmt.Errorf("%s exceeds preview size limit", path)
		}
		pixels += cfg.Width * cfg.Height
		src, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		frames = append(frames, ebiten.NewImageFromImage(src))
	}
	return frames, nil
}
