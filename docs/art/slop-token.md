# Slopdev · Default gold slop-token

One coin for the whole game. The first time a player earns one, the little coin next to their balance blooms into a giant reward. Later the same coin can spin and rain down by the hundreds. Its personality should survive both scales.

## Subject and finish

Use the gold coins in the supplied slopdev capsule as the model. Match their broad, beveled rim and the delighted pig head struck into the gold. The large pink pig informs the expression only. Draw one isolated, solid, round arcade token with a shallow recessed field. Give the raised pig two little ears, closed happy crescent eyes, a projecting oval snout with two distinct nostrils and a broad open laughing mouth. Center the head, ears included, across roughly two thirds of the disk. Use the same upright stamp on both sides.

Make it look expensive and a little ridiculous. Glossy candy finish, bright yellow gold around #FFD326, honey-orange bevels, warm deep amber recesses and one broad pale lemon reflection at upper left. Let the relief cast short shadows into the gold. Keep the whole face metallic. Use a clean darker gold outer edge to separate it from arcade blue #159AFF and navy #10264B. Keep the rim about one tenth of the diameter wide. Cut broad regular grooves into the sidewall so a turning coin catches the light.

## Registration and motion

- Every output is one square RGBA PNG with true transparency. Disc diameter 90% of canvas height, pivot at the exact canvas center. Keep the full transparent margins. No trimming, offset, pitch or camera roll.
- Make one master and derive the views from it. Orthographic camera, vertical rotation axis through the center, constant height, thickness about 12% of the diameter. Lock light to the upper left of the screen. Rotate the relief and edge together. Keep the left and right rim thickness physically consistent through the turn.
- Use 000, 030, 060, 090, 120, 150, then 000 again for a seamless half turn. The identical reverse gives two cycles per revolution. Check the sequence for drifting center, changing ears or rim, popping reflections and a sudden size change. A consistent render of one object is ideal.
- Each file contains just the coin with its own surface shading. The game adds bloom, glints, shadows, trails, text and particle motion separately. Leave all of those out, including the capsule's starbursts, background, mud and lettering. No currency symbol, number, badge, watermark, matte or checkerboard. Opaque metal inside, clean antialiased alpha at the boundary.
- This is the default appearance only. Keep the circular footprint, pivot and angles reusable for possible cosmetic editions.

## Outputs and checks

| File | Canvas | Use | Direction |
|---|---|---|---|
| `slop-token-hero.png` | 1024 × 1024 | 476 px reveal, about 520 px at peak bloom | Straight on. Make the raised face, polished bevel and recessed field reward the close look. |
| `slop-token-000.png` | 256 × 256 | 84 px counter, medium rain and flip start | Straight on. Preserve the hero silhouette and face. Simplify fine reflections for a 48–96 px read. |
| `slop-token-030.png` | 256 × 256 | 30° flip | Right rim comes forward. Show a thin slice of the sidewall on the right. |
| `slop-token-060.png` | 256 × 256 | 60° flip | Right rim closer. Compress the relief in perspective. Reveal more reeded sidewall on the right. |
| `slop-token-090.png` | 256 × 256 | 90° flip | Exactly edge on. Only the narrow reeded gold sidewall and two bright lips remain visible. |
| `slop-token-120.png` | 256 × 256 | 120° flip | The reverse face emerges. Show the sidewall on the left as at 60° with the opposite yaw. |
| `slop-token-150.png` | 256 × 256 | 150° flip | The reverse opens toward us. A thin slice of sidewall remains on the left. |
| `slop-token-tiny.png` | 64 × 64 | 16–32 px particles and distant rain | Straight on. Thicken the bright rim and simplify the relief to the ears, happy eyes, snout and smile. Keep the two nostrils distinct at 24 px. |

Compare the hero at 476 px, the counter at 84 and 48 px and the tiny coin at 24 px on both blue grounds. At a glance each should read as the same laughing gold pig. Check that the edge-on frame stays visible in a shower. Record any limitations in NOTES.md.
