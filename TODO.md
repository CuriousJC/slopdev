# Implementation

Use the [new game checklist](docs/new-game-checklist.md) for shared practices. Keep open gameplay decisions in the [design queue](docs/design-queue.md).

## Foundation

- [x] Add the eight-cell keyboard, profile rename and confirmed deletion.
- [x] Wire mouse and controller navigation, per-player named bindings, automatic labels, manual overrides and cursor hiding.
- [x] Preserve previous saves, recover torn JSON and show nonfatal write failures. Migrate older controller assignments.
- [x] Share confirmations, focused tooltips and notices. Handle window close and display build identity.
- [x] Add reduced motion, animation speed, Fredoka Bold with its license and a Dev tools switch.
- [x] Run CI on every push for Windows and Linux.
- [ ] Play through startup, profiles, settings, gameplay and the ending on hardware with mouse alone and controller alone. Test reconnects, label detection, stick repeat, trigger capture and switching devices.
- [ ] Verify fullscreen, window resizing, motion settings and audio at zero and after relaunch.

## Operations and gameplay

- [ ] Build Operations with the opening sale, studio layout, balances, progress bars and working agents. Replace the manual Marketing demo as the actual loops come online.
- [x] Add the starter engineer, build progress, catalog payouts and research speed bonuses.
- [x] Add repeatable marketer hiring, automated Marketing, agent upkeep, recovery and a balance tooltip on both tabs.
- [ ] Validate both loops against headless examples including the first purchased marketer and delivery timing.
- [x] Build the interactive research prototype with spending, prerequisites, fog and a developer reveal toggle.
- [x] Integrate selected art, document each Operations node, add early vibe spending and wire artist and meat hires to production and payroll.
- [ ] Connect machines to Operations and compare a second engineer with a second marketer.
- [ ] Add scrollable panels, remembered focus, controller inspection and longer tooltips. Handle changing layouts and screen edges.
- [ ] Extend notifications to purchases, unlocks and warnings. Prioritize urgent notices and test simultaneous events.
- [ ] Add a named sound manager with separate levels, overlap limits and duplicate suppression.
- [ ] Add data-driven achievements with progress, hidden entries and computed totals. Track lifetime stats independently of the studio.
- [ ] Add contextual tutorial steps with persistent dismissal and replay.
- [ ] Checkpoint studio state at defined transitions and on exit. Migrate formats, isolate careers from damaged studios and test interruptions during deliveries and shortages.
- [ ] Apply motion preferences to ongoing gameplay animations without altering simulation or reward timing.

## Developer tools and verification

- [ ] Add a controller focus map and enforce centralized input reads in automated tests.
- [ ] Add an audio audition screen and animation gallery using real assets and timing.
- [ ] Add pseudo-localization, a live wording editor, glyph coverage and long-text layout checks.
- [x] Move workers and research into strict JSON catalogs, checked with their words, art and links in CI.
- [ ] Check every kind of translated placeholder in CI. Only %d is counted now.
- [ ] Add opt-in event tracing and timed captures, including an unattended exit option. Keep private profile data out of reports.
- [x] Open the game at any point from named scenarios, and simulate complete playthroughs without a window.
- [ ] Replay recorded commands through the UI and headless simulation.

## Distribution after CI

- [ ] Automate tagged Windows and Linux packaging with version injection, checksums, smoke tests and third-party notices.
- [ ] Retrieve private assets securely and validate their manifests and licenses before packaging.
- [ ] Integrate Steam behind a build tag, including achievements, controller hints and Cloud-compatible saves.
- [ ] Make separate demo builds with isolated saves and content checks.
- [ ] Add browser builds, persistent browser storage and web-specific controls. Test upgrades and offline failures.
- [ ] Review developer access, release permissions, Actions costs and temporary artifact retention before publishing.
