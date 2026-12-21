---
name: operations-node
description: Add or audit a slopdev Operations wall node across research, production, art, controls and save data.
---

Read MECHANICS.md and the relevant sections of ARCHITECTURE.md. Check docs/design-queue.md for open decisions. Use the matching ops-* skill for existing nodes.

1. Identify the stable control, research key and English and Spanish names. Keep Agent in every software worker name. Check internal/research/catalog.go for both prices, prerequisites and ordering. Verify existing saves can still load.
2. Confirm the selected PNG in assets/operations/README.md and its runtime mapping. Follow the art-handoff workflow for missing art. Keep the label readable with the fallback.
3. Trace what changes on research, hire and each tick. Use internal/profile/workers.go for rates and costs, internal/profile/agents.go for payroll and internal/profile/production.go for game and sale rewards. Keep one source for each number. Distinguish an empty unlocked tile from a paid unit.
4. Update internal/ui, internal/screens and internal/game together. Check the wire endpoints, progress, bonus, tooltip, research popup, price, bill and shortage state. Route unavailable actions to safe feedback. Preserve keyboard and controller access under panning.
5. Add windowless tests for unlock, insufficient funds, activation, restart, reload and failed save as applicable. Run go test ./... without opening or rendering the game. Leave visual evaluation to Justin. Update the node skill and owning docs with any changed behavior.

## Node skills

- [manual Marketing](../ops-marketing/SKILL.md)
- [Engineering Agent](../ops-engineering-agent/SKILL.md)
- [Marketing Agent](../ops-marketing-agent/SKILL.md)
- [Slop-Artist Agent](../ops-artist-agent/SKILL.md)
- [Meat Engineer](../ops-meat-engineer/SKILL.md)
- [Meat Marketer](../ops-meat-marketer/SKILL.md)
- [Meat Artist](../ops-meat-artist/SKILL.md)
- [Slop Machine](../ops-machine/SKILL.md)
