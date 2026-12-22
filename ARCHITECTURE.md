# Engineering direction

## Ownership and baseline

**Decided.** Independent Go and Ebitengine game. Copy and adapt the relevant parts of [DUELLO](https://github.com/CuriousJC/ascend-duel) into this repository. Each game owns its runtime, releases, skills and maintenance. Revisit shared code around game three. Use the existing external artist and [localizer](https://github.com/CuriousJC/localizer-agent) with project-specific briefs. The game should build and run independently of those workspaces.

**Reference snapshot.** The demo uses Go 1.26 and Ebitengine v2.10.4. DUELLO revision `c9058460` supplied the splash and music and informed the frame, input, profile and review workflows. All runtime dependencies and embedded content are local to this module or declared in go.mod.

## Current demo

`main.go` owns startup, the splash, audio and window. Use DUELLO's launch size on the 1920×1080 canvas. Choose the largest whole eighth up to 1:1 that fits after allowing 32 horizontal and 96 vertical pixels for desktop chrome. Use a quarter as the minimum and three quarters if the monitor size is unavailable. Resizing remains unrestricted.

`internal/game.Frame` keeps the active player across screen changes. Each screen describes its controls in `internal/screens`. Drawing, text fitting, focus and hit testing share the layout in `internal/ui`. Input polling feeds the same Step method used by scripted tests. Nested menus return to their originating screen and control by ID. Operations derives one sale per three saved Marketing steps (manual or automated) with no demo cutoff. Both gameplay tabs share the same profile and presentation clocks. The first three clicks unlock the achievement and coin explanation. Click four dismisses it and advances Marketing. Presentation clocks drive the wires, coin and fading text independently of the saved count. Each completed sale has its own presentation clock so rapid clicks can send several coins along Marketing → Sales → balance. Switching to Research settles outstanding visuals before spending. The [starter engineer](internal/profile/production.go) advances before input on each Operations or Research tick. A simultaneous build counts toward that sale after the two fixed opening payouts. Build speed uses simulation ticks independently of presentation speed. The prototype saves work on game completion, every five seconds of unsaved play, on purchases and clicks, and when opening Options or confirming Quit.

[Workers](data/workers.json) and [research](data/research.json) are JSON catalogs read by one strict [loader](data/catalog.go). It checks fields, IDs, positions, prerequisites, effects and links between the two, and refuses to start on any problem. A record with no effect must carry a `pending` note. Purchase rules are in internal/research and hiring, production and payroll in internal/profile. The optional profile field `Research` maps purchased IDs to prices paid. Engineering is implicit. Player.BuyResearch updates the purchase map and any included workers together so a failed save restores both. Catalog edits other than research prices can make existing saves unreadable, which is accepted during design. The two camera positions, selection and developer reveal are local to a gameplay session. Rendering and pointer hits use the same board coordinates. A background or scrollbar drag captures the pointer until release, even over other controls. The research scrollbar measures revealed content so hidden branches do not disclose the size of the tree.

The save root defaults to `os.UserConfigDir()/slopdev`. Version 1 stores music and effect levels, mute flags, fullscreen, active slot, controller label style and default language in `machine.json`. Three numbered slots each use `profiles/<n>/profile.json` for language, controller bindings, click count and local award IDs. Writes use a temporary sibling and rename. An unreadable slot stays unavailable to prevent accidental replacement. Startup rejects invalid machine settings. The demo format carries no promise of compatibility with future studio saves.

The profile's `Bindings` object maps stable action names to physical button names. The loader migrates legacy `Confirm` and `Cancel` pairs and the demo's seven numeric bindings. The former change-case position now inserts a space. Only directional input repeats. Automatic labels use the active standard controller's name and SDL vendor ID. Manual labels override detection. The OS cursor hides during controller use.

Settings and profile writes preserve the previous JSON as a sibling backup. On startup recover torn JSON only after validating the backup and saving a damaged copy. Leave readable newer formats alone. Keep the active slot number on deletion and discard its progress and bindings. A failed filesystem write restores the previous frame and offers a dismissible notice. Each file is replaced separately.

Use the shared confirmation layout for quit, profile deletion and the final sale. Closing the window during play follows Quit. Splash and crash windows can close directly. Presentation speed and reduced motion leave economy and control timing independent. CI runs formatting, vet, build and tests on Windows and Linux with every push.

The machine-wide `devTools` flag defaults to false. The desktop Settings checkbox applies it immediately and persists it across slots. Gate developer controls and shortcuts with this flag. Turning it off clears the F3 overlay. A pop-out beside the gameplay tabs groups Animations, View art and the tree reveal. Developer screens suspend simulation. The embedded operations art catalog supplies review IDs. The game embeds selected Operations art and matched gold and silver spin views. View art reads external handoffs one delivered subject at a time, with paired spins treated as one subject. Store choices by batch and ID in art-picks.json outside player slots. Never require the handoff directory for normal play.

The [animation viewer](README.md#review-animations) is a developer screen. Its direct launch enables developer tools only in a disposable save directory. Each clip draws a specified frame using the game renderer. Reuse the gameplay drawing functions for live effects. Keep random-looking effects deterministic when stepping backward. Preview clocks and scratch images belong to the viewer and never affect the studio or player record.

All UI uses Fredoka Bold at weight 700. The game and crash renderer load independent sources from the same embedded variable font. Keep its [license](assets/fonts/fredoka/OFL.txt) alongside the font.

The optional profile field `Name` defaults to the localized slot label when empty or absent. Rename edits a draft and saves only the chosen slot. The active player's controls and language stay in effect throughout editing.

The optional profile field `Finale` holds the last-consumer decision and recap totals. A remaining count of one allows confirmation. Save zero before entering the ending and route completed studios directly to the recap on reload. The `last-customer` scenario seeds a disposable slot. A future economy must supply this state from actual progress and stop sales at zero.

### Crash capture

Startup, loader, update and draw failures use a separate frame with its own font and no access to the failed scene or save commands. The loader captures its stack before signaling completion. If the window itself fails, the outer handler attempts a report without relying on drawing. Keep the latest ten JSON reports under `crashes/` in the save root. Capture UTC time, build, platform, Go version, screen, failing operation, tick, error and stack. Omit profile contents and shorten stack paths to filenames. Reports stay local.

The catalog loader discovers embedded languages and falls back to English per key. Spanish is a draft for checking live switching and layout. Justin evaluates layout, motion and sound in the game. Routine checks use windowless tests for geometry, input and behavior. The optional screenshot harness requires the separate `manualvisual` build tag and an explicit request. See the [run instructions](README.md) and shared [screens](.claude/skills/screens/SKILL.md), [debugging](.claude/skills/bug-hunter/SKILL.md), [art](.claude/skills/art-handoff/SKILL.md) and [localization](.claude/skills/localize/SKILL.md) workflows.

The demo embeds [the capsule reference](docs/art/capsule.png) directly in `main.go`. Replacing that sheet changes the next build. When title art is final, put the runtime image in `assets/` or document its continued dual use.

### DUELLO scene review

| Scenes | Fit for slopdev |
|---|---|
| Title, Language, Settings, Achievements | Reuse the centered menu, profile and language footer, first language choice, community links, Options tabs and exit confirmation. Achievements open directly. Keep the studio's Play or Resume action. |
| AudioCredits, AIStatement | Credits includes the makers, roles, technology, license and a slopdev statement. Omit the separate audio credits page. |
| Crashed | Show the report filename with Show report and Quit. If saving failed, say so and offer Quit alone. |
| Ledger | Consider an inspectable history of token changes for diagnosing missed payments. |
| RunRecap, Victory, RunOver, DuelistFalls, DemoComplete | The ending leads to a studio recap. The manual demo has no recap. |
| Animations | Available through Dev tools for frame-by-frame review of game effects and local art. |
| TypeSheet, WordEditor, AudioReview | Potential development tools for translated layouts, copy and sound checks. Keep them outside player menus. |
| Combat, PostBattle, Shop, Boosters, Portal, Hands, TitleCards, UpgradeFan | Omit the card and journey interfaces. Operations and Research own production and purchases. |
| Compendium | Omit. Explain discoveries in Operations and Research, respecting fog and spoiler limits. |

## Source map and proposed responsibilities

| Location | Responsibility |
|---|---|
| main.go, internal/game | Bootstrap, settings, splash, loader, Ebitengine Update/Draw/Layout. Start with DUELLO's 1920×1080 internal canvas |
| assets/, data/ | Embedded art and authored JSON. Standard-library-only data loaders and validation |
| internal/research, internal/profile | Purchase rules, hiring, production, payroll and saves. The economy lives here today |
| internal/sim | Plays purchase lists through the real rules and searches for faster ones |
| internal/scenario | Studios at any point in the game, for testing and review |
| internal/simulation | Pure Go rules, commands, scheduled events, calculations, current studio |
| internal/session | Own a playthrough across scene transitions. Delegate all economic changes to simulation |
| internal/screens, internal/ui | Operations, Research, front end and shared header. Scene-local selections, popups, zoom and focus |
| internal/models, internal/systems, internal/state | DUELLO widget patterns, drawing, text and shared application resources |
| internal/profile | Save boundaries, versioning, machine and player settings |
| internal/achieve, internal/steam | Observe gameplay milestones and report achievements |
| tools/ | Headless scenarios, balance comparisons, catalog checks and rendered review sheets |

The source map includes planned packages. The reviewed DUELLO references were internal/combat/doc.go, internal/ui/scene.go, internal/game/game.go and internal/profile/doc.go. Slopdev needs a continuous studio across both views. Keep time advancement outside scenes and drawing callbacks.

## Studio splash acceptance

**Decided.** Reproduce the full Ambivalent Systems opening, including the music. Keep slopdev's own copy of [duello.mid](assets/duello.mid) in Git alongside the bulb and logo art. Embed all four assets at build time so a fresh checkout includes the complete splash.

The splash animation, pixel-grid glow and rays, artwork and MIDI playback come from DUELLO revision `c9058460`. The copied track matches the SHA-256 in that revision's `data/music.json` (`3d8642c0e637d0119da7c26c6ddae8959f7b4b8a521f3c30de81b88805c9baad`).

At 60 ticks per second the reference holds dark for 180 ticks, flickers on/off for 5, 7, 3 and 10 ticks, lights the bulb and logo for at least 240 ticks, and fades for 30. Start the intro MIDI as the first loader task. Render [Piggy Bank Parade](internal/music/theme.go) once during loading. Fade the MIDI with the splash, close its player and start the theme on the same audio context. Both tracks share the music slider and mute setting. Keep the splash deliberately quiet as in DUELLO. At full slider the theme gain is 0.35 and the intro gain is 0.07 before the fade. Muting keeps the loop running, and opening menus or changing gameplay tabs preserves its position. A track load error leaves the other track and click effects available. Hold the animated lit frame until loading completes. The sequence is unskippable. Compare against DUELLO with both fast and delayed loading, including the transition into the next screen. Begin studio simulation when a playthrough actually starts or resumes.

## Simulation contract

**Required.** One windowless simulation must drive both normal play and complete automated playthroughs. Support manual Marketing, research, purchases, inspecting current options and affordability, and authorizing the ending. The caller controls elapsed simulation time. The renderer reads results. A test runner can advance hours without a window, Steam, audio, a display server, real-time sleeps or human clicks.

**Current checks.** The [opening replay](internal/profile/walk_test.go) advances two studios from fresh saves using the production rules and compares every tick across reloads. Keep the economy and its catalogs independent of the renderer and audio. [Simulated playthroughs](internal/sim/sim_test.go) reach the end and every node from a new studio, so tuning cannot make the game impossible to finish. [Scenarios](internal/scenario/scenarios.json) are loaded as saves and run through the frame. Run `go test ./internal/profile ./internal/research ./internal/sim ./internal/scenario ./data` without a display. The [device check](internal/game/devices_test.go) keeps keyboard, pointer and controller reads in the input adapter. The [Operations layout check](internal/game/layout_test.go) uses the real control bounds at camera limits and after each purchase. Those tests cover interaction geometry. Justin reviews appearance in the game.

**Proposed design.** Keep `Frame.Step` as the input adapter and pass commands to pure Go simulation code. Advance an integer simulation clock. Accept timestamped player commands. Emit ordered events for launches, inline amplification, arrival, completed sales and builds, costs, headcount changes, inherited effects, research, shortages, recovery and ending. A delivery carries source, destination, quantity, route and scheduled arrival. Increasing visual distance or adding a modifier leaves total travel time fixed. Resolve simultaneous events in a documented deterministic order once the economic rules are chosen.

Derive income and tooltip breakdowns from the same calculation. Only the simulation credits progress. Rendering may group frequent events while preserving amounts and timing. Compare traces across client speeds, screen changes and headless execution. Define when a modifier applies to an in-flight delivery. Test the tick on which a purchase, an upkeep deadline and a sale coincide.

### Content and persistence

Give new kinds of content the same treatment as workers and research: stable string IDs, a JSON catalog, the strict loader and a test for its words. Candidate fields for later workers include tier, upkeep cadence, delivery interval, modifier targets and human recipe. Check for impossible recipes once recipes exist.

Save stable keys and counts. A proposed studio snapshot includes balances, research, lifetime purchases, active units, inherited contributions, population states, both bar remainders, simulation time, pending deliveries, payment deadlines and achievement counters. Test reload during flight and during a shortage for duplicated or lost work. Keep installation settings separate from per-player identity and studio state. Define exact save timing, migrations, number precision and offline behavior before implementing them.

**Proposed save boundary.** The demo writes each click and derives sales from that count. The saved Clicks count includes automated Marketing steps. The balance is sales plus ExtraEarnings minus the initial ten tokens, research payments and Agents.Spent (hires and paid bills). The optional Agents record in [profile](internal/profile/agents.go) preserves hired counts by worker ID, combined work remainder including fractional support, elapsed billing ticks and 60 one-second buckets of gross sales. A full billing clock represents a missed payment. Checkpoint on hire and billing deadlines. Player.Advance runs builds, automated Marketing and billing before input. A manual sale also checks for a missed payment. ExtraEarnings records the payout above one on each completed sale. Vibe balance is Built minus VibesSpent. Old profiles receive credit for completed builds with no retroactive research charges. BuyResearch checks both currencies before committing either cost. BuildWork, Built and ExtraEarnings default to zero for existing profiles. Save each studio's opening click progress, sale count and token balance together, independent of profile awards. Resuming the wire animation must never repeat the sale. Checkpoint related state together so recovery can resume pending work without a disk write per blip.

### Localization, skills and tooling

Use DUELLO's data/lang/<code>/ pattern. English supplies fallback text. Separate rules and art IDs from names, descriptions, jokes, tooltips and messages. Preserve keys, placeholders and grammatical context. Plan for live refresh, font coverage, line breaks, casing, plurals and compact large numbers. Provide the external localizer a glossary, screenshot context and the intent of each joke through the existing request/return workflow. Leave the in-game fit check to Justin. Use slopdev-specific exchange IDs.

**Proposed catalog changes.** The demo loads flat maps from `lang/*/ui.json` and displays a fixed achievement total of `1 / 1`. Define how each content catalog looks up localized keys and derive award totals from achievement definitions.

Use the [catalog](.claude/skills/catalog/SKILL.md), [playthrough](.claude/skills/playthrough/SKILL.md) and [Operations tile](.claude/skills/operations-node/SKILL.md) skills. Keep shared procedures under .claude/skills with .agents/skills entry points. Future sheets should show agent art at actual sizes, prices and rates, the research graph, localized copy and achievement triggers.

**Proposed interaction checks.** The demo restores menu focus by control ID. For changing layouts, remember the node ID and scroll position so reopening Research returns to the same branch. Define a fallback for unavailable nodes. Verify that confirming after a reveal, reflow or modal dismissal still targets the intended node.

Keep still sheets for layout. Add timed captures or event traces for launch, amplification, arrival, Research transitions and shortage recovery. A single frame cannot show whether progress waited for arrival.

Carry over relevant input, settings, crash logging, save and release patterns. Confirm target platforms, controller behavior, Steam integration, demo and web scope separately. Keep project identifiers, saves, credentials, private assets, achievements and release destinations isolated from DUELLO.
