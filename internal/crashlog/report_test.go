package crashlog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCapture(t *testing.T) {
	root := t.TempDir()
	var last string
	for i := range 13 {
		last = Capture("operations", "update", uint64(i), "read "+root+"/example").Save(root)
		if last == "" {
			t.Fatal("no file")
		}
	}
	entries, err := os.ReadDir(filepath.Dir(last))
	if err != nil || len(entries) != 10 {
		t.Fatal(err, len(entries))
	}
	raw, err := os.ReadFile(last)
	var saved Report
	if err != nil || json.Unmarshal(raw, &saved) != nil || saved.Tick != 12 || saved.Screen != "operations" || len(saved.Stack) == 0 || strings.Contains(saved.Error, root) {
		t.Fatal(err, saved)
	}
	if saved.Save(last) != "" {
		t.Fatal("saved to a file as a directory")
	}
}
