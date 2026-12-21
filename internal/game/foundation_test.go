package game

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/screens"
)

func TestDeleteAndClose(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	click(t, f, "play", "sling", "settings", "title", "profiles", "rename-2", "key-x", "saveName", "delete-1")
	if f.Screen != screens.DeleteProfile || f.Page().Buttons[f.focus].ID != "back" {
		t.Fatal("unsafe default")
	}
	f.RequestClose()
	f.RequestClose()
	drive(t, f, press(profile.East), press(profile.East))
	if f.Screen != screens.Profiles || f.Player().Clicks != 1 {
		t.Fatal("cancel or close")
	}
	click(t, f, "delete-1")
	drive(t, f, press(profile.South))
	if f.Screen != screens.Profiles || !f.Created[0] {
		t.Fatal("confirm accepted by default")
	}
	click(t, f, "delete-1", "delete")
	if f.Created[0] || f.Player().Clicks != 0 || f.Players[1].Name != "X" {
		t.Fatal("slot isolation")
	}
	for _, name := range []string{"profile.json", "profile.json.bak"} {
		if _, err := os.Stat(filepath.Join(store.Root, "profiles", "1", name)); !os.IsNotExist(err) {
			t.Fatal(name, err)
		}
	}
	f = open(t, store)
	if f.Created[0] || f.Players[1].Name != "X" {
		t.Fatal("deleted slot returned")
	}
}

func TestRecoverTornSave(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	click(t, f, "play", "sling", "sling")
	path := filepath.Join(store.Root, "profiles", "1", "profile.json")
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	f = open(t, store)
	if f.Player().Clicks != 1 || f.notice != "recovered" {
		t.Fatal("missing recovery")
	}
	if files, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "damaged-*")); len(files) != 1 {
		t.Fatal("lost original")
	}
	if err := os.WriteFile(path, []byte(`{"Version":2}`), 0600); err != nil {
		t.Fatal(err)
	}
	if !open(t, store).Unavailable[0] {
		t.Fatal("downgraded newer save")
	}
}

func TestSaveFailureIsRecoverable(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	click(t, f, "play", "sling", "sling")
	f.store.Root = filepath.Join(store.Root, "machine.json")
	click(t, f, "sling")
	if f.Screen != screens.SaveError || f.Player().Clicks != 2 || len(f.Player().Awards) != 0 {
		t.Fatal("uncommitted state escaped")
	}
	f.store = store
	click(t, f, "back", "sling")
	if open(t, store).Player().Clicks != 3 {
		t.Fatal("retry")
	}
}

func TestPresentationAndAutoLabels(t *testing.T) {
	store := profile.Store{Root: t.TempDir()}
	f := open(t, store)
	click(t, f, "settings", "motion", "speed", "tab-controls", "style-2", "style-3", "confirm")
	drive(t, f, press(profile.LeftTrigger))
	raw, err := os.ReadFile(filepath.Join(store.Root, "profiles", "1", "profile.json"))
	if err != nil || !strings.Contains(string(raw), `"select":"left-trigger"`) {
		t.Fatal("named bindings", err)
	}
	f = open(t, store)
	if !f.Machine.ReducedMotion || f.Machine.AnimationSpeed != 1 || f.Machine.ManualLabels {
		t.Fatal(f.Machine)
	}
	for _, tc := range []struct{ name, guid, label string }{
		{"DualSense", "", "L2"}, {"Wireless Controller", "030000004c050000", "L2"}, {"Nintendo Switch Pro", "", "ZL"}, {"Xbox", "", "LT"},
	} {
		f.DetectedStyle = controllerStyle(tc.name, tc.guid)
		f.Pad = true
		if !strings.Contains(f.hintTextForTest(), tc.label+" to select") {
			t.Fatal(tc.name, f.hintTextForTest())
		}
	}
}
