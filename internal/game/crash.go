package game

import (
	"github.com/curiousjc/slopdev/data"
	"github.com/curiousjc/slopdev/internal/screens"
	"os/exec"
	"path/filepath"
	"runtime"
)

// NewFault uses a fresh frame with no save store, player state or audio callbacks.
func NewFault(fault screens.Fault, lang string) *Frame {
	f := &Frame{}
	f.Machine.Language = lang
	f.Words, _ = data.Load()
	if len(f.Words) == 0 {
		f.Words = data.Catalog{"en": {"fault": "slopdev stopped", "quit": "Quit", "showReport": "Show report", "noReport": "Could not save report"}}
	}
	f.Fault = fault
	f.enter(screens.Crashed)
	return f
}

func (f *Frame) reveal() error {
	path := f.Fault.Path
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer.exe", "/select,", path)
	case "darwin":
		cmd = exec.Command("open", "-R", path)
	default:
		cmd = exec.Command("xdg-open", filepath.Dir(path))
	}
	if err := cmd.Start(); err != nil {
		f.Fault.RevealFailed = true
		return nil
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
