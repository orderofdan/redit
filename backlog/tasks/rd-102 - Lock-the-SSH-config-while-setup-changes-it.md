---
id: RD-102
title: Lock the SSH config while setup changes it
status: Done
assignee:
  - '@claude'
created_date: '2026-12-25T04:32:18Z'
updated_date: '2026-12-25T04:46:44Z'
labels: []
dependencies: []
ordinal: 114000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From an outside review (2026-12-24, finding 1). setup checks that the SSH config is unchanged, keeps a copy, writes it and checks it with ssh -G, putting it back on failure; two setups for different servers, which RD-100's per-server lock lets run together, can both pass the check before either writes, so one server's lines are lost or one setup's rollback undoes the other's change. The owner chose (2026-12-24) one lock for the SSH config, held from the check through the write, the ssh -G check and any rollback.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Two setups that change the SSH config take turns from the check that it is unchanged through the write, the check with ssh -G and any putting back, so neither loses the other's lines.
- [x] #2 A setup that waits for the SSH config says so, and Ctrl+C there stops it with the SSH config unchanged.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. setup.go: takeLock(ctx, file, waiting) holds the polling of lockServer, which uses it; writeConfig takes ssh-config.lock beside the key with it before reading the config, and holds it to the end, through the ssh -G check and any putting back; a stop while waiting says SetupStoppedBeforeConfig.
2. output: ConfigWaiting.
3. Tests: a second setup's config write waits while the lock is held, then finds the config changed meanwhile and writes nothing; Ctrl+C while waiting leaves the config unchanged; the line pinned.
4. Docs: DESIGN, safety.md, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-24: setup's writeConfig now takes ssh-config.lock beside the key through takeLock, shared with lockServer, and holds it through changeConfig, the former body: the check that the config is unchanged, the copy, the write, ssh -G and any putting back. A setup that waited and then finds the config changed by the other writes nothing and says ConfigChangedMeanwhile, which now says whether the server was changed and names redit-local setup HOST; running it again asks only about the config. Replanning the config after the wait was not chosen, since setup cannot tell another setup's change from a person's, and the existing rule is to ask again. Review (code-reviewer): the blocker, no test that the lock is held through ssh -G and the putting back, is fixed by TestSetupHoldsTheConfigLock, which checks the lock from inside putConfig and Resolve, with ssh using the lines and ignoring them, and that it is free after. The bug, a stop before the config saying the server was changed when nothing was installed, is fixed with serverChanged and stoppedLine, used at every stop before the config; TestSetupStoppedAtCheck now expects SetupStopped, as its server needs no change. takeLock now says the stop and the lock failure itself, so lockServer and writeConfig share them and the nolint went. ConfigWaiting says the setup looks at the config again rather than that it goes on. Added TestSetupWaitsForTheConfig (the other setup changed the config, or left it), TestSetupStopsWaitingForTheConfig (with and without an install), TestSetupConfigLockFails; stillWaiting and holdLock are shared test helpers. Docs updated: docs/DESIGN.md (a sentence of its own after the config's writing), .claude/rules/safety.md (the lock file), CHANGELOG.md; SECURITY.md, README.md and SETTINGS.md say nothing about how setup writes the config, so they are unaffected. verify passed and every test passed in WSL. Manual check for the owner: run redit-local setup for two servers that both need their SSH config lines, at the same moment, in two terminals.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local setup now holds a lock while it changes your SSH config, from its check that nothing changed through the write, the ssh -G check and any putting back, so setups for different servers take turns and never write over each other's lines. A setup that waits says so; Ctrl+C there stops it with the config unchanged, saying whether the server was changed; when the other setup changed the config, the waiting one asks you to run it again. To try: run redit-local setup for two servers at once in two terminals.
<!-- SECTION:FINAL_SUMMARY:END -->
