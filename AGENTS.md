# Working on slopdev

Start with MECHANICS.md and the relevant section of ARCHITECTURE.md. Read docs/design-queue.md for unresolved topics and tests. Use docs/art/README.md for the current visual references and docs/copy-bank.md for draft language. This is a design-stage project.

## Working agreement

- Justin evaluates visual layout in the game. Make a best judgment from the design, code and shared geometry. Use windowless tests and builds. Do not launch the game, a preview window or the screenshot runner unless Justin explicitly requests it. For visual changes, briefly describe where to look and what changed.

- Ask one focused question at a time. If Justin takes a tangent, follow it and keep the skipped decision in the queue. Offer a recommendation and explain a concrete gameplay consequence. Challenge assumptions with examples.
- Record an explicit decision in its owning document. Update dependent examples and retire contradictory statements in the same change. Keep proposals, illustrative numbers, and observed results distinct. Leave gaps open. Record the reason when it affects future design.
- At a checkpoint, inspect the current branch and working changes, reconcile the affected sections and queue, and summarize what changed. Follow the owner's instructions for commits and publishing. Keep current truth in the documents and history in Git.
- MECHANICS.md owns gameplay. ARCHITECTURE.md owns engineering constraints. Design questions belong in the queue. Reserve TODO.md for implementation work Justin explicitly requests. Once catalogs exist, they own individual records and tuning values. English locale files own shipped copy.
- DUELLO is a reference implementation. Keep this repository self-contained. Adapt project procedures locally as they become relevant. Reuse the external artist and localizer workflows with slopdev-specific inputs.
- A design discussion authorizes design work. Begin implementation when requested. Preserve unrelated local changes.

## Git and GitHub

Read the shared [github-workflow skill](.claude/skills/github-workflow/SKILL.md) before running any `git` or `gh` command. Announce branch switches. Use a fresh `up-N` branch for each squash PR. Leave changes unstaged for review until asked to commit or publish.
