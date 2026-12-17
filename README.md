# slopdev

*sling slop. make money.*

A satirical incremental game from Ambivalent Systems. Start with a pig, a sale and a token. Build a studio that eventually consumes its own audience.

## Play the demo

Run `go run .` with Go 1.26 and a graphical desktop. After the studio splash, choose **Play**, select a player and press **Sling slop** three times. The first token and its local achievement are the end of this demo. Research is a placeholder. Return to the title screen to choose another player.

Use the mouse, arrows or D-pad to navigate. Enter, Space or the bottom face button selects. Escape or the right face button goes back. Tab, Shift+Tab and the mouse wheel cycle focus. F3 shows control IDs and bounds.

Settings control music volume, fullscreen and language. Title settings choose the default language for new players. Changing language while playing affects that player alone. English and draft Spanish are included.

The game saves each click under the OS user configuration directory in `slopdev` (`%APPDATA%\slopdev` on Windows). For an isolated run use `go run . -save-dir .scratch/trial`. Use a fresh directory to repeat the demo without changing existing saves.

## Development

Run `go vet ./...`, `go build ./...` and `go test ./...`. On a graphical desktop, `go test -count=1 -tags review -run TestReview .` runs the splash and captures eight views to `.scratch/screens.png` with temporary profiles. Build a local executable with `go build -o .scratch/slopdev.exe .`.

## Design references

- [MECHANICS.md](MECHANICS.md) — gameplay and player experience
- [ARCHITECTURE.md](ARCHITECTURE.md) — engineering direction and DUELLO reference map
- [Design queue](docs/design-queue.md) — next conversation, dependencies and prototypes
- [Art direction](docs/art/README.md) — approved reference images
- [Copy bank](docs/copy-bank.md) — working language and jokes
- [AGENTS.md](AGENTS.md) — working agreement for coding and design agents

The design documents describe the intended full game. The demo covers startup and the first button only.
