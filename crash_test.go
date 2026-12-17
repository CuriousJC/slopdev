package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/curiousjc/slopdev/internal/screens"
)

func TestStartupFault(t *testing.T) {
	a := app{root: t.TempDir()}
	path := filepath.Join(a.root, "machine.json")
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	a.initialize()
	if a.failure == nil || a.failure.Screen != screens.Crashed || a.failure.Fault.Path == "" {
		t.Fatal("missing startup crash")
	}
	if raw, err := os.ReadFile(path); err != nil || string(raw) != "{" {
		t.Fatal("overwrote unreadable settings")
	}
	for _, l := range a.failure.Page().Labels {
		if strings.Contains(l.Value, a.root) {
			t.Fatal("exposed local path")
		}
	}
}

func TestUpdateFault(t *testing.T) {
	a := app{root: t.TempDir()}
	// A nil frame forces a panic before the input poll.
	if err := a.Update(); err != nil || a.failure == nil || a.failure.Fault.Phase != "update" {
		t.Fatal("update escaped", err)
	}
	raw, err := os.ReadFile(a.failure.Fault.Path)
	if err != nil || !strings.Contains(string(raw), "(*app).Update") {
		t.Fatal("missing original stack", err)
	}
}
