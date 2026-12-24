---
id: RD-63
title: Apply on close only when the editor exits normally
status: To Do
assignee: []
created_date: '2026-12-24T00:22:48Z'
labels: []
dependencies: []
ordinal: 88000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the outside review of 2026-12-23 (finding 4.1), checked against the code. collect in internal/local/helper.go closes the session's closed channel for any exit of an editor that waits, after the hand-on time, whatever its exit status, and redit then applies with no question. A user who saves partway, then kills a hung editor meaning to abort, has the half-finished file written to the server. Send closed only when every editor process exits with status 0; otherwise leave the question in the SSH terminal, so the user presses Enter or C, and log that the editor ended with a problem. Check what VS Code's launcher returns when the editor dies.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 An editor that waits and exits with a status other than 0 after the hand-on time does not apply; the SSH terminal's question stays, tested with the fake editor.
- [ ] #2 Decision 0005, DESIGN.md, SETTINGS.md and the changelog say closing applies only when the editor exits normally.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [ ] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [ ] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [ ] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->
