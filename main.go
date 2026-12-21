package main

import (
	"bytes"
	"embed"
	"errors"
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
	"github.com/curiousjc/slopdev/internal/screens"
	"github.com/curiousjc/slopdev/internal/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const (
	width  = ui.Width
	height = ui.Height
)

//go:embed assets/operations/*.png assets/operations/spins/*.png assets/orb-*.png assets/glyph-*.png assets/splash-*.png assets/duello.mid docs/art/capsule.png assets/fonts/fredoka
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
	boot      *splash
	frame     *game.Frame
	score     music.Soundtrack
	renderer  ui.Renderer
	root      string
	tick      uint64
	failure   *game.Frame
	fallback  ui.Renderer
	loadFault *crashlog.Report
}

func (a *app) load() {
	defer close(a.boot.loaded)
	defer func() {
		if v := recover(); v != nil {
			report := crashlog.Capture("splash", "loader", 0, v)
			a.loadFault = &report
		}
	}()
	a.score.Start(read("assets/duello.mid"), a.frame.Machine.MusicLevel())
	click := music.NewClick()
	a.frame.OnSelect = func() {
		if !a.frame.Machine.SoundsMuted {
			click(a.frame.Machine.Sounds)
		}
	}
	a.renderer.Icons = map[string]*ebiten.Image{}
	for _, id := range []string{"discord", "youtube", "website"} {
		a.renderer.Icons[id] = picture("assets/glyph-" + id + ".png")
	}
	for _, id := range []string{"rainbow", "vitae"} {
		a.renderer.Icons[id] = picture("assets/orb-" + id + ".png")
	}
	for _, id := range []string{"slop-token", "vibe-token", "marketing", "builder", "marketing-agent", "guide", "options", "artist", "engineer", "designer", "marketer", "machine"} {
		a.renderer.Icons[id] = picture("assets/operations/" + id + ".png")
	}
	a.renderer.Spins = map[string][6]*ebiten.Image{}
	for _, id := range []string{"slop-token", "vibe-token"} {
		var views [6]*ebiten.Image
		for i := range views {
			views[i] = picture(fmt.Sprintf("assets/operations/spins/%s-%03d.png", id, 30*i))
		}
		a.renderer.Spins[id] = views
	}
	a.renderer.Art = picture("docs/art/capsule.png")
}

func (a *app) screen() string {
	if a.boot != nil {
		return "splash"
	}
	if a.frame == nil {
		return "startup"
	}
	return string(a.frame.Screen)
}

func (a *app) fail(report crashlog.Report) {
	if a.failure != nil {
		return
	}
	path := report.Save(a.root)
	log.Printf("slopdev stopped in %s (%s): %s, report %q", report.Screen, report.Phase, report.Error, path)
	lang := "en"
	if a.frame != nil {
		lang = a.frame.Machine.Language
		if a.frame.Slot > 0 && a.frame.Slot <= profile.Slots {
			lang = a.frame.Language()
		}
	}
	a.failure = game.NewFault(screens.Fault{Screen: report.Screen, Phase: report.Phase, Path: path}, lang)
}

func (a *app) guard(phase string) {
	if v := recover(); v != nil {
		a.fail(crashlog.Capture(a.screen(), phase, a.tick, v))
	}
}

func (a *app) Update() error {
	defer a.guard("update")
	if ebiten.IsWindowBeingClosed() {
		if a.failure != nil || a.boot != nil || a.frame == nil {
			return ebiten.Termination
		}
		a.frame.RequestClose()
		return nil
	}
	if a.failure != nil {
		return a.failure.Update()
	}
	a.tick++
	if a.boot != nil {
		steps := 1
		switch a.frame.Machine.AnimationSpeed {
		case 1:
			steps += int(a.tick % 2)
		case 2:
			steps = 2
		}
		for range steps {
			done := a.boot.update()
			// fadeFrom is set only after the loader has published both players.
			if a.boot.fadeFrom != 0 {
				remaining := splashFadeTicks - (a.boot.tick - a.boot.fadeFrom)
				a.score.FadeIntro(a.frame.Machine.MusicLevel(), float64(remaining)/splashFadeTicks)
			}
			if done {
				a.score.EndIntro()
				a.boot = nil
				if a.loadFault != nil {
					a.fail(*a.loadFault)
				} else {
					a.score.PlayTheme(a.frame.Machine.MusicLevel())
				}
				return nil
			}
		}
		return nil
	}
	before := a.frame.Machine
	if err := a.frame.Update(); err != nil {
		if errors.Is(err, ebiten.Termination) {
			return err
		}
		a.fail(crashlog.Capture(a.screen(), "update", a.tick, err))
		return nil
	}
	if a.frame.Machine.MusicLevel() != before.MusicLevel() {
		a.score.PlayTheme(a.frame.Machine.MusicLevel())
	}
	if a.frame.Machine.Fullscreen != before.Fullscreen {
		ebiten.SetFullscreen(a.frame.Machine.Fullscreen)
	}
	return nil
}

