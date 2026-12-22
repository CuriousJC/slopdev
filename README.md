# slopdev

*sling slop. make money.*

A satirical incremental game from Ambivalent Systems. Start with a pig, a sale and a token. Build a studio that eventually consumes its own audience.

## Play the demo

Run `go run .` with Go 1.26 and a graphical desktop. On first launch, choose a language. Use **Profile** at the bottom of the title screen to switch players. **Play** or **Resume** opens Operations for the selected player. Press **Marketing** three times to earn the first token and its local achievement. Click the coin reveal to start the next sale, then press Marketing twice more to reach two sales and −8 tokens. Three Marketing steps earn a sale. Your Slop-Engineer builds a new game every 45 seconds before upgrades, even on the Research tab. From sale three onward, each sale pays one token per completed game.

Switch between **Operations** and **Research** using the tabs at the top left. The bottom-right gear opens **Options**. Choose **Back** to resume the same tab or **Main menu** to leave gameplay.

**Research** starts with Engineering Agent complete. Hover over a node or focus it with a controller to inspect its effect. New studios start at −10 slop-tokens. Keep clicking Marketing until you have a positive balance. Choose **Marketing Agent** and **Research for 1**. Return to Operations to see your first marketer working beside the engineer. Each marketer adds one third of a sale every ten seconds. You can keep clicking the same bar. Choose the marketer to buy additional agents starting at two tokens. There are no automatic sales before that first research purchase.

Each game built earns one silver vibe token. Both tabs show both balances. Research **Slop-Artist Agent** with gold alone or spend gold and silver to unlock **Meat Engineer** or **Meat Marketer**. Meat Artist follows Slop-Artist Agent. Select the new tile in Operations to hire. Both artists speed up builds and automated Marketing.

Hover over the gold balance on either tab to see recent sales income and scheduled upkeep. The first payment comes one minute after sale two. Keep one token per agent and two per meat employee available at each payment. If the studio runs out, click Marketing to cover the bill and automatically resume work. Prices, dependencies and bonuses are provisional.

Drag the background to move around Operations or scroll sideways through Research. Drag the scrollbar at the bottom or click its track to jump. Each tab remembers its view until you leave gameplay. In Research you can also use the wheel, controller Previous and Next actions, or the arrows beside Research. With **Options → Settings → Dev tools** enabled, choose **Dev tools → Reveal tree** to inspect the entire graph. It keeps the same prices and prerequisites. Choose **Restore fog** to hide undiscovered branches.

Choose **Profile → Rename** to enter up to eight uppercase letters, digits or spaces with the mouse, D-pad or left stick. **Done** requires a nonblank name. Cancel or Back discards edits. Renaming keeps the current player selected. **Delete** asks for confirmation and clears that slot and its backup. Deleting the active player leaves the same numbered slot ready for a new game.

The window close button and Quit open the same confirmation during play. The title screen and window title identify the build. **Options → Settings** adjusts animation speed and reduces motion. These settings affect presentation, including the next splash, without changing input repeat or rewards.

Use the mouse, arrows, D-pad or left stick to navigate. Hold a direction to repeat. Enter or Space selects and Escape goes back in menus and focuses the gear during gameplay. Tab and Shift+Tab cycle focus. The wheel cycles focus outside Research.

On desktop, **Options → Settings → Dev tools** enables F3 for control IDs and bounds and adds **Dev tools** beside Operations and Research. Open it for **Animations**, **View art** or **Reveal tree**. Click outside the menu to dismiss it. The studio pauses during review.

### Review art

Open **Dev tools → View art**. Use the arrows to browse subjects. Each has three choices. **Refresh** reloads the current batch after the artist marks it delivered. Cycle the background to inspect transparent edges. Go left once from the first item to compare three matched sets of gold and silver spins. Pause or step forward to check the edges at each angle. Pick one letter for both metals. **Original gold set** shows the three resolutions of the earlier coin for reference.

Choose A, B or C to mark a favorite. Choose it again to clear it. The game records preferences by batch and subject in `art-picks.json` beside `machine.json`. Selections stay local until the artwork is approved and filed. The [art guide](docs/art/README.md) covers the handoff.

### Review animations

Run `go run . -animations` from the repository root to open the viewer with disposable developer settings. This shortcut ignores `-save-dir`. Inside the game, opening the viewer through Options preserves your studio. Back returns to the originating control.

Choose **Gold and silver** to inspect the embedded spin frames together. Choose a clip to loop it. Pause, replay or step one frame in either direction. Stepping pauses playback. Speed cycles through 1×, 2×, 0.25× and 0.5×. The size buttons cycle through 16–476 pixels on the game's 1920×1080 canvas. Switch between arcade blue, navy, white and a transparency checkerboard. Reduced motion starts the viewer paused.

For a new animation, put ordered PNGs such as `001.png`, `002.png` in `.scratch/animations/<clip name>/`. Reopen the viewer to reload. Each folder plays in filename order at ten frames per second at 1×. Keep the canvas and pivot consistent. The special `gold/` folder takes the eight PNGs named in the [coin brief](docs/art/slop-token.md) and adds flip, bloom and rain previews. These local files stay out of release builds.

The game uses Fredoka Bold, © 2016 The Fredoka Project Authors, under the [SIL Open Font License 1.1](assets/fonts/fredoka/OFL.txt).

After the splash, the original slopdev theme [Piggy Bank Parade](internal/music/theme.go) loops across menus and gameplay.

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

## Open the game at any point

Run `go run . -scenarios` to list prepared studios, then open one with `go run . -scenario shortage`. Use `go run . -after servers` for a studio that has just bought any research node. These launches use a temporary save, turn on Dev tools, shorten the splash and ignore `-save-dir`. Add your own to [scenarios.json](internal/scenario/scenarios.json).

## Ending preview

Run `go run . -scenario last-customer` to try the last customer decision and recap with sample totals. The Operations demo cannot reach this ending through ordinary play yet.

## Crash reports

**Show report** opens the folder containing the diagnostic JSON file. Quit and restart after a crash. Reports stay on this device under `crashes/` in the save directory. The game keeps the latest ten. Review the error and stack before sharing a report.

## Development

[Workers](data/workers.json) and [research](data/research.json) are JSON. `go run ./tools/catalog` prints them and lists what is not implemented. `go run ./tools/playthrough` simulates complete games, including the fastest route it can find, and shows what the player waits for.

Run `go vet ./...`, `go build ./...` and `go test ./...`. Justin reviews layout in the game. Routine checks leave the game window closed. Build a local executable with `go build -o .scratch/slopdev.exe .`.

[CI](.github/workflows/ci.yml) checks formatting, vet, build and tests on Windows and Linux on every push containing the workflow. Linux tests use Xvfb.

See the [implementation list](TODO.md) and [new game checklist](docs/new-game-checklist.md).

## Design references

- [MECHANICS.md](MECHANICS.md) — gameplay and player experience
- [ARCHITECTURE.md](ARCHITECTURE.md) — engineering direction and DUELLO reference map
- [Design queue](docs/design-queue.md) — next conversation, dependencies and prototypes
- [Art direction](docs/art/README.md) — approved reference images
- [Copy bank](docs/copy-bank.md) — working language and jokes
- [AGENTS.md](AGENTS.md) — working agreement for coding and design agents

The design documents describe the intended full game. The demo covers startup, manual Marketing, automated builds and research purchases.

## License

[PolyForm Noncommercial 1.0.0 with additional permissions](LICENSE). See the [original DUELLO notice](assets/DUELLO-LICENSE.txt) for the adapted assets.
