//go:build js

package game

// Opening a web address from the browser build. Its partner for the desktop is openurl.go.

import "syscall/js"

// openURL opens a web address in a new tab, beside the game's own. **`noopener` makes the browser
// answer null whether or not it opened the tab**, so a popup blocker's refusal cannot be seen from
// here and nothing is noted.
func openURL(url string) {
	js.Global().Call("open", url, "_blank", "noopener")
}
