package game

import (
	"reflect"
	"testing"

	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/screens"
)

func TestAnimationViewer(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	click(t, f, "play", "sling", "settings")
	if err := f.act("animations"); err != nil || f.Screen != screens.Settings {
		t.Fatal("unguarded gallery")
	}
	click(t, f, "dev-tools", "animations")
	if f.Screen != screens.Animations || f.Gallery.Paused {
		t.Fatal("gallery did not start")
	}
	click(t, f, "anim-prev")
	last := f.Gallery.Current().Frames - 1
	if !f.Gallery.Paused || f.Gallery.Frame != last {
		t.Fatal("reverse wrap")
	}
	drive(t, f, Input{Held: true}, Input{})
	if f.Gallery.Frame != last {
		t.Fatal("pause drift")
	}
	click(t, f, "anim-next")
	if f.Gallery.Frame != 0 {
		t.Fatal("forward wrap")
	}
	click(t, f, "clip-1", "anim-smaller", "anim-bg", "anim-rate", "anim-replay")
	if f.Gallery.Index != 1 || f.Gallery.Pixels() == f.Gallery.Current().Size || f.Gallery.Ground != 1 || f.Gallery.Frame != 0 || f.Gallery.Paused {
		t.Fatal("playback controls")
	}
	for range f.Gallery.Current().Hold {
		drive(t, f, Input{})
	}
	if f.Gallery.Frame != 2 {
		t.Fatal("double speed", f.Gallery.Frame)
	}
	f.RequestClose()
	click(t, f, "back")
	if f.Screen != screens.Animations || f.Gallery.Frame != 2 {
		t.Fatal("lost gallery on cancel")
	}
	drive(t, f, press(profile.East))
	if f.Screen != screens.Settings || f.Page().Buttons[f.focus].ID != "animations" {
		t.Fatal("lost return focus")
	}
	click(t, f, "back")
	if f.Screen != screens.Operations || f.Player().Clicks != 1 || !reflect.DeepEqual(f.Player(), open(t, store).Player()) {
		t.Fatal("preview changed player state")
	}
}
