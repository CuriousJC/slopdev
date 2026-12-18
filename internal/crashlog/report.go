// Package crashlog captures local diagnostics without serializing player saves.
package crashlog

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"strings"
	"time"
)

type Report struct {
	UTC                        time.Time
	Build, Platform, GoVersion string
	Screen, Phase, Error       string
	Tick                       uint64
	Stack                      []string
}

// Release builds may inject a tag with -ldflags -X.
var Tag string

func Version() string {
	if Tag != "" {
		return Tag
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" && len(setting.Value) >= 8 {
				return "dev " + setting.Value[:8]
			}
		}
	}
	return "dev"
}

func Capture(screen, phase string, tick uint64, cause any) Report {
	r := Report{UTC: time.Now().UTC(), Build: Version(), Platform: runtime.GOOS + "/" + runtime.GOARCH, GoVersion: runtime.Version(), Screen: screen, Phase: phase, Tick: tick, Error: fmt.Sprint(cause)}
	if info, ok := debug.ReadBuildInfo(); ok && Tag == "" {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" {
				r.Build = setting.Value
			}
		}
	}
	var pc [64]uintptr
	n := runtime.Callers(2, pc[:])
	frames := runtime.CallersFrames(pc[:n])
	for {
		frame, more := frames.Next()
		r.Stack = append(r.Stack, fmt.Sprintf("%s (%s:%d)", frame.Function, filepath.Base(frame.File), frame.Line))
		if !more {
			break
		}
	}
	return r
}

var reportName = regexp.MustCompile(`^crash-[0-9]{8}T[0-9]{6}\.[0-9]{9}Z-[0-9]+\.json$`)

// Save keeps the ten latest completed reports. Never prune if this write failed.
func (r Report) Save(root string) (path string) {
	defer func() {
		if recover() != nil {
			path = ""
		}
	}()
	if root == "" {
		return ""
	}
	dir, err := filepath.Abs(filepath.Join(root, "crashes"))
	if err != nil || os.MkdirAll(dir, 0700) != nil {
		return ""
	}
	home, _ := os.UserHomeDir()
	for _, prefix := range []string{filepath.Dir(dir), home} {
		if prefix != "" {
			r.Error = strings.ReplaceAll(r.Error, prefix, "<local>")
		}
	}
	if len(r.Error) > 2048 {
		r.Error = r.Error[:2048]
	}
	file, err := os.CreateTemp(dir, "crash-"+r.UTC.Format("20060102T150405.000000000Z")+"-*.json")
	if err != nil {
		return ""
	}
	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")
	err = enc.Encode(r)
	if closeErr := file.Close(); err != nil || closeErr != nil {
		os.Remove(file.Name())
		return ""
	}
	entries, _ := os.ReadDir(dir)
	kept := 1
	for i := len(entries) - 1; i >= 0; i-- {
		entry := entries[i]
		name := entry.Name()
		if !entry.Type().IsRegular() || !reportName.MatchString(name) || name == filepath.Base(file.Name()) {
			continue
		}
		kept++
		if kept > 10 {
			_ = os.Remove(filepath.Join(dir, name))
		}
	}
	return file.Name()
}