func (a *app) Layout(int, int) (int, int) { return width, height }

func (a *app) Draw(dst *ebiten.Image) {
	if a.failure != nil {
		a.failure.Draw(dst, a.fallback)
		return
	}
	defer a.guard("draw")
	if a.boot != nil {
		a.boot.draw(dst)
		return
	}
	a.frame.Draw(dst, a.renderer)
}

func (a *app) start() {
	a.renderer.Font = baseFont()
	if a.fallback.Font == nil {
		a.fallback.Font = baseFont()
	}
	a.boot = &splash{
		reduced: a.frame.Machine.ReducedMotion,
		loaded:  make(chan struct{}),
		bulbOff: picture("assets/splash-bulb-off.png"),
		bulbOn:  picture("assets/splash-bulb-on.png"),
		logo:    picture("assets/splash-logo.png"),
		canvas:  ebiten.NewImage(width/splashPixel, height/splashPixel),
	}
	go a.load()
}

func baseFont() *text.GoTextFaceSource {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(read("assets/fonts/fredoka/Fredoka.ttf")))
	if err != nil {
		panic(err)
	}
	return src
}

func (a *app) initialize() {
	defer a.guard("startup")
	var err error
	a.frame, err = game.New(profile.Store{Root: a.root})
	if err != nil {
		a.fail(crashlog.Capture("startup", "settings", 0, err))
		return
	}
	ebiten.SetFullscreen(a.frame.Machine.Fullscreen)
	a.start()
}

func run(root string, animations bool) (err error) {
	a := &app{root: root}
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("%v", v)
			crashlog.Capture(a.screen(), "runtime", a.tick, v).Save(root)
		} else if err != nil && !errors.Is(err, ebiten.Termination) {
			crashlog.Capture(a.screen(), "runtime", a.tick, err).Save(root)
		}
	}()
	a.fallback.Font = baseFont()
	ebiten.SetWindowSize(windowSize())
	ebiten.SetWindowTitle("slopdev " + crashlog.Version())
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	a.initialize()
	if animations && a.failure == nil {
		a.frame.OpenAnimations()
	}
	return ebiten.RunGame(a)
}

// DUELLO's launch policy leaves space for window borders and the taskbar.
func windowSize() (int, int) {
	if m := ebiten.Monitor(); m != nil {
		return fitWindow(m.Size())
	}
	return fitWindow(0, 0)
}

func fitWindow(w, h int) (int, int) {
	if w <= 0 || h <= 0 {
		return width * 3 / 4, height * 3 / 4
	}
	for n := 8; n > 2; n-- {
		x, y := width*n/8, height*n/8
		if x <= w-32 && y <= h-96 {
			return x, y
		}
	}
	return width / 4, height / 4
}

func previewFinale() *profile.Finale {
	return &profile.Finale{Consumers: 1, Games: 4127, TokensEarned: 8371102, Research: 114, Technologies: 117}
}

func main() {
	root := flag.String("save-dir", "", "override local save folder for testing")
	preview := flag.Bool("endgame-preview", false, "open a disposable studio with one remaining consumer")
	animations := flag.Bool("animations", false, "open the animation viewer with temporary developer settings")
	flag.Parse()
	if *animations && *preview {
		log.Fatal("choose one preview mode")
	}
	if *preview || *animations {
		dir, err := os.MkdirTemp("", "slopdev-preview-*")
		if err != nil {
			log.Fatal(err)
		}
		defer func() {
			// Preserve a crash report if the preview itself fails.
			if _, err := os.Stat(filepath.Join(dir, "crashes")); os.IsNotExist(err) {
				_ = os.RemoveAll(dir)
			}
		}()
		*root = dir
		store := profile.Store{Root: dir}
		if *animations {
			m, err := store.Machine()
			if err != nil {
				log.Fatal(err)
			}
			m.Language, m.DevTools = "en", true
			if err := store.SaveMachine(m); err != nil {
				log.Fatal(err)
			}
		} else {
			p, _, err := store.Player(1, "en")
			if err != nil {
				log.Fatal(err)
			}
			p.Finale = previewFinale()
			if err = store.SavePlayer(1, p); err != nil {
				log.Fatal(err)
			}
		}
	}
	if *root == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		*root = filepath.Join(dir, "slopdev")
	}
	if err := run(*root, *animations); err != nil {
		log.Fatal(err)
	}
}
