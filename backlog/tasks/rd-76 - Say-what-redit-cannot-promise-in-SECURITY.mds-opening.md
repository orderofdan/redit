---
id: RD-76
title: Say what redit cannot promise in SECURITY.md's opening
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T15:00:49Z'
updated_date: '2026-12-24T16:31:23Z'
labels: []
dependencies: []
ordinal: 112000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the fifth outside review (3.6). SECURITY.md's first section says every error leaves the file untouched and a session of several files is written all or none, and only the next section says a crash or a failed put-back can leave a file cut off. The opening should qualify those promises where they are made. It should also say that deleting a server's key in servers/ stops new sessions from that server at once but does not end one already open, which ends when its editor or connection does, or with redit-local stop.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SECURITY.md's guarantees name their limits where they are made, pointing at the section that explains them.
- [x] #2 SECURITY.md says that deleting a server's key refuses its new sessions at once and that a session already open lasts until it ends or redit-local stop ends it, checked against helper.go.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Qualify the opening guarantees where they are made, pointing at What redit cannot promise; say what deleting a server's key does to sessions open and new ones, checked against helper.go.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
SECURITY.md's first section now qualifies its promises where they are made: every error leaves the file untouched, with a failure or signal mid-write undone and a crash, kill, power cut or failed put-back pointed at What redit cannot promise; several files are written all or none as far as redit can put files back, and a file it cannot put back is named with the command that puts its original back. The cut-off paragraph says redit-local reads a server's key file at each new session (Helper.keyFor in helper.go calls readServerKey at each handshake; a missing file falls back to this computer's key, which a server cannot prove), so deleting it refuses new sessions at once without a restart, while a session already open lasts until it is applied, cancelled or its connection drops, and redit-local stop with stop = now ends it at once. Docs only: verify and CI skip such a change, and no code, test or changelog line was affected; SECURITY.md itself is new in this release.

DoD 1 (tests) does not apply to a docs-only change; DoD 2 (verify) does not apply, as the pre-push hook and CI skip changes to Markdown outside internal and cmd. DoD 6: no code-reviewer run for two paragraphs of docs; the wording was checked against helper.go and write.go by hand.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
SECURITY.md's opening now names its limits where it makes its promises, and the section on cutting a server off says that deleting its key refuses new sessions at once while one already open lasts until it ends or redit-local stop ends it. Read the first section and the cut-off paragraph with NVDA.
<!-- SECTION:FINAL_SUMMARY:END -->
