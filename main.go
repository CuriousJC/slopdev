package main

import (
	"bytes"
	"embed"
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"github.com/curiousjc/slopdev/internal/crashlog"
	"github.com/curiousjc/slopdev/internal/game"
	"github.com/curiousjc/slopdev/internal/music"
	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gobold"
)

const (
	width  = ui.Width
	height = ui.Height
)

//go:embed assets/splash-*.png assets/duello.mid docs/art/capsule.png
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

type app struct {
	boot     *splash
	frame    *game.Frame
	player   *audio.Player
	renderer ui.Renderer
	loadErr  error
}

func (a *app) load() {
	defer close(a.boot.loaded)
	defer func() {
		if v := recover(); v != nil {
			a.loadErr = fmt.Errorf("loader: %v", v)
		}
	}()
	var err error
	a.player, err = music.Start(read("assets/duello.mid"), a.frame.Machine.Volume)
	if err != nil {
		log.Print(err)
	}
	a.renderer.Art = picture("docs/art/capsule.png")
	a.renderer.Font, a.loadErr = text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
}

func (a *app) Update() error {
	if a.boot != nil {
		if a.boot.update() {
			a.boot = nil
			return a.loadErr
		}
		return nil
	}
	before := a.frame.Machine
	if err := a.frame.Update(); err != nil {
		return err
	}
	if a.frame.Machine.Volume != before.Volume && a.player != nil {
		a.player.SetVolume(float64(a.frame.Machine.Volume) * 0.002)
	}
	if a.frame.Machine.Fullscreen != before.Fullscreen {
		ebiten.SetFullscreen(a.frame.Machine.Fullscreen)
	}
	return nil
}

func (a *app) Layout(int, int) (int, int) { return width, height }

func (a *app) Draw(dst *ebiten.Image) {
	if a.boot != nil {
		a.boot.draw(dst)
		return
	}
	a.frame.Draw(dst, a.renderer)
}

func (a *app) start() {
	a.boot = &splash{
		loaded:  make(chan struct{}),
		bulbOff: picture("assets/splash-bulb-off.png"),
		bulbOn:  picture("assets/splash-bulb-on.png"),
		logo:    picture("assets/splash-logo.png"),
		canvas:  ebiten.NewImage(width/splashPixel, height/splashPixel),
	}
	go a.load()
}

func run(root string) (err error) {
	a := &app{}
	defer func() {
		screen := "startup"
		if a.frame != nil {
			screen = string(a.frame.Screen)
		}
		if a.boot != nil {
			screen = "splash"
		}
		if v := recover(); v != nil {
			crashlog.Report(root, screen, v)
			err = fmt.Errorf("%v", v)
		} else if err != nil {
			crashlog.Report(root, screen, err)
		}
	}()
	a.frame, err = game.New(profile.Store{Root: root})
	if err != nil {
		return err
	}
	ebiten.SetWindowSize(1152, 648)
	ebiten.SetWindowTitle("slopdev")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetFullscreen(a.frame.Machine.Fullscreen)
	a.start()
	return ebiten.RunGame(a)
}

func main() {
	root := flag.String("save-dir", "", "override local save folder for testing")
	flag.Parse()
	if *root == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		*root = filepath.Join(dir, "slopdev")
	}
	if err := run(*root); err != nil {
		log.Fatal(err)
	}
}
