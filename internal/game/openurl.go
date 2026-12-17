//go:build !js

package game

// Opening a web address from a desktop build. Its partner for the browser is openurl_js.go.

import (
	"os/exec"
	"runtime"

	"log"
)

// openURL asks the desktop to open a web address in the player's browser. A failure is noted and
// nothing else: a link is a convenience, and nothing in the game waits on it.
func openURL(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		log.Printf("could not open %s: %v", url, err)
		return
	}
	go func() { _ = cmd.Wait() }()
}
