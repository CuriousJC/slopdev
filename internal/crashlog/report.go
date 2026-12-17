package crashlog

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"
)

// Report deliberately excludes profile contents.
func Report(root, screen string, err any) {
	msg := fmt.Sprintf("%s  %s  %v\n%s", time.Now().UTC().Format(time.RFC3339), screen, err, debug.Stack())
	fmt.Fprintln(os.Stderr, msg)
	if root != "" && os.MkdirAll(root, 0700) == nil {
		if e := os.WriteFile(filepath.Join(root, "last-error.log"), []byte(msg), 0600); e != nil {
			fmt.Fprintln(os.Stderr, e)
		}
	}
}
