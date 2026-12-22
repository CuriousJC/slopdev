# Working on slopdev

slopdev is a playable prototype whose design is still moving. Go and Ebitengine, no other runtime dependencies.

## Where things are

| Question | Look in |
|---|---|
| What should the game do? | MECHANICS.md |
| What is in it, and at what price? | `data/*.json`, or `go run ./tools/catalog` |
| What is not implemented yet? | `go run ./tools/catalog -pending` |
| How long does it take to play? | `go run ./tools/playthrough` |
| How do I get to a point in the game? | `go run . -scenarios` |
| How is it built? | ARCHITECTURE.md |
| What is undecided? | docs/design-queue.md |
| What does Justin want implemented next? | TODO.md |
| What does it say? | `data/lang/en/ui.json`, with drafts in docs/copy-bank.md |
| What should it look like? | docs/art/README.md |

Code and catalogs win over documents. When they disagree, say so and fix the document. Point at the file that answers a question instead of copying counts or prices out of it.

## Skills

Load the matching skill before starting.

| Skill | Before |
|---|---|
| github-workflow | any `git` or `gh` command |
| catalog | adding, pricing or tuning workers, research or effects |
| playthrough | judging pacing, using or adding a scenario |
| operations-node | changing a tile on the Operations board |
| screens | changing screens, input, focus or layout |
| bug-hunter | reproducing a bug, changing saves or diagnostics |
| localize | changing any word a player reads |
| art-handoff | requesting, reviewing or filing art |

## Working with Justin

- Justin judges layout, motion and sound in the game. Do not launch the game, a preview or the screenshot runner unless asked. After a visual change, give the scenario command to run and say what to look at.
- Ask one focused design question at a time, with a recommendation and its gameplay consequence. Follow tangents and keep the skipped question in the queue.
- Record a decision in the document that owns it and remove what it contradicts in the same change. Keep decisions, proposals and measured results distinct.
- Discussing design authorizes design work. Start implementation when asked. Add to TODO.md only what Justin asks for.
- Leave changes unstaged. Commit, push and publish only when asked for that step.
- DUELLO (ascend-duel) is a reference. Copy and adapt what is useful, and keep this repository self-contained.

## Checks

Run `gofmt -l .`, `go vet ./...`, `go vet -tags manualvisual .` and `go test ./...`. None of them opens the game.
