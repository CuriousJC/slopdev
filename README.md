# slopdev

*sling slop. make money.*

A satirical incremental game from Ambivalent Systems. Start with a pig, a sale and a token. Build a studio that eventually consumes its own audience.

## Play the demo

Run `go run .` with Go 1.26 and a graphical desktop. On first launch, choose a language. Use **Profile** at the bottom of the title screen to switch players. **Play** or **Resume** opens Operations for the selected player. Press **Sling slop** three times to earn the first token and its local achievement. That ends the demo. Research is a placeholder.

Choose **Profile → Rename** to enter up to eight uppercase letters, digits or spaces with the mouse, D-pad or left stick. **Done** requires a nonblank name. Cancel or Back discards edits. Renaming keeps the current player selected. **Delete** asks for confirmation and clears that slot and its backup. Deleting the active player leaves the same numbered slot ready for a new game.

The window close button and Quit open the same confirmation during play. The title screen and window title identify the build. **Options → Settings** adjusts animation speed and reduces motion. These settings affect presentation, including the next splash, without changing input repeat or rewards.

Use the mouse, arrows, D-pad or left stick to navigate. Hold a direction to repeat. Enter or Space selects and Escape goes back. Tab, Shift+Tab and the mouse wheel cycle focus.

On desktop, **Options → Settings → Dev tools** enables F3 for control IDs and bounds.

The game uses Fredoka Bold, © 2016 The Fredoka Project Authors, under the [SIL Open Font License 1.1](assets/fonts/fredoka/OFL.txt).

**Options** contains Settings, Controls and Credits. Drag the music and sound sliders or focus them and use left and right. The checkboxes mute each channel or toggle fullscreen.

### Controller defaults

| Action | Xbox | PlayStation | Nintendo |
|---|---|---|---|
| Select / Back | A / B | Cross / Circle | B / A |
| Previous / next control | LB / RB | L1 / R1 | L / R |
| Delete / space while naming | X / Y | Square / Triangle | Y / X |
| Toggle Options from the title or studio | Menu | Options | + |

In **Options → Controls**, use Auto to follow the detected controller or choose a label family manually. Unrecognized controllers use Xbox labels. Controller input hides the pointer until you move or click the mouse. Select an action and press any face button, bumper, trigger or Menu button. If another action uses that button, the two actions swap. Click, press Escape or wait five seconds to cancel. **Reset controls** restores the active player's defaults. Button labels apply across profiles.

The first language choice supplies the default for new players. Change the selected player's language from the title footer or Settings. English and draft Spanish are included. Discord, YouTube and the studio website open in a browser from the lower left of the title screen.

The game keeps one previous revision in a sibling `.bak` file. If JSON is torn and the backup passes validation, startup preserves the damaged file and restores the previous revision. An unreadable slot stays protected if recovery is unavailable.

The game saves each click under the OS user configuration directory in `slopdev` (`%APPDATA%\slopdev` on Windows). For an isolated run use `go run . -save-dir .scratch/trial`. Use a fresh directory to repeat the demo without changing existing saves.

## Ending preview

Run `go run . -endgame-preview` and choose **Resume** to try the last customer decision and recap. Each launch uses sample totals and an isolated temporary profile. It ignores `-save-dir`. The three-click demo has its own recap and cannot reach this ending through ordinary play yet.

## Crash reports

**Show report** opens the folder containing the diagnostic JSON file. Quit and restart after a crash. Reports stay on this device under `crashes/` in the save directory. The game keeps the latest ten. Review the error and stack before sharing a report.

## Development

Run `go vet ./...`, `go build ./...` and `go test ./...`. On a graphical desktop, `go test -count=1 -tags review -run TestReview .` runs the splash and captures twenty views, including a deliberately triggered drawing failure, to `.scratch/screens.png` with temporary profiles. Build a local executable with `go build -o .scratch/slopdev.exe .`.

## Development

[CI](.github/workflows/ci.yml) checks formatting, vet, build and tests on Windows and Linux on every push containing the workflow. Linux tests use Xvfb. The graphical review runs separately.

See the [implementation list](TODO.md) and [new game checklist](docs/new-game-checklist.md).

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
