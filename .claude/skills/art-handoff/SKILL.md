---
name: art-handoff
description: Preparing slopdev interface art, reviewing batches or exchanging requests with the artist.
---

# Interface art and handoffs

Consult `docs/art/README.md` and the target screen. Use the approved references for the subject and palette. List each required ID, actual display size, aspect ratio, alpha, layers and destination. Work locally under `.scratch/` until exchange is authorized.

Use the dedicated `slopdev-art` folder under the shared temp workspace (currently `D:\temp\slopdev-art`). Read its README.md and reserve a fresh ID in its batches.log. Keep requests, returns, selections and feedback in this folder. Never fall back to the DUELLO inbox. If the shared temp root moves, locate `slopdev-art` in the new workspace.

Write a self-contained `requests/<batch>/REQUEST.md` with references, one row per output, filename and acceptance checks. Keep text in the game catalog. Create the matching empty `returns/<batch>/` and leave its contents to the artist. Wait for `status: delivered` before judging a batch.

Inspect true size, 48 px medallions, alpha edges against navy and blue, silhouette readability, role rims and accidental embedded text. Check animated parts independently. Request a linked redo for specific failing IDs. File accepted runtime assets under assets, update embedding and attribution, and test asset loading without launching the game. Record reference changes in the art guide.

For delivered animation sets, copy preview PNGs into `.scratch/animations/<clip name>/` for Justin to inspect in the animation viewer. See the [viewer guide](../../../README.md#review-animations) for ordering and the special gold coin set. Check frame order, dimensions and registration from the files. Justin evaluates playback.
