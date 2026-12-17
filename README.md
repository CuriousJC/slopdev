# slopdev

*sling slop. make money.*

A satirical incremental game from Ambivalent Systems. Start with a pig, a sale and a token. Build a studio that eventually consumes its own audience.

## Play the demo

Run `go run .` with Go 1.26 and a graphical desktop. On first launch, choose a language. Use **Profile** at the bottom of the title screen to switch players. **Play** or **Resume** opens Operations for the selected player. Press **Sling slop** three times to earn the first token and its local achievement. That ends the demo. Research is a placeholder.

Use the mouse, arrows or D-pad to navigate. Enter, Space or the default bottom face button selects. Escape or the default right face button goes back. Tab, Shift+Tab and the mouse wheel cycle focus. F3 shows control IDs and bounds.

**Options** contains Settings, Controls and Credits. Drag the music and sound sliders or focus them and use left and right. The checkboxes mute each channel or toggle fullscreen. Controls lets you choose controller labels and rebind Select and Back to face buttons. Pressing the other action's button swaps them. Wait five seconds to cancel capture.

The first language choice supplies the default for new players. Change the selected player's language from the title footer or Settings. English and draft Spanish are included. Discord, YouTube and the studio website open in a browser from the lower left of the title screen.

The game saves each click under the OS user configuration directory in `slopdev` (`%APPDATA%\slopdev` on Windows). For an isolated run use `go run . -save-dir .scratch/trial`. Use a fresh directory to repeat the demo without changing existing saves.

## Ending preview

Run `go run . -endgame-preview` and choose **Resume** to try the last customer decision and recap. Each launch uses sample totals and an isolated temporary profile. It ignores `-save-dir`. The three-click demo has its own recap and cannot reach this ending through ordinary play yet.

## Crash reports

**Show report** opens the folder containing the diagnostic JSON file. Quit and restart after a crash. Reports stay on this device under `crashes/` in the save directory. The game keeps the latest ten. Review the error and stack before sharing a report.

## Development

Run `go vet ./...`, `go build ./...` and `go test ./...`. On a graphical desktop, `go test -count=1 -tags review -run TestReview .` runs the splash and captures twenty views, including a deliberately triggered drawing failure, to `.scratch/screens.png` with temporary profiles. Build a local executable with `go build -o .scratch/slopdev.exe .`.

## Design references

- [MECHANICS.md](MECHANICS.md) — gameplay and player experience
- [ARCHITECTURE.md](ARCHITECTURE.md) — engineering direction and DUELLO reference map
- [Design queue](docs/design-queue.md) — next conversation, dependencies and prototypes
- [Art direction](docs/art/README.md) — approved reference images
- [Copy bank](docs/copy-bank.md) — working language and jokes
- [AGENTS.md](AGENTS.md) — working agreement for coding and design agents

The design documents describe the intended full game. The demo covers startup and the first button only.

## License

[PolyForm Noncommercial 1.0.0 with additional permissions](LICENSE). See the [original DUELLO notice](assets/DUELLO-LICENSE.txt) for the adapted assets.
