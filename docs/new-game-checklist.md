# Ambivalent Systems new game checklist

Copy this checklist into a new project. Mark each item verified with a build, test or playthrough. Record why an item does not apply. Adapt the approach to the game and keep each repository independently buildable.

## Start the project

- [ ] Define the first playable loop, audience, platforms, input devices and a measurable first milestone.
- [ ] Separate gameplay decisions, engineering constraints, unanswered design questions, implementation tasks, art references and localized copy.
- [ ] Assign unique identifiers, save directories, asset manifests, exchange IDs, release destinations and credentials for the game and demo.
- [ ] Confirm redistribution and commercial rights for fonts, art, audio, code and dependencies. Retain license texts and credits. Keep restricted source assets private.
- [ ] Configure read-only CI on every push. Build and test native targets from clean checkouts. Exercise platform-specific files and tags as they appear. Use a virtual display where necessary.

## First playable shell

- [ ] Load assets behind a branded startup screen. Test a slow load, a failed load and a supported minimum window. Show the build identity in the title and diagnostics.
- [ ] Provide title, Play or Resume, player selection, language, settings, credits, disclosures, achievements, external links and a consistent exit path.
- [ ] Fit windowed and fullscreen layouts. Test resizing, scaling, focus changes, alt-tab, closing a dialog and closing the OS window.
- [ ] Support separate music and sound levels, independent mute, reduced motion and animation speed. Verify persistence and mute on restart. Keep simulation independent of animation timing.
- [ ] Define typography, palette, enabled, selected, focused, pressed and disabled button states. Reuse shared controls, confirmations, notices, tooltips and scroll panels.

## Input and profiles

- [ ] Finish the opening, menus, core loop and ending using a mouse alone and a controller alone. Include text entry through an on-screen keyboard with visible limits, editing, validation and cancellation.
- [ ] Centralize device reads. Share geometry for drawing, hit testing and focus. Support directional navigation, repeat, dead zones, modal focus restoration, scrolling and inspection without hover.
- [ ] Detect controller families, allow manual labels, hide the pointer while using a pad and restore it on mouse activity. Test unplugging and reconnecting real devices.
- [ ] Remap buttons per player by stable names, resolve conflicts by swapping and provide reset. Keep Select and Back available. Test held input across scene transitions.
- [ ] Separate installation preferences, profile identity, lifetime progress and current game data. Support choosing, naming, renaming and safely deleting one slot. Default destructive confirmations to Cancel.

## Persistence and support

- [ ] Define versioned schemas and stable keys. Test upgrades, unknown versions, interrupted writes, read-only folders, disk errors and isolation between players. Preserve recoverable data.
- [ ] Choose autosave boundaries, backups, restart behavior, offline rules and cloud ownership. Verify a checkpoint cannot duplicate or erase a reward.
- [ ] Surface recoverable failures in a notice. Keep a minimal independent crash screen, bounded local reports, a way to locate them and privacy checks.
- [ ] Provide replayable onboarding, achievement progress, hidden-content rules and lifetime statistics where appropriate.

## Content and development

- [ ] Use locale catalogs with fallback, live switching, plural and number formats. Test pseudo-locales, accents, missing glyphs, placeholders, long strings and smallest readable text.
- [ ] Validate content IDs, references, art coverage and audio mappings. Audition sounds together and guard against duplicate playback.
- [ ] Gate development tools together. Plan focus visualization, art and animation galleries, audio review, wording edits and reproducible scenarios.
- [ ] Use scripted input and deterministic replays with temporary saves. Compare resumed and uninterrupted play. Check bounds, focus and hit testing without launching the game. Leave visual and hardware evaluation to the owner.

## Before distribution

- [ ] Build versioned packages in CI and test clean installation and upgrades. Verify private asset retrieval, credits, notices, checksums and release permissions.
- [ ] Decide whether to ship Steam, a demo or a browser build. Test each target's storage, achievements, controller behavior, isolation and unavailable-service fallback.
- [ ] Check billing ownership, private runner costs, artifact expiry and cleanup. Keep published releases independent of short-lived CI artifacts.
- [ ] Review shipped debug access. Verify the actual release candidate from launch to exit with each supported device and document remaining risks.
