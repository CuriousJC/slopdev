---
name: operations-node
description: Change or check a tile on the slopdev Operations board, including its art, controls, wires, progress, bonus and payroll display. Covers manual Marketing, the agents, the meat employees and the Slop-Machine.
---

# Operations tiles

Read Operations and Purchases in MECHANICS.md. Use the catalog skill for prices, bonuses, positions and new workers. This skill covers how a tile behaves.

| Control | Worker | Art | Check |
|---|---|---|---|
| `sling` | none, the player | `marketing.png` | Works from the start and during a shortage. Three clicks make a sale. Bonuses never multiply clicks. |
| `builder` | `builder` | `builder.png` | Hired from the start. Finished games carry extra work over, earn one vibe and raise later payouts. |
| `role.marketing` | `marketing` | `marketing-agent.png` | Research includes one. Shares the manual bar. No automation before purchase. |
| `role.artist` | `artist` | `artist.png` | Wires to both lines, one bill. |
| `role.engineer` | `engineer` | `engineer.png` | Directly right of the Engineering Agent. Builds only. |
| `role.marketer` | `marketer` | `marketer.png` | Directly right of the Marketing Agent. Automated Marketing only. |
| `role.designer` | `designer` | `designer.png` | Right of the artist, wires to both lines, one wage. |
| `role.machine` | `machine` | `machine.png` | Pending. Selecting it shows the notice and changes nothing. |

Art lives in `assets/operations`. Sources are in its README. Software worker names include Agent.

- Geometry, wires and labels are in `internal/ui/engineer.go`, tooltips in `internal/ui/discovery.go`, the hire dialog in `internal/screens/screens.go` and actions in `internal/game/frame.go`.
- Rates and prices are in `internal/profile/workers.go`, payroll in `agents.go` and payouts in `production.go`.
- Test unlock, too little money, hiring, a shortage, reload and a failed save as they apply. Keep every tile reachable by controller at the edges of the board.
- To show Justin a change, name the scenario to open. `full-team` has every hireable role.
