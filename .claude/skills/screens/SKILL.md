---
name: screens
description: Changing slopdev screens, shared UI, controller navigation, focus, audio settings or layout.
---

# Screens and input

Trace the route from `main.go` through `internal/game`, `internal/screens` and `internal/ui`. The splash hands off after loading. Keep the frame alive across views. Describe buttons once with stable IDs, localized labels, geometry, primary focus and optional tips. Both pointer hits and directional movement use that geometry. Put commands in the frame and keep drawing read-only. Future studio ticks belong to the shared session.

Justin evaluates the layout, motion and sound on his machine. Use the design references, shared bounds and text measurements to make the best layout judgment. Do not launch a game window, preview or screenshot runner unless explicitly requested.

1. Exercise routes with windowless Frame.Step tests and disposable profiles. Check pointer hits, directional focus, modal return paths, held input and purchase safety. Use the actual Page geometry to test bounds and unintended overlap at layout extremes. Keep device reads in internal/game/input.go.
2. Verify volume mapping, settings persistence and simulation behavior through code and tests.
3. For visual changes, tell Justin how to reach the affected view and what changed. Keep visual judgments separate from automated results.
