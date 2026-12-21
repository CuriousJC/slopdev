# Visual direction

Use the approved concepts below as references for building individual game assets. These sheets illustrate style and hierarchy. Exact production dimensions and extraction methods are open.

- [Capsule](capsule.png) establishes the lowercase dimensional yellow wordmark, ecstatic round pig, glossy candy finish, blue field, mud, controllers, keyboard, mouse and gold coins embossed with the same pig face.
- [Role medallions](medallions.png) establishes the final category assignments. Pink software pigs wear **orange** rims. All humans everywhere have **emoji-yellow** skin and blue role rims. Use the same yellow for hands, politicians, population icons and promotional art. Physical robotic pigs use silver. Infrastructure uses purple. Slop-tokens are gold.
- [Tier progression](tiers.png) shows the progression from a plain medallion through a chip, servers, orbital machinery and a ridiculous mechanical contraption. Preserve the same delighted pig at the center. Layered animation may include chip lights, server traffic, rotating rings, gears, conveyors, pistons and steam. Five visual examples establish direction. Final roster and tier count are open.
- [Palette comparison](palettes.png) uses the **Arcade** option on the left. Blue #159AFF, yellow #FFD326, negative red #FF505A, positive green #45EF72, navy #10264B and white text.

Use heads with legible occupational accessories. Allow variation in expression while maintaining the cheerfulness. Test at 48×48 and actual play sizes. Keep the interface glossy and readable. Use amplitude and cadence to communicate production. Preserve the deliberate absurdity of a smiling pig in increasingly expensive machinery. Derive silhouettes from alpha and test against the actual background. Consider separate rim, portrait and moving machinery layers.

## Operations art review

Compose requests from [operations_art.json](../../data/operations_art.json) in order of game style, family, subject and option. Every subject needs three distinct directions A, B and C. Keep IDs stable, specify square canvas and actual display sizes and use a fresh batch ID for a new round. Run `./tools/art-request.ps1 -Batch <batch>` after authorization. It reserves the batch, packages references and writes one row per PNG in the dedicated slopdev handoff. The viewer defaults to `D:/temp/slopdev-art`. Set `SLOPDEV_ART` and pass the same directory to the script via `-Root` if it moves.

Each delivered set uses `returns/<batch>/<id>-a.png`, `-b.png` and `-c.png`. Compare options in [View art](../../README.md#review-art). The silver vibe token uses raised round glasses to distinguish it from the gold slop-token. Choose the face before deriving spin frames.

For revisions, keep the original choices available. Give the new review set its own ID, set `revises` to the original batch and subject, and list delivered PNGs under `references`. The handoff script packages these references and keeps the original runtime destination. The human and pig marketers share mint headsets with cream megaphone emblems on both ear cups. Keep the blue human rim and orange pig rim. Review picks are local preferences. Record approved selections in the handoff before filing runtime art.

## Slop-token

The [default coin brief](slop-token.md) uses the capsule's laughing pig stamp. The hero, counter and tiny treatments share a centered pivot and visible diameter. The six counter views also form a flip cycle for coin showers. Test the transition from counter to hero at the first payout. Keep glow and particle effects separate so the same artwork works beside a number.

The [runtime art](../../assets/operations/README.md) uses the selected Gold A and Silver B masters from batch 208. Use the gold face for prices, deliveries, rewards and bursts. The silver face marks the completed research count pending the vibe-token economy. Both counters use the [paired spin brief](../../data/token_spins.json) with identical scale, phase and frame order. Reduced motion holds both at 000. Compare the three matched edge options together in View art. The Gold and silver clip in Animations uses the embedded frames. The original batch 207 is retained only as a reference.

## Reading a running studio

Intensify motion as machinery grows. Try a coin conveyor on a later tier. Reserve enough room for the face to read even on the widest machine. Test a crowded late board early at actual display sizes.

Players should see an upgrade working before opening its tooltip. On hover or focus, explain the change with source counts, clocks per delivery, deliveries per second, human and inherited modifiers, manual progress, sale payout, upkeep and net flow as applicable. Try bright green for eliminated wages while keeping any increase in total cost clear.

A +2 launch, +1 amplifier and +3 arrival describe one delivery. Credit three units once at arrival. Likewise, a deduction beside a tile and at the bank shows one charge. Grouping visual cues must preserve the simulation's totals and timing.
