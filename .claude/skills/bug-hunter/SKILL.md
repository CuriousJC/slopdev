---
name: bug-hunter
description: Reproducing slopdev bugs or changing profile data, local achievements, diagnostics or builds.
---

# Reproduction and data checks

Record revision, screen, initial slot state, language, input device, action sequence, expected result and actual result. Preserve existing saves. Use windowless reproductions and existing local crash reports. Redact paths and player data before sharing. Use the screens skill for visual issues.

Use the playthrough skill to open or build a studio in the state that shows the bug. Reduce a failure to a test using a temporary profile.Store and Frame.Step. Test relaunch and a second slot. Machine preferences belong in machine.json. Keep versioned player files independent and reject unknown versions without overwriting them. Use stable string IDs for awards. Test the threshold, repeat input, loading and absence of gameplay rewards.

Run `gofmt -l .`, `go vet ./...`, `go build ./...` and `go test ./...`. For a local executable use `go build -o .scratch/slopdev.exe .`. Keep release identifiers, signing, Steam and publication separate from DUELLO. Follow github-workflow before any Git operation.
