---
name: catalog
description: The JSON catalogs of workers and research, their strict loader and how to list what is not implemented. Load before adding, pricing, tuning or removing a worker, research node or bonus, adding a new kind of effect, or asking what is still missing.
---

# Workers and research

| File | Owns |
|---|---|
| `data/workers.json` | who can be hired: price step, upkeep, bonus per head, art, board position |
| `data/research.json` | the tree: position, gold and vibe price, prerequisites, permanent effects |
| `data/lang/<code>/ui.json` | every word: `role.<worker>`, `tech.<node>`, `about.<node>` |
| `data/catalog.go` | the record types, field comments and every rule the loader enforces |

`go run ./tools/catalog` prints both catalogs. `-pending` prints only what is not implemented.

A bad record stops the game, the tools and the tests, and reports every problem at once. Unknown fields are refused, so a misspelled field cannot be ignored.

## Pending

A record that does nothing needs a `pending` note saying what is missing. This is the only list of unimplemented content, so keep it out of the documents. Remove the note in the same change that builds the feature. A pending worker shows a tile once researched but cannot be hired. A node with a partial effect can keep its note.

## Changing numbers

Edit the JSON, then run `go run ./tools/playthrough` before and after and report the difference. See the playthrough skill. Prices paid are stored in saves, so a new price never changes an old purchase. Other catalog edits can make existing saves unreadable. Justin accepts that while the game is being designed.

## Adding a record

1. Research goes after everything it requires, in a later column, at a free row (0 to 3). File order must be a legal purchase order.
2. A worker names the `research` that unlocks it. Its tile sits at `place`, relative to `manual`, `marketing`, `builder` or the shared `support` row. The order of workers sets the order of board controls. Without `art` it gets the plain badge for its `kind`.
3. Add the words in English and Spanish. Load the localize skill.
4. Run `go test ./...`. The tests cover words, art, overlapping tiles, reachability of every node and a scenario after each one.

## Adding a kind of effect

Effects are a closed list: `build` and `marketing`, both percentage points of base speed that add together. A new one needs a constant and a check in `data/catalog.go`, the rule that applies it in `internal/profile`, its tooltip in `internal/ui/discovery.go` and a test. `builder` and `marketing` are the two production lines, and code refers to them by name.
