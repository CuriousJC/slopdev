package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"

	"github.com/curiousjc/slopdev/internal/music"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gobold"
)

const (
	width  = 1920
	height = 1080
	goal   = 3
)

//go:embed assets/splash-*.png assets/duello.mid docs/art/capsule.png data/lang/en/ui.json
var files embed.FS

func read(path string) []byte {
	b, err := files.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return b
}

func picture(path string) *ebiten.Image {
	img, err := png.Decode(bytes.NewReader(read(path)))
	if err != nil {
		panic(err)
	}
	return ebiten.NewImageFromImage(img)
}

type game struct {
	boot    *splash
	player  *audio.Player
	art     *ebiten.Image
	face    *text.GoTextFaceSource
	words   struct{ Button, Reward string }
	clicks  int
	hover   bool
	loadErr error
}

func newGame() *game {
	s := &splash{
		loaded:  make(chan struct{}),
		bulbOff: picture("assets/splash-bulb-off.png"),
		bulbOn:  picture("assets/splash-bulb-on.png"),
		logo:    picture("assets/splash-logo.png"),
		canvas:  ebiten.NewImage(width/splashPixel, height/splashPixel),
	}
	g := &game{boot: s}
	go func() {
		defer close(s.loaded)
		var err error
		g.player, err = music.Start(read("assets/duello.mid"))
		if err != nil {
			log.Print(err)
		}
		g.art = picture("docs/art/capsule.png")
		if err := json.Unmarshal(read("data/lang/en/ui.json"), &g.words); err != nil {
			g.loadErr = err
			return
		}

		g.face, g.loadErr = text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	}()
	return g
}

var button = image.Rect(630, 892, 1290, 1028)

func (g *game) input(x, y int, pressed bool) {
	r := button.Dy() / 2
	dx := x - max(button.Min.X+r, min(x, button.Max.X-r))
	dy := y - (button.Min.Y + r)
	g.hover = g.clicks < goal && dx*dx+dy*dy <= r*r
	if g.hover && pressed {
		g.clicks++
		if g.clicks == goal {
			g.hover = false
		}
	}
}

func (g *game) Update() error {
	if g.boot != nil {
		if g.boot.update() {
			g.boot = nil
			return g.loadErr
		}
		return nil
	}
	x, y := ebiten.CursorPosition()
	g.input(x, y, inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft))
	if g.hover {
		ebiten.SetCursorShape(ebiten.CursorShapePointer)
	} else {
		ebiten.SetCursorShape(ebiten.CursorShapeDefault)
	}
	return nil
}

func (g *game) Layout(int, int) (int, int) { return width, height }

var navy = color.RGBA{16, 38, 75, 255}

func pill(dst *ebiten.Image, y int, c color.RGBA) {
	r := float32(button.Dy() / 2)
	left, right := float32(button.Min.X)+r, float32(button.Max.X)-r
	vector.FillRect(dst, left, float32(y), right-left, r*2, c, true)
	for _, x := range []float32{left, right} {
		vector.FillCircle(dst, x, float32(y)+r, r, c, true)
	}
}

func (g *game) Draw(screen *ebiten.Image) {
	if g.boot != nil {
		g.boot.draw(screen)
		return
	}
	screen.Fill(navy)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	scale := float64(width) / float64(g.art.Bounds().Dx())
	op.GeoM.Scale(scale, scale)
	screen.DrawImage(g.art, op)
	vector.FillRect(screen, 0, 840, width, 240, navy, false)
	vector.FillRect(screen, 0, 840, width, 6, color.RGBA{21, 154, 255, 255}, false)
	label, ink := g.words.Reward, color.RGBA{255, 211, 38, 255}
	if g.clicks < goal {
		label = fmt.Sprintf("%s    %d / %d", g.words.Button, g.clicks, goal)
		fill := ink
		ink = navy
		y := button.Min.Y
		if g.hover {
			fill = color.RGBA{255, 228, 86, 255}
			if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
				y += 8
			}
		}
		pill(screen, button.Min.Y+12, color.RGBA{180, 109, 5, 255})
		pill(screen, y, fill)
	}
	opts := &text.DrawOptions{}
	opts.GeoM.Translate(width/2, 960)
	opts.PrimaryAlign = text.AlignCenter
	opts.SecondaryAlign = text.AlignCenter
	opts.ColorScale.ScaleWithColor(ink)
	text.Draw(screen, label, &text.GoTextFace{Source: g.face, Size: 64}, opts)
}

func main() {
	ebiten.SetWindowSize(1152, 648)
	ebiten.SetWindowTitle("slopdev")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(newGame()); err != nil {
		log.Fatal(err)
	}
}
