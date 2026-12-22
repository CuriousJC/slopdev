---
name: playthrough
description: Simulated playthroughs for pacing and balance, and scenarios that open the game at any point with chosen research, workers and money. Load before judging pacing, retuning prices or rates, reproducing a mid-game bug, giving Justin something to look at, or adding a scenario.
---

# Pacing and scenarios

## How long does it take?

`go run ./tools/playthrough` plays the real rules without a window at three click rates and compares:

- **research only**, cheapest first with no hires
- **steady hiring**, one hire after every second purchase, standing in for a sensible player
- **fastest found**, a search over purchase order, hires and how much is kept back for payroll

*Short gold* and *short vibes* are minutes spent waiting for each currency. They show which one sets the pace. The timeline shows each purchase on the fastest route.

Useful flags are `-goal <node>` or `-goal all`, `-clicks`, `-idle` (the click rate once an agent works, 0 for hands off), `-from <scenario>`, `-rounds` and `-seed`.

Limits to state with any result:

- The search reports the best route it found. It does not prove that nothing is faster. Try other seeds and more rounds before trusting a small difference.
- The simulated player buys instantly and clicks at a constant rate, even while reading Research. Real play is slower.
- It measures waiting. Only a player can say whether a wait was boring.

The rules live in `internal/profile` and are shared with the game. Never copy them into `internal/sim`.

## Opening the game at a point

- `go run . -scenarios` lists the prepared studios.
- `go run . -scenario shortage` opens one.
- `go run . -after servers` opens a studio that has just bought any node.

Each uses a disposable save with developer tools on and shortens the splash. Real saves are never touched. Do not launch these yourself unless Justin asks. Give him the command and say what to look at.

## Adding a scenario

Add a record to `internal/scenario/scenarios.json`. The fields are documented on `Scenario` in `scenario.go`. Start from a new studio or `after` a node, then set `research`, `hired`, `gold`, `vibes`, `games`, `clicks` or `bill`. Prerequisites come along and grants are free. The `note` says what question it answers. Tests load every scenario as a save and run it through the frame.

For a bug, add the scenario that shows it, reproduce it in a `Frame.Step` test, then fix it.
