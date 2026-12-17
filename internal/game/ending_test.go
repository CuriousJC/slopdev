package game

import (
	"image"
	"testing"

	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/screens"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestLastConsumer(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	f.Player().Finale = &profile.Finale{Consumers: 1, Games: 17, TokensEarned: 48, Research: 8, Technologies: 9}
	if err := f.savePlayer(); err != nil {
		t.Fatal(err)
	}
	click(t, f, "play", "confirm-end")
	if f.Page().Buttons[f.focus].ID != "back" {
		t.Fatal("unsafe default")
	}
	drive(t, f, Input{Point: image.Pt(960, 666), Click: true})
	if f.Screen != screens.ConfirmEnd || f.Player().Finale.Consumers != 1 {
		t.Fatal("double click committed")
	}
	drive(t, f, Input{Back: true})
	if f.Screen != screens.FinalChoice {
		t.Fatal("cancel")
	}
	click(t, f, "confirm-end", "convert")
	if f.Screen != screens.Ending || f.Player().Finale.Consumers != 0 {
		t.Fatal("no ending")
	}
	if err := f.act("convert"); err == nil {
		t.Fatal("duplicate conversion")
	}
	click(t, f, "recap", "title")
	f = open(t, store)
	click(t, f, "play")
	if f.Screen != screens.Recap || f.Player().Finale.Games != 17 || f.Player().Finale.Consumers != 0 {
		t.Fatal("did not resume completed studio")
	}
	click(t, f, "title", "profiles", "2", "play", "sling", "sling", "sling", "demo-recap")
	if f.Screen != screens.Recap || f.Player().Finale != nil {
		t.Fatal("demo reached full ending")
	}
	click(t, f, "back")
	if f.Screen != screens.Operations {
		t.Fatal("demo back")
	}
}

func TestFailedConversionSave(t *testing.T) {
	f := open(t, profile.Store{Root: t.TempDir()})
	f.Player().Finale = &profile.Finale{Consumers: 1, Games: 17}
	click(t, f, "play", "confirm-end")
	f.store.Root = f.store.Root + "/machine.json"
	if err := f.act("convert"); err == nil || f.Player().Finale.Consumers != 1 || f.Screen != screens.ConfirmEnd {
		t.Fatal("failed save committed conversion")
	}
}

func TestCrashHasNoReturn(t *testing.T) {
	f := NewFault(screens.Fault{Screen: "operations", Phase: "update"}, "es")
	if len(f.Page().Buttons) != 1 || f.Page().Buttons[0].ID != "exit" {
		t.Fatal("offered missing report")
	}
	if err := f.Step(Input{Back: true}); err != ebiten.Termination {
		t.Fatal(err)
	}
}
