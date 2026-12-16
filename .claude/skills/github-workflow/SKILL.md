---
name: github-workflow
description: Read before any git or gh command in slopdev. Covers numbered branches, signed-off commits, PR review, squash merges and cleanup.
---

# Git and GitHub in this repo

Read this **before** running `git` or `gh`, not after something is refused. Most of what
follows exists because a specific thing went wrong once.

## The owner reviews diffs in VS Code

**Leave work unstaged.** No `git add`, no `git commit`, no `git push` unless asked for that
specific step. Staging hides changes from where the owner reads them.

- Asked to commit? Commit, then **stop** and show the subject and full body. Do not
  continue into a push.
- Before anything reaches a remote — push, PR, release, workflow trigger — **stop and wait**,
  unless told explicitly to proceed ("open the PR", "send it in without my say-so"). An
  explicit instruction is the authorization; a standing default is not a veto over it.
- Deciding on your own that work is ready to be recorded is not wanted. Writing the message
  when asked is.

## Branching

**Work on `up-N`.** One numbered branch, not a branch per feature. This is a
one-author project, so branch names buy no coordination, and **every PR is squash merged, so
the branch name never reaches `main`'s history at all** — the PR title becomes the commit.

- **Increment the number every PR. Never reuse a name.** A reused branch diverges from its
  own remote after the squash (one ahead, one behind, identical content) and the next push
  is refused until it is force-pushed.
- A PR may cover several unrelated things. What is not acceptable is a branch open across
  many sessions. **Land it while you can still describe it honestly** — if the PR
  description will not fit one clear paragraph without becoming a list of unrelated
  headings, the branch has been open too long.
- **Say so out loud before switching branches.** Never as a side effect of another task.
- `git switch main` **before** `git pull --ff-only`. Pulling on a feature branch drags `main`'s
  history onto it.

## Committing

- `git commit -s` — sign off every commit.
- **Write the message to a file and pass `-F <file>`** — never inline it in PowerShell. See the
  gotcha below; the same goes for a PR body, through `gh pr create --body-file <file>`.
- Commits use the **GitHub noreply identity**, not a personal address. Already configured;
  check with `git log -1 --format='%an <%ae>'` if a commit looks wrong.
- Interactive flags do not work in this environment: no `git rebase -i`, no `git add -i`.
- Prefer a new commit over amending.
- Never `--no-verify` or `--no-gpg-sign` unless asked. A failing hook is a thing to fix.

## Before committing

Review the branch, status and diff. Stage only the requested paths. Check the staged diff
with `git diff --cached --check` and review `git diff --cached --stat`. Verify changed links,
art references and skill entry points. Keep scratch files and private assets out of commits.

During design work there is no Go application. Once a Go module exists, test the affected
packages while working. Before committing code, run the full checks and report failures.

```powershell
gofmt -l .
go vet ./...
go build ./...
go test ./...
```

Formatting must produce no filenames. Vet and build each affected build tag separately.
If private assets become part of a release, verify changes to their catalogs against both
the local assets and the release source before opening a PR. Use slopdev's own tooling.

## Opening a PR

Check the remote and the entire diff against `origin/main`. Check existing and merged PRs
before choosing a new branch number. Start at `up-1`. Push with `git push -u origin up-N`
using the actual number. Publishing a branch alone does not authorize opening a PR.

Never open a PR with a known broken build. Report failures even when inherited from main.
If a project-local private checkpoint skill exists, follow it for PR preparation and revisions.
A skipped or failed capture never blocks a PR. Keep private material out of GitHub.

Use `gh pr create --base main --head up-N --title "..." --body-file <file>`.
The title becomes the squash subject. Explain what changed, why it was necessary,
how it was checked and what remains open. Return the PR URL and stop unless asked to merge.

## Merging

Check `gh pr view NN --json reviewDecision,mergeStateStatus,statusCheckRollup`.
Inspect active rules with `gh api repos/CuriousJC/slopdev/rules/branches/main`. A 404
from the classic protection endpoint does not rule out a ruleset.

When authorized, use `gh pr merge NN --squash`. If review is required, report the
missing approval and wait. The author cannot approve their own PR. Do not use auto-merge
to get around a review requirement. A merge request alone never grants admin bypass.

Only use `--admin` when the owner explicitly delegates bypass while unavailable.
Announce what would be bypassed and why. That grant expires on return or session end.

## After a squash merge

Fetch origin, announce the switch, switch to main, pull with `--ff-only` and start the
next unused numbered branch from the updated main. Stop if local changes would be lost.

Clean up merged numbered branches locally and remotely after verifying each tip.
A squash produces a new commit, so `git branch -d` can refuse even after a successful merge.

- For the just-merged branch, confirm `git diff origin/main <branch> --stat` is empty.
- For older branches, check `git rev-list --count origin/main..<branch>` for zero.
  For a squash, verify the merged PR's head SHA matches the tip being removed.
- Verify local and remote tips separately. Leave unproven work in place and report it.
  Preserve unrelated branches, main and the active branch.
- Run each deletion separately. Use `git branch -D <branch>` only after proof and
  `git push origin --delete <branch>` for the verified remote branch. Finish with
  `git fetch --prune` and report what was removed.

## PowerShell and Git pitfalls

Use a UTF-8 message file under `.scratch/` for commit and PR text. Embedded quotes
can become pathspecs in Windows PowerShell. Check exit codes before continuing.
Run pushes separately so a failed commit cannot publish an older tip.

Anchor root-only ignore patterns with a leading slash. Use `git check-ignore -v`
to check both intended exclusions and files that should remain visible.

After a stacked PR's base is squash merged, compare the old base tip with origin/main.
If the trees match, replay only the child commits with
`git rebase --onto origin/main <old-base-tip> <child>` when authorized. Verify the result
before any authorized `--force-with-lease` push. Check the PR base and retarget it
with `gh pr edit <number> --base main` if necessary.
