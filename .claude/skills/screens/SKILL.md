---
name: screens
description: Changing slopdev screens, shared UI, controller navigation, focus, audio settings or visual review sheets.
---

# Screens and input

Trace the route from `main.go` through `internal/game`, `internal/screens` and `internal/ui`. The splash hands off after loading. Keep the frame alive across views. Describe buttons once with stable IDs, localized labels, geometry, primary focus and optional tips. Both pointer hits and directional movement use that geometry. Put commands in the frame and keep drawing read-only. Future studio ticks belong to the shared session.

1. Exercise the route with `go run . -save-dir .scratch/screen-check`. Use F3 to inspect target IDs and bounds. Check rounded corners and hover at the default window size and fullscreen.
2. Navigate with arrows, Tab, Shift+Tab, wheel, Enter, Space and Escape. Check D-pad, left stick, south and east buttons when hardware is available. Return from every modal to the originating screen and control. A held input must never buy twice.
3. Check volume at zero and after relaunch. Changing screen must preserve the player and audio stream. Use the same volume mapping at startup and during play.
4. Extend the route in `review_test.go` when adding a view. Run `go test -count=1 -tags review -run TestReview .` with a display. Inspect `.scratch/screens.png` for clipping, focus, translated labels and competing notices. The sheet uses a temporary save. Test the live build for timing and sound.
